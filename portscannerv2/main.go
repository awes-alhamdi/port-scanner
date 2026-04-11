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

// JSON export
type Result struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
}

// service mapping
func getService(port int) string {
	switch port {
	case 21:
		return "FTP"
	case 22:
		return "SSH"
	case 23:
		return "TELNET"
	case 25:
		return "SMTP"
	case 53:
		return "DNS"
	case 80:
		return "HTTP"
	case 110:
		return "POP3"
	case 143:
		return "IMAP"
	case 443:
		return "HTTPS"
	default:
		return "UNKNOWN"
	}
}

func scanPort(wg *sync.WaitGroup, target string, port int, timeout time.Duration, results chan Result, semaphore chan struct{}) {
	defer wg.Done()

	semaphore <- struct{}{}
	defer func() { <-semaphore }()

	address := fmt.Sprintf("%s:%d", target, port)
	conn, err := net.DialTimeout("tcp", address, timeout)

	if err == nil {
		conn.Close()
		results <- Result{
			Port:    port,
			Service: getService(port),
		}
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
	fmt.Println("Version: 1.0")
	fmt.Println("Author:awes al hamdi")
	fmt.Println("----------------------")
}
func main() {
	printLogo()
	host := flag.String("host", "127.0.0.1", "Target host")
	start := flag.Int("start", 1, "Start port")
	end := flag.Int("end", 1024, "End port")
	timeout := flag.Int("timeout", 1000, "Timeout in ms")
	jsonOutput := flag.Bool("json", false, "Output in JSON")

	flag.Parse()

	var wg sync.WaitGroup
	resultsChan := make(chan Result, 100)
	semaphore := make(chan struct{}, 100) // limit concurrency

	fmt.Printf("Scanning %s from port %d to %d...\n", *host, *start, *end)

	// Launch scans
	for port := *start; port <= *end; port++ {
		wg.Add(1)
		go scanPort(&wg, *host, port, time.Duration(*timeout)*time.Millisecond, resultsChan, semaphore)
	}

	// Close channel when done
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var results []Result

	// Read results
	for res := range resultsChan {
		if !*jsonOutput {
			fmt.Printf("Port %d OPEN (%s)\n", res.Port, res.Service)
		}
		results = append(results, res)
	}

	// JSON export
	if *jsonOutput {
		file, err := os.Create("scan_results.json")
		if err != nil {
			fmt.Println("Error creating file:", err)
			return
		}
		defer file.Close()

		json.NewEncoder(file).Encode(results)
		fmt.Println("Results saved to scan_results.json")
	}

	fmt.Println("Scan complete.")
}
