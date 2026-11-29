package auth

import (
	"net/url"
	"strings"
)

// SafeNextPath memastikan ?next= hanya path internal FE (mencegah open redirect).
// Mengembalikan fallback bila tidak aman.
func SafeNextPath(next, fallback string) string {
	if next == "" || len(next) > 512 || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") ||
		strings.ContainsAny(next, "\\\r\n\t") {
		return fallback
	}
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return fallback
	}
	return next
}
