package splithttp

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The window-clamped transport must dial and round-trip on its own: it is driven
// directly as a RoundTripper with a custom DialTLSContext (exactly how the splithttp
// dialer uses it), NOT through the throwaway HTTP/1 transport it is configured with.
// Regression test for the no-dial connection pool ConfigureTransports installs, which
// failed every request with "http2: no cached connection was available" — on-device
// that presented as "tunnel up, no traffic flowing".
func TestH2TransportWithWindowsDialsAndRoundTrips(t *testing.T) {
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("server saw protocol %s, want HTTP/2", r.Proto)
		}
		io.WriteString(w, "ok")
	}))
	ts.EnableHTTP2 = true
	ts.StartTLS()
	defer ts.Close()

	tr := newH2TransportWithWindows(2<<20, 512<<10)
	tr.DialTLSContext = func(ctx context.Context, network, addr string, cfg *tls.Config) (net.Conn, error) {
		// Mirror the splithttp dialer: ignore the transport's cfg, dial with our own.
		return tls.Dial("tcp", ts.Listener.Addr().String(), &tls.Config{
			InsecureSkipVerify: true,
			NextProtos:         []string{"h2"},
		})
	}

	client := &http.Client{Transport: tr}
	resp, err := client.Get(ts.URL)
	if err != nil {
		t.Fatalf("round trip failed: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if resp.ProtoMajor != 2 {
		t.Errorf("client saw protocol %s, want HTTP/2", resp.Proto)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want %q", body, "ok")
	}
}
