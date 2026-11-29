package unit

import (
	"bytes"
	"strings"
	"testing"

	"satuara_be/pkg/crypto"
	"satuara_be/pkg/device"
)

func key32(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestCipherRoundTrip(t *testing.T) {
	t.Parallel()
	c, err := crypto.NewCipher(key32(1))
	if err != nil {
		t.Fatal(err)
	}
	for _, plain := range []string{"", "cerita kejadian", strings.Repeat("x", 10_000)} {
		enc, err := c.EncryptString(plain)
		if err != nil {
			t.Fatalf("EncryptString(%d byte): %v", len(plain), err)
		}
		if len(plain) > 0 && bytes.Contains(enc, []byte(plain)) {
			t.Errorf("ciphertext memuat plaintext")
		}
		got, err := c.DecryptString(enc)
		if err != nil || got != plain {
			t.Errorf("DecryptString = %q, %v; want %q", got, err, plain)
		}
	}
}

func TestCipherNonceUnique(t *testing.T) {
	t.Parallel()
	c, _ := crypto.NewCipher(key32(1))
	a, _ := c.EncryptString("sama")
	b, _ := c.EncryptString("sama")
	if bytes.Equal(a, b) {
		t.Error("dua enkripsi teks yang sama menghasilkan ciphertext sama (nonce tidak acak)")
	}
}

func TestCipherRejectsTamperAndWrongKey(t *testing.T) {
	t.Parallel()
	c, _ := crypto.NewCipher(key32(1))
	other, _ := crypto.NewCipher(key32(2))
	enc, _ := c.EncryptString("rahasia")

	tampered := bytes.Clone(enc)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := c.Decrypt(tampered); err == nil {
		t.Error("Decrypt(data diubah) berhasil; want error")
	}
	if _, err := other.Decrypt(enc); err == nil {
		t.Error("Decrypt(kunci lain) berhasil; want error")
	}
	if _, err := c.Decrypt([]byte{1, 2, 3}); err == nil {
		t.Error("Decrypt(data pendek) berhasil; want error")
	}
	if _, err := crypto.NewCipher([]byte("pendek")); err == nil {
		t.Error("NewCipher(kunci < 32 byte) berhasil; want error")
	}
}

func TestHMACDeterministicPerKey(t *testing.T) {
	t.Parallel()
	a := crypto.HMACHex(key32(1), "budi@student.ub.ac.id")
	b := crypto.HMACHex(key32(1), "budi@student.ub.ac.id")
	c := crypto.HMACHex(key32(2), "budi@student.ub.ac.id")
	if a != b {
		t.Error("HMAC dengan kunci sama berbeda")
	}
	if a == c {
		t.Error("HMAC dengan kunci berbeda sama")
	}
	if strings.Contains(a, "budi") {
		t.Error("HMAC memuat email asli")
	}
}

func TestDeviceKey(t *testing.T) {
	t.Parallel()
	secret := []byte("rahasia-device-key-minimal-32-karakter!")
	value, id, err := device.Issue(secret)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := device.Verify(secret, value)
	if !ok || got != id {
		t.Fatalf("Verify(valid) = %q, %v; want %q, true", got, ok, id)
	}
	_, id2, _ := device.Issue(secret)
	if id == id2 {
		t.Error("dua device key sama")
	}

	idPart, _, _ := strings.Cut(value, ".")
	tests := []struct {
		name  string
		value string
	}{
		{"kosong", ""},
		{"tanpa tanda tangan", idPart},
		{"tanda tangan palsu", idPart + ".AAAAAAAAAAAAAAAAAAAAAA"},
		{"id dibuat sendiri", "AAAAAAAAAAAAAAAAAAAAAA." + strings.SplitN(value, ".", 2)[1]},
		{"secret lain", func() string { v, _, _ := device.Issue([]byte("secret-lain-yang-berbeda-sekali-1234")); return v }()},
		{"sampah", "abc.def.ghi"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, ok := device.Verify(secret, tt.value); ok {
				t.Errorf("Verify(%q) = ok; want ditolak", tt.value)
			}
		})
	}
	if s := device.Short(id); len(s) != 6 {
		t.Errorf("Short(%q) = %q; want 6 karakter", id, s)
	}
}
