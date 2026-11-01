//go:build !windows

package main

import (
	"errors"
	"syscall"
)

// isICMPUnreachable reports whether the OS surfaced an ICMP
// "port unreachable" (type 3, code 3) as an error on a connected UDP socket.
// On Unix-like systems this shows up as ECONNREFUSED.
func isICMPUnreachable(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED)
}
