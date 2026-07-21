//go:build ios

package tun

import (
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
)

// iOS Network Extensions run under a fatal 50MB phys_footprint jetsam cap. The default
// (desktop) ranges let every TCP connection auto-tune its buffers up to 8MiB RX + 6MiB TX
// of live, GC-unreclaimable heap — a multi-stream download/speedtest breaches the cap in
// under a second. 32KiB default mirrors sing-tun's iOS tuning; the max is 64KiB, half of
// sing-tun's 128KiB: with connection COUNTS also capped (below), the kill observed
// 2026-07-21 round 6 happened with every individual cap holding — the SUM of all
// per-connection ceilings across ~100 connections exceeded the budget when a burst
// filled them simultaneously, so each term was halved. The buffer only bounds the
// app↔tun leg, whose RTT is sub-millisecond, so 64KiB does not meaningfully limit
// per-stream throughput.
const (
	tcpBufDefSizeIOS = 1 << 15 // 32KiB
	tcpBufMaxSizeIOS = 1 << 16 // 64KiB

	tcpRXBufMinSize = tcp.MinBufferSize
	tcpRXBufDefSize = tcpBufDefSizeIOS
	tcpRXBufMaxSize = tcpBufMaxSizeIOS

	tcpTXBufMinSize = tcp.MinBufferSize
	tcpTXBufDefSize = tcpBufDefSizeIOS
	tcpTXBufMaxSize = tcpBufMaxSizeIOS

	// Per-UDP-session egress queue (udp_fullcone.go). Each queued packet is a heap-cloned
	// slice up to MTU bytes, so the desktop depth of 1024 licenses ~1.5MiB per session —
	// concurrent sessions (DNS, QUIC probes, STUN) make that another jetsam hazard.
	// UDP is lossy by design and the queue already drops on overflow; 32 (~48KiB/session)
	// keeps bursts intact while bounding the total.
	udpEgressQueueLen = 32

	// Cap on concurrent tun UDP sessions (udp_fullcone.go), evicting oldest-first at the
	// limit. Every session fans out into its own proxied connection — goroutines, a
	// transport stream, upload buffering — so the per-session cost is bounded but the
	// COUNT was not: a UDP-heavy speedtest phase reached 220 live sessions and ~1000
	// goroutines (observed 2026-07-21), multiplying the per-connection clamps past the
	// 50MB jetsam cap. 48 concurrent sessions is ample for real phone workloads
	// (in-flight DNS + QUIC + calls); a flood evicts its own oldest flows instead of
	// growing the process.
	maxConcurrentUDPSessions = 48

	// Cap on concurrent TCP connections accepted by the tun forwarder (stack_gvisor.go).
	// This is a system-wide, full-tunnel VPN, so the count is every app's connections
	// combined, not one browser tab: ordinary heavy use (a page plus its subresources,
	// alongside whatever else is running) reached ~84 concurrent connections and was
	// still climbing when it contributed to a 45MB+ footprint and a kill (observed
	// 2026-07-21) — no synthetic speed test involved, just normal browsing. Unlike UDP,
	// an accepted TCP connection is never evicted to make room (see tcpConnCount in
	// stack_gvisor.go for why); at the cap, new SYNs are refused instead. 64 sits well
	// below the 84 that was already dangerous, combined with the 48 UDP cap for a
	// ~112 worst-case total versus the ~139 that was already fatal, while still well
	// above what HTTP/2 multiplexing needs for even a heavy page (most sites use one
	// real TCP connection per origin). A refused connection is ordinary and retryable
	// (a failed resource load), unlike a jetsam kill that drops every open connection
	// at once.
	maxConcurrentTCPConnections = 64
)
