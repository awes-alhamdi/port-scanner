package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Result holds scan output for a single port.
type Result struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Service  string `json:"service"`
	State    string `json:"state"`
}

var serviceMap = map[int]string{
	21: "FTP", 22: "SSH", 23: "TELNET", 25: "SMTP",
	53: "DNS", 67: "DHCP", 68: "DHCP", 69: "TFTP",
	80: "HTTP", 110: "POP3", 123: "NTP", 137: "NetBIOS",
	138: "NetBIOS", 139: "NetBIOS", 143: "IMAP", 161: "SNMP",
	162: "SNMP", 443: "HTTPS", 500: "IKE", 514: "Syslog",
	520: "RIP", 1194: "OpenVPN", 1900: "UPnP", 4500: "IPSec-NAT",
	5353: "mDNS", 5060: "SIP", 5061: "SIP-TLS",
}

func getService(port int) string {
	if s, ok := serviceMap[port]; ok {
		return s
	}
	return "UNKNOWN"
}

// scanTCP attempts a TCP connection to determine if a port is open.
func scanTCP(wg *sync.WaitGroup, ip string, port int, timeout time.Duration, results chan<- Result, semaphore chan struct{}) {
	defer wg.Done()
	semaphore <- struct{}{}
	defer func() { <-semaphore }()

	address := net.JoinHostPort(ip, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return
	}
	conn.Close()

	results <- Result{
		Port:     port,
		Protocol: "TCP",
		Service:  getService(port),
		State:    "open",
	}
}

// scanUDP sends an empty datagram and infers the port state from the reply.
func scanUDP(wg *sync.WaitGroup, ip string, port int, timeout time.Duration, results chan<- Result, semaphore chan struct{}) {
	defer wg.Done()
	semaphore <- struct{}{}
	defer func() { <-semaphore }()

	address := net.JoinHostPort(ip, strconv.Itoa(port))

	// Dialing a UDP "connection" resolves the address and binds a local port.
	// Because the socket is connected, the OS reports ICMP port-unreachable
	// replies back to us as an error on Read.
	conn, err := net.DialTimeout("udp", address, timeout)
	if err != nil {
		return
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(timeout))

	// If the probe could not even be sent, we learned nothing about the
	// port, so report nothing instead of guessing.
	if _, err := conn.Write([]byte{}); err != nil {
		return
	}

	buf := make([]byte, 1024)
	_, err = conn.Read(buf)

	var state string
	switch {
	case err == nil:
		// A datagram came back: the port is definitely open.
		state = "open"
	case isICMPUnreachable(err):
		// ICMP port-unreachable: nothing is listening. Skip closed ports.
		return
	default:
		// Timeout or another error: we cannot tell open from filtered.
		state = "open|filtered"
	}

	results <- Result{
		Port:     port,
		Protocol: "UDP",
		Service:  getService(port),
		State:    state,
	}
}

// resolveHost turns a hostname into a single IP once, so every probe
// does not trigger its own DNS lookup.
func resolveHost(host string) (string, error) {
	if ip := net.ParseIP(host); ip != nil {
		return ip.String(), nil
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return "", fmt.Errorf("could not resolve %q: %w", host, err)
	}
	if len(ips) == 0 {
		return "", fmt.Errorf("no addresses found for %q", host)
	}
	return ips[0].String(), nil
}

// validateFlags rejects values that would crash or hang the scanner.
func validateFlags(start, end, timeoutMs, workers int, doTCP, doUDP bool) error {
	if start < 1 || start > 65535 {
		return fmt.Errorf("-start must be between 1 and 65535 (got %d)", start)
	}
	if end < 1 || end > 65535 {
		return fmt.Errorf("-end must be between 1 and 65535 (got %d)", end)
	}
	if start > end {
		return fmt.Errorf("-start (%d) must not be greater than -end (%d)", start, end)
	}
	if timeoutMs < 1 {
		return fmt.Errorf("-timeout must be at least 1 ms (got %d)", timeoutMs)
	}
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1 (got %d)", workers)
	}
	if !doTCP && !doUDP {
		return fmt.Errorf("enable at least one of -tcp or -udp")
	}
	return nil
}

func printLogo() {
	fmt.Println(`
██████╗  █████╗ ██████╗ ██╗  ██╗    ██╗  ██╗███╗   ██╗██╗ ██████╗ ██╗  ██╗████████╗
██╔══██╗██╔══██╗██╔══██╗██║ ██╔╝    ██║ ██╔╝████╗  ██║██║██╔════╝ ██║  ██║╚══██╔══╝
██║  ██║███████║██████╔╝█████╔╝     █████╔╝ ██╔██╗ ██║██║██║  ███╗███████║   ██║
██║  ██║██╔══██║██╔══██╗██╔═██╗     ██╔═██╗ ██║╚██╗██║██║██║   ██║██╔══██║   ██║
██████╔╝██║  ██║██║  ██║██║  ██╗    ██║  ██╗██║ ╚████║██║╚██████╔╝██║  ██║   ██║
╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝    ╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝ ╚═════╝ ╚═╝  ╚═╝   ╚═╝
	`)
	fmt.Println("Version: 3.1")
	fmt.Println("Author: awes al hamdi")
	fmt.Println("----------------------")
}

func main() {
	printLogo()

	host := flag.String("host", "127.0.0.1", "Target host (only scan systems you own or have permission to test)")
	start := flag.Int("start", 1, "Start port")
	end := flag.Int("end", 1024, "End port")
	timeout := flag.Int("timeout", 1000, "Timeout in ms")
	jsonOut := flag.Bool("json", false, "Also save the results as JSON")
	outFile := flag.String("o", "scan_results.json", "JSON output file (used with -json)")
	doTCP := flag.Bool("tcp", true, "Enable TCP scanning")
	doUDP := flag.Bool("udp", false, "Enable UDP scanning")
	workers := flag.Int("workers", 100, "Max concurrent probes")
	flag.Parse()

	if err := validateFlags(*start, *end, *timeout, *workers, *doTCP, *doUDP); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		flag.Usage()
		os.Exit(2)
	}

	ip, err := resolveHost(*host)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	semaphore := make(chan struct{}, *workers)
	resultsChan := make(chan Result, 200)
	dur := time.Duration(*timeout) * time.Millisecond

	var wg sync.WaitGroup

	fmt.Printf("Scanning %s (%s), ports %d-%d", *host, ip, *start, *end)
	if *doTCP {
		fmt.Print(", TCP")
	}
	if *doUDP {
		fmt.Print(", UDP")
	}
	fmt.Println()

	for port := *start; port <= *end; port++ {
		if *doTCP {
			wg.Add(1)
			go scanTCP(&wg, ip, port, dur, resultsChan, semaphore)
		}
		if *doUDP {
			wg.Add(1)
			go scanUDP(&wg, ip, port, dur, resultsChan, semaphore)
		}
	}

	// Close the results channel once all probes finish.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	results := []Result{}
	for res := range resultsChan {
		results = append(results, res)
	}

	// Goroutines finish in random order, so sort for stable output.
	sort.Slice(results, func(i, j int) bool {
		if results[i].Port != results[j].Port {
			return results[i].Port < results[j].Port
		}
		return results[i].Protocol < results[j].Protocol
	})

	for _, res := range results {
		fmt.Printf("[%s] Port %d %s (%s)\n", res.Protocol, res.Port, res.State, res.Service)
	}

	if *jsonOut {
		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error encoding JSON:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(*outFile, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "Error writing file:", err)
			os.Exit(1)
		}
		fmt.Println("Results saved to", *outFile)
	}

	fmt.Printf("Scan complete. %d port(s) reported.\n", len(results))
}
