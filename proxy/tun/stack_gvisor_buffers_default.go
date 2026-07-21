//go:build !ios

package tun

import (
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
)

const (
	tcpRXBufMinSize = tcp.MinBufferSize
	tcpRXBufDefSize = tcp.DefaultSendBufferSize
	tcpRXBufMaxSize = 8 << 20 // 8MiB

	tcpTXBufMinSize = tcp.MinBufferSize
	tcpTXBufDefSize = tcp.DefaultReceiveBufferSize
	tcpTXBufMaxSize = 6 << 20 // 6MiB

	// Per-UDP-session egress queue depth (udp_fullcone.go); see the ios file for why
	// that platform clamps it.
	udpEgressQueueLen = 1024

	// 0 = unlimited concurrent tun UDP sessions; see the ios file for why that
	// platform caps them.
	maxConcurrentUDPSessions = 0

	// 0 = unlimited concurrent TCP connections; see the ios file for why that
	// platform caps them.
	maxConcurrentTCPConnections = 0
)
