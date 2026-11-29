// Package crypto membungkus primitif kriptografi standar Go untuk kebutuhan PRD N1:
//
//   - Cipher: AES-256-GCM untuk data sensitif (isi laporan, pesan, data saksi, file bukti).
//     Format simpan: nonce (12 byte) ‖ ciphertext+tag. Setiap enkripsi memakai nonce acak baru.
//   - HMAC-SHA256 untuk email login (bisa dicari, tidak bisa dibalik tanpa kunci).
//   - Token acak dari crypto/rand untuk sesi, perangkat, dan tautan saksi.
//
// Tidak ada algoritma buatan sendiri; semuanya dari standard library.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrDecrypt dikembalikan bila ciphertext rusak atau kuncinya berbeda. Detail sengaja tidak dibocorkan.
var ErrDecrypt = errors.New("decrypt failed")

// Cipher mengenkripsi/mendekripsi data dengan AES-256-GCM. Aman dipakai bersamaan oleh banyak goroutine.
type Cipher struct {
	aead cipher.AEAD
}

// NewCipher membuat Cipher dari kunci 32 byte.
func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new aes cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt mengenkripsi plaintext. Hasil: nonce ‖ ciphertext.
func (c *Cipher) Encrypt(plaintext []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize(), c.aead.NonceSize()+len(plaintext)+c.aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("read nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt membalik Encrypt. Data yang diubah sedikit pun akan gagal (GCM memeriksa tag).
func (c *Cipher) Decrypt(data []byte) ([]byte, error) {
	ns := c.aead.NonceSize()
	if len(data) < ns+c.aead.Overhead() {
		return nil, ErrDecrypt
	}
	out, err := c.aead.Open(nil, data[:ns], data[ns:], nil)
	if err != nil {
		return nil, ErrDecrypt
	}
	return out, nil
}

// EncryptString adalah Encrypt untuk teks. String kosong tetap dienkripsi (panjang tidak bocor dari NULL).
func (c *Cipher) EncryptString(s string) ([]byte, error) {
	return c.Encrypt([]byte(s))
}

// DecryptString membalik EncryptString. Data nil/kosong dianggap teks kosong.
func (c *Cipher) DecryptString(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	b, err := c.Decrypt(data)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// EncryptJSON mengenkripsi v sebagai JSON (mis. isi kejadian, daftar saksi draf).
func (c *Cipher) EncryptJSON(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal json: %w", err)
	}
	return c.Encrypt(b)
}

// DecryptJSON membalik EncryptJSON ke v. Data nil/kosong dibiarkan (v tetap nilai nolnya).
func (c *Cipher) DecryptJSON(data []byte, v any) error {
	if len(data) == 0 {
		return nil
	}
	b, err := c.Decrypt(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// HMACHex menghitung HMAC-SHA256(key, data) dalam hex.
func HMACHex(key []byte, data string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return hex.EncodeToString(m.Sum(nil))
}

// HMACEqual membandingkan dua MAC hex dalam waktu konstan.
func HMACEqual(a, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}

// SHA256Hex menghitung SHA-256 dalam hex. Dipakai untuk menyimpan token (sesi, tautan saksi):
// token aslinya acak 32 byte, jadi tidak perlu salt.
func SHA256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// RandomToken menghasilkan n byte acak dalam base64url tanpa padding (aman untuk URL & cookie).
func RandomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// RandomHex menghasilkan n byte acak dalam hex (untuk ID & nama file).
func RandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// NewID membuat ID acak berawalan, mis. NewID("u") → "u_3f9a...". Panik hanya bila crypto/rand rusak
// (sistem operasi tidak bisa memberi entropi), kondisi yang memang tidak bisa dipulihkan.
func NewID(prefix string) string {
	h, err := RandomHex(12)
	if err != nil {
		panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
	}
	return prefix + "_" + h
}
