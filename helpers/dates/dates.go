// Package dates berisi utilitas tanggal zona WIB (UTC+7) dan label tanggal Bahasa Indonesia,
// sama dengan src/lib/date.ts di FE.
package dates

import (
	"fmt"
	"strings"
	"time"
)

// WIB adalah zona Waktu Indonesia Barat. FixedZone supaya tidak bergantung pada tzdata di container.
var WIB = time.FixedZone("WIB", 7*60*60)

var (
	hari  = []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	bulan = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
)

// YMDLayout adalah format tanggal YYYY-MM-DD.
const YMDLayout = "2006-01-02"

// TodayYMD mengembalikan tanggal hari ini (WIB) dalam format YYYY-MM-DD.
func TodayYMD(now time.Time) string {
	return now.In(WIB).Format(YMDLayout)
}

// ParseYMD membaca YYYY-MM-DD sebagai tengah malam WIB.
func ParseYMD(s string) (time.Time, error) {
	return time.ParseInLocation(YMDLayout, s, WIB)
}

// AddDaysYMD menambah n hari ke tanggal YYYY-MM-DD.
func AddDaysYMD(ymd string, n int) (string, error) {
	t, err := ParseYMD(ymd)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, 0, n).Format(YMDLayout), nil
}

// ISOWeekday: Senin = 1 … Minggu = 7 (FE memakai 1–5 untuk Senin–Jumat).
func ISOWeekday(t time.Time) int {
	wd := int(t.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

// LabelHariPanjang: "2026-12-03" → "Kamis, 3 Des 2026".
func LabelHariPanjang(ymd string) string {
	t, err := ParseYMD(ymd)
	if err != nil {
		return ymd
	}
	return fmt.Sprintf("%s, %d %s %d", hari[t.Weekday()], t.Day(), bulan[t.Month()-1], t.Year())
}

// JamLabel: "13:00" → "13.00".
func JamLabel(hhmm string) string {
	return strings.Replace(hhmm, ":", ".", 1)
}
