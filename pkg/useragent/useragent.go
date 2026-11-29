// Package useragent membuat label perangkat singkat dari header User-Agent, mis. "Chrome · Windows".
// Dipakai di log audit; tidak menyimpan User-Agent mentah ke klien.
package useragent

import "strings"

// Label mengembalikan "<browser> · <OS>", atau "Perangkat tidak dikenal" bila kosong.
func Label(ua string) string {
	if strings.TrimSpace(ua) == "" {
		return "Perangkat tidak dikenal"
	}
	return browser(ua) + " · " + os(ua)
}

func browser(ua string) string {
	// Urutan penting: Edge & Opera juga memuat "Chrome", Chrome juga memuat "Safari".
	switch {
	case strings.Contains(ua, "Edg/"):
		return "Edge"
	case strings.Contains(ua, "OPR/") || strings.Contains(ua, "Opera"):
		return "Opera"
	case strings.Contains(ua, "SamsungBrowser"):
		return "Samsung Internet"
	case strings.Contains(ua, "Firefox/") || strings.Contains(ua, "FxiOS"):
		return "Firefox"
	case strings.Contains(ua, "Chrome/") || strings.Contains(ua, "CriOS"):
		return "Chrome"
	case strings.Contains(ua, "Safari/"):
		return "Safari"
	case strings.Contains(ua, "curl/"):
		return "curl"
	default:
		return "Browser lain"
	}
}

func os(ua string) string {
	switch {
	case strings.Contains(ua, "Android"):
		return "Android"
	case strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad"):
		return "iOS"
	case strings.Contains(ua, "Windows"):
		return "Windows"
	case strings.Contains(ua, "Mac OS X") || strings.Contains(ua, "Macintosh"):
		return "macOS"
	case strings.Contains(ua, "CrOS"):
		return "ChromeOS"
	case strings.Contains(ua, "Linux"):
		return "Linux"
	default:
		return "OS lain"
	}
}
