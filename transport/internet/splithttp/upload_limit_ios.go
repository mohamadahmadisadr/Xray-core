//go:build ios

package splithttp

// iOS NE jetsam cap (fatal 50MB phys_footprint): in packet-up mode every tunneled
// connection owns an upload pipe sized by scMaxEachPostBytes (1MB default) PLUS up to one
// more chunk of the same size held while its POST is in flight — ~2MB of live heap per
// connection under sustained upload. A speedtest's upload phase across ~16 streams turned
// that into a 30MB+ burst (observed 2026-07-21, round 3). 128KiB bounds a bulk-uploading
// connection to ~256KiB live; with the 30ms scMinPostsIntervalMs floor that still allows
// ~33Mbps of upload per connection, and parallel streams aggregate above it. (256KiB was
// still too much once a UDP-heavy phase multiplied the connection count — round 4.)
func clampUploadSize(n int32) int32 {
	const maxIOS = 128 << 10
	if n > maxIOS {
		return maxIOS
	}
	return n
}
