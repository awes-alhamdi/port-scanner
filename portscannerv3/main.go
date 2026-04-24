package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

// Result holds scan output for a single port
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
func scanTCP(wg *sync.WaitGroup, target string, port int, timeout time.Duration, results chan Result, semaphore chan struct{}) {
	defer wg.Done()
	semaphore <- struct{}{}
	defer func() { <-semaphore }()

	address := fmt.Sprintf("%s:%d", target, port)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err == nil {
		conn.Close()
		results <- Result{
			Port:     port,
			Protocol: "TCP",
			Service:  getService(port),
			State:    "open",
		}
	}
}

func scanUDP(wg *sync.WaitGroup, target string, port int, timeout time.Duration, results chan Result, semaphore chan struct{}) {
	defer wg.Done()
	semaphore <- struct{}{}
	defer func() { <-semaphore }()

	address := fmt.Sprintf("%s:%d", target, port)

	// Dial without sending — this resolves the address and binds a local port.
	conn, err := net.DialTimeout("udp", address, timeout)
	if err != nil {
		return
	}
	defer conn.Close()

	// Send an empty probe. Some services respond even to an empty datagram;
	// others need a well-formed request (handled by the caller in a real scanner).
	conn.SetDeadline(time.Now().Add(timeout))
	conn.Write([]byte{})

	// Try to read a reply.
	buf := make([]byte, 1024)
	_, err = conn.Read(buf)

	var state string
	if err == nil {
		// We got something back — port is definitely open.
		state = "open"
	} else if isICMPUnreachable(err) {
		// The OS surfaced an ICMP port-unreachable error.
		state = "closed"
	} else {
		// Timeout or other network error — we cannot tell.
		state = "open|filtered"
	}

	// Skip ports that are definitively closed to keep output clean.
	if state == "closed" {
		return
	}

	results <- Result{
		Port:     port,
		Protocol: "UDP",
		Service:  getService(port),
		State:    state,
	}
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
	fmt.Println("Version: 3.0")
	fmt.Println("Author: awes al hamdi")
	fmt.Println("----------------------")
}

func main() {
	printLogo()

	host := flag.String("host", "127.0.0.1", "Target host")
	start := flag.Int("start", 1, "Start port")
	end := flag.Int("end", 1024, "End port")
	timeout := flag.Int("timeout", 1000, "Timeout in ms")
	jsonOut := flag.Bool("json", false, "Output as JSON")
	doTCP := flag.Bool("tcp", true, "Enable TCP scanning")
	doUDP := flag.Bool("udp", false, "Enable UDP scanning")
	workers := flag.Int("workers", 100, "Max concurrent goroutines")
	flag.Parse()

	semaphore := make(chan struct{}, *workers)
	resultsChan := make(chan Result, 200)
	dur := time.Duration(*timeout) * time.Millisecond

	var wg sync.WaitGroup

	fmt.Printf("Scanning %s (ports %d–%d", *host, *start, *end)
	if *doTCP {
		fmt.Print(", TCP")
	}
	if *doUDP {
		fmt.Print(", UDP")
	}
	fmt.Println(")")

	for port := *start; port <= *end; port++ {
		if *doTCP {
			wg.Add(1)
			go scanTCP(&wg, *host, port, dur, resultsChan, semaphore)
		}
		if *doUDP {
			wg.Add(1)
			go scanUDP(&wg, *host, port, dur, resultsChan, semaphore)
		}
	}

	// Close the results channel once all goroutines finish.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var results []Result
	for res := range resultsChan {
		if !*jsonOut {
			fmt.Printf("[%s] Port %d %s (%s)\n", res.Protocol, res.Port, res.State, res.Service)
		}
		results = append(results, res)
	}

	if *jsonOut {
		file, err := os.Create("scan_results.json")
		if err != nil {
			fmt.Println("Error creating file:", err)
			return
		}
		defer file.Close()
		json.NewEncoder(file).Encode(results)
		fmt.Println("Results saved to scan_results.json")
	}

	fmt.Printf("Scan complete. %d port(s) reported.\n", len(results))
}
