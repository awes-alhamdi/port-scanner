//go:build windows

package main

import (
	"net"
	"os"
	"syscall"
)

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
	// 10054 = WSAECONNRESET, which Windows surfaces for ICMP port unreachable
	return errno == 10054
}