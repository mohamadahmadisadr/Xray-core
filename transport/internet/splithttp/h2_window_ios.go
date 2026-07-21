//go:build ios

package splithttp

// iOS Network Extensions live under a fatal 50MB phys_footprint jetsam cap. A bare
// x/net http2.Transport grants the server a 1GiB connection-level receive window and
// 4MiB per stream — data the server may push that sits in Go heap until the tunnel
// drains it, so a multi-stream download (speedtest) turns that license into tens of MB
// of live heap. 2MiB per connection bounds h2-buffered download data regardless of
// stream count; 512KiB per stream still allows ~80Mbps per stream at 50ms RTT, and
// parallel streams aggregate above that. Applied by newH2Transport (h2_transport.go).
const (
	h2MaxReceiveBufferPerConnection = 2 << 20   // 2MiB
	h2MaxReceiveBufferPerStream     = 512 << 10 // 512KiB
)
