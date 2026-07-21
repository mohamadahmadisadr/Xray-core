//go:build ios

package tun

import (
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
)

// iOS Network Extensions run under a fatal 50MB phys_footprint jetsam cap. The default
// (desktop) ranges let every TCP connection auto-tune its buffers up to 8MiB RX + 6MiB TX
// of live, GC-unreclaimable heap — a multi-stream download/speedtest breaches the cap in
// under a second. These values mirror sing-tun's iOS tuning (32KiB default, 128KiB max),
// which is field-proven to keep multi-stream throughput workloads a few MiB total.
const (
	tcpBufDefSizeIOS = 1 << 15 // 32KiB
	tcpBufMaxSizeIOS = 1 << 17 // 128KiB

	tcpRXBufMinSize = tcp.MinBufferSize
	tcpRXBufDefSize = tcpBufDefSizeIOS
	tcpRXBufMaxSize = tcpBufMaxSizeIOS

	tcpTXBufMinSize = tcp.MinBufferSize
	tcpTXBufDefSize = tcpBufDefSizeIOS
	tcpTXBufMaxSize = tcpBufMaxSizeIOS

	// Per-UDP-session egress queue (udp_fullcone.go). Each queued packet is a heap-cloned
	// slice up to MTU bytes, so the desktop depth of 1024 licenses ~1.5MiB per session —
	// ~100 concurrent sessions (DNS, QUIC probes, STUN) make that another jetsam hazard.
	// UDP is lossy by design and the queue already drops on overflow; 64 (~96KiB/session)
	// keeps bursts intact while bounding the total.
	udpEgressQueueLen = 64
)
