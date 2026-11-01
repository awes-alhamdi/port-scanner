//go:build windows

package main

import (
	"errors"
	"syscall"
)

// wsaECONNRESET (10054) is the error Windows surfaces for an ICMP
// port-unreachable reply on a connected UDP socket.
const wsaECONNRESET syscall.Errno = 10054

// isICMPUnreachable reports whether the OS surfaced an ICMP
// "port unreachable" as an error on a connected UDP socket.
func isICMPUnreachable(err error) bool {
	return errors.Is(err, wsaECONNRESET)
}
