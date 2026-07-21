//go:build !ios

package splithttp

// No clamp: honor the configured scMaxEachPostBytes as-is. See upload_limit_ios.go for
// why iOS caps it.
func clampUploadSize(n int32) int32 {
	return n
}
