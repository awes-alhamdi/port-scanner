package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	target := "127.0.0.1"

	for port := 1; port <= 1024; port++ {
		address := fmt.Sprintf("%s:%d", target, port)

		conn, err := net.DialTimeout("tcp", address, 1*time.Second)
		if err != nil {
			continue
		}

		conn.Close()
		fmt.Printf("Port %d is OPEN\n", port)
	}
}