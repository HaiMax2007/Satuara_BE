// Package device membuat dan memeriksa "device key": penanda unik per perangkat/browser.
//
// Nilai cookie berbentuk "<id>.<sig>":
//   - id  = 16 byte acak (base64url)
//   - sig = HMAC-SHA256(secret, id), dipotong 16 byte (base64url)
//
// Device key dipakai untuk rate limit per perangkat (bukan per IP: semua request lewat proxy Next.js dan
// WiFi kampus berbagi IP), mengikat sesi login ke perangkat, dan label perangkat di log audit.
// Tanpa secret, klien tidak bisa membuat id palsu yang lolos verifikasi.
package device

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	idBytes  = 16
	sigBytes = 16
)

var enc = base64.RawURLEncoding

// Issue membuat device key baru. Mengembalikan nilai cookie dan id-nya.
func Issue(secret []byte) (cookieValue, id string, err error) {
	raw := make([]byte, idBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("read random: %w", err)
	}
	id = enc.EncodeToString(raw)
	return id + "." + sign(secret, id), id, nil
}

// Verify memeriksa nilai cookie. ok=false bila kosong, rusak, atau tanda tangan tidak cocok.
func Verify(secret []byte, cookieValue string) (id string, ok bool) {
	id, sig, found := strings.Cut(cookieValue, ".")
	if !found || len(id) != enc.EncodedLen(idBytes) || len(sig) != enc.EncodedLen(sigBytes) {
		return "", false
	}
	if _, err := enc.DecodeString(id); err != nil {
		return "", false
	}
	if !hmac.Equal([]byte(sig), []byte(sign(secret, id))) {
		return "", false
	}
	return id, true
}

// Short adalah 6 karakter awal id, cukup untuk membedakan perangkat di log audit tanpa membuka id penuh.
func Short(id string) string {
	if len(id) <= 6 {
		return id
	}
	return id[:6]
}

func sign(secret []byte, id string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("device:" + id))
	return enc.EncodeToString(m.Sum(nil)[:sigBytes])
}
