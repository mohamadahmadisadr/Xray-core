package splithttp

import (
	"net/http"

	"golang.org/x/net/http2"
)

// newH2Transport builds the HTTP/2 transport for the splithttp dialer, applying the
// platform's receive-window limits (h2_window_ios.go / h2_window_default.go). 0/0 means
// library defaults and returns a plain transport.
func newH2Transport() *http2.Transport {
	return newH2TransportWithWindows(h2MaxReceiveBufferPerConnection, h2MaxReceiveBufferPerStream)
}

func newH2TransportWithWindows(perConn, perStream int) *http2.Transport {
	if perConn == 0 && perStream == 0 {
		return &http2.Transport{}
	}
	// The receive windows are only configurable through net/http.HTTP2Config, which
	// x/net reads via the underlying HTTP/1 transport — hence ConfigureTransports with
	// a throwaway t1 instead of a plain literal.
	t1 := &http.Transport{HTTP2: &http.HTTP2Config{
		MaxReceiveBufferPerConnection: perConn,
		MaxReceiveBufferPerStream:     perStream,
	}}
	t2, err := http2.ConfigureTransports(t1)
	if err != nil {
		// Only reachable if t1 were already HTTP/2-enabled, which a fresh Transport
		// never is; fall back to library defaults rather than fail the dial.
		return &http2.Transport{}
	}
	// ConfigureTransports installs a no-dial connection pool: it expects connections to
	// be handed over by t1's HTTP/1 dial path. We discard t1 and drive t2 directly, so
	// that pool would fail every request with "no cached connection was available".
	// Clearing ConnPool restores the default self-dialing pool (which honors
	// DialTLSContext) while t2 keeps reading the window config from t1.
	t2.ConnPool = nil
	return t2
}
