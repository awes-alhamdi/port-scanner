//go:build !windows

package main

import (
	"net"
	"os"
	"syscall"
)

// isICMPUnreachable returns true when the OS surfaced an ICMP
// "port unreachable" error (type 3, code 3) on a UDP read.
// This only works if the process has sufficient privileges.
func isICMPUnreachable(err error) bool {
	netErr, ok := err.(*net.OpError)
	if !ok {
		return false
	}
	sysErr, ok := netErr.Err.(*os.SyscallError)
	if !ok {
		return false
	}
	errno, ok := sysErr.Err.(syscall.Errno)
	if !ok {
		return false
	}
	return errno == syscall.ECONNREFUSED
}