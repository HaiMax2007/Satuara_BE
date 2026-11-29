// Package signedurl membuat & memeriksa URL bertanda tangan HMAC yang berumur pendek.
//
// Dipakai untuk file bukti di detail tiket: /api/<versi>/files/evidence/<id>?exp=<unix>&sig=<hmac>.
// URL tetap mewajibkan sesi konselor pemilik tiket; tanda tangan hanya membatasi umur & mencegah
// id ditebak/ditukar.
package signedurl

import (
	"net/url"
	"strconv"
	"time"

	"satuara_be/pkg/crypto"
)

// Signer menandatangani id + waktu kedaluwarsa dengan HMAC-SHA256.
type Signer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// New membuat Signer dengan umur tautan ttl.
func New(secret []byte, ttl time.Duration, now func() time.Time) *Signer {
	return &Signer{secret: secret, ttl: ttl, now: now}
}

// URL membuat path + query bertanda tangan, mis. URL("/api/v1/files/evidence/", "evidence", "ev_1").
// scope membedakan jenis file supaya tanda tangan satu jenis tidak berlaku untuk jenis lain.
func (s *Signer) URL(basePath, scope, id string) string {
	exp := strconv.FormatInt(s.now().Add(s.ttl).Unix(), 10)
	q := url.Values{"exp": {exp}, "sig": {s.sig(scope, id, exp)}}
	return basePath + url.PathEscape(id) + "?" + q.Encode()
}

// Verify mengecek tanda tangan & masa berlaku.
func (s *Signer) Verify(scope, id, exp, sig string) bool {
	n, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || s.now().Unix() > n {
		return false
	}
	return crypto.HMACEqual(sig, s.sig(scope, id, exp))
}

func (s *Signer) sig(scope, id, exp string) string {
	return crypto.HMACHex(s.secret, scope+":"+id+":"+exp)
}
