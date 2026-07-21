//go:build !ios

package splithttp

// 0/0 = keep x/net/http2's library defaults (1GiB conn / 4MiB stream receive windows).
// See h2_window_ios.go for why iOS clamps these.
const (
	h2MaxReceiveBufferPerConnection = 0
	h2MaxReceiveBufferPerStream     = 0
)
