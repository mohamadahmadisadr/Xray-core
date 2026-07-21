//go:build ios

package splithttp

// iOS Network Extensions live under a fatal 50MB phys_footprint jetsam cap. A bare
// x/net http2.Transport grants the server a 1GiB connection-level receive window and
// 4MiB per stream — data the server may push that sits in Go heap until the tunnel
// drains it, so a multi-stream download (speedtest) turns that license into tens of MB
// of live heap. The connection-level cap bounds h2-buffered download data regardless of
// stream count; xhttp opens up to 6 h2 connections, so 1MiB/conn = 6MiB total ceiling
// (halved from 2MiB in round 6: with every individual cap holding, the SUM of all
// per-connection ceilings still breached the budget when a burst filled them all
// simultaneously). 1MiB/conn still allows ~160Mbps per connection at 50ms RTT —
// ~1Gbps aggregate across 6. Applied by newH2Transport (h2_transport.go).
const (
	h2MaxReceiveBufferPerConnection = 1 << 20   // 1MiB
	h2MaxReceiveBufferPerStream     = 256 << 10 // 256KiB
)
