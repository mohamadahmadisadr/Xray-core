//go:build ios

package splithttp

// iOS NE jetsam cap (fatal 50MB phys_footprint): in packet-up mode every tunneled
// connection owns an upload pipe sized by scMaxEachPostBytes (1MB default) PLUS up to one
// more chunk of the same size held while its POST is in flight — ~2MB of live heap per
// connection under sustained upload. A speedtest's upload phase across ~16 streams turned
// that into a 30MB+ burst (observed 2026-07-21, round 3). 64KiB bounds a bulk-uploading
// connection to ~128KiB live; with the 30ms scMinPostsIntervalMs floor that still allows
// ~17Mbps of upload per connection, and parallel streams aggregate above it. (Halved
// twice from the initial 256KiB: round 4 because a UDP-heavy phase multiplied the
// connection count, round 6 because with connection counts ALSO capped, the SUM of all
// per-connection ceilings across ~100 connections still breached the budget when a
// burst filled them all simultaneously.)
func clampUploadSize(n int32) int32 {
	const maxIOS = 64 << 10
	if n > maxIOS {
		return maxIOS
	}
	return n
}
