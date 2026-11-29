package auth

import (
	"net/url"
	"strings"
)

// DefaultNext adalah halaman FE tujuan mahasiswa setelah login bila ?next= kosong/tidak aman.
const DefaultNext = "/beranda"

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

// loginErrorPath adalah halaman login FE dengan kode error (dibaca src/app/login/page.tsx FE).
func loginErrorPath(code string) string {
	return "/login?error=" + url.QueryEscape(code)
}
