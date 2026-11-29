package entity

import (
	"encoding/base64"
	"slices"
	"strings"
	"time"

	"satuara_be/domain/enums"
	"satuara_be/pkg/crypto"
)

// MaxSignatureBytes adalah ukuran maksimal gambar tanda tangan (PNG) setelah decode.
const MaxSignatureBytes = 300 << 10

// pngMagic adalah 8 byte awal file PNG.
var pngMagic = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

// Witness adalah cermin tabel witnesses: saksi pada kasus beserta tautan tanda tangan sekali pakai.
// Token asli hanya dikirim lewat email; database menyimpan SHA-256-nya.
type Witness struct {
	ID               string    `gorm:"primaryKey;size:40"`
	CaseCode         string    `gorm:"size:16;not null;index"`
	Slot             int       `gorm:"not null"`
	NameEnc          []byte    `gorm:"not null"`
	EmailEnc         []byte    `gorm:"not null"`
	MaskedEmail      string    `gorm:"size:120;not null"`
	TokenHash        string    `gorm:"size:64;not null;uniqueIndex"`
	ExpiresAt        time.Time `gorm:"not null"`
	UsedAt           *time.Time
	FullNameEnc      []byte
	SignatureEnc     []byte
	ConsentToContact bool `gorm:"not null;default:false"`
	SignedAt         *time.Time
}

func (Witness) TableName() string {
	return "witnesses"
}

// NewWitness membuat saksi ke-slot untuk kasus code. email dipakai untuk email tersamar.
func NewWitness(code string, slot int, nameEnc, emailEnc []byte, email, tokenHash string, expiresAt time.Time) Witness {
	return Witness{
		ID:          crypto.NewID("wit"),
		CaseCode:    code,
		Slot:        slot,
		NameEnc:     nameEnc,
		EmailEnc:    emailEnc,
		MaskedEmail: MaskEmail(email),
		TokenHash:   tokenHash,
		ExpiresAt:   expiresAt,
	}
}

// LinkStatus menghitung status tautan: terpakai, kedaluwarsa, atau aktif.
func (w *Witness) LinkStatus(now time.Time) string {
	switch {
	case w.UsedAt != nil:
		return enums.WitnessLinkTerpakai
	case !now.Before(w.ExpiresAt):
		return enums.WitnessLinkKedaluwarsa
	default:
		return enums.WitnessLinkAktif
	}
}

// IsSigned bernilai true bila saksi sudah menandatangani.
func (w *Witness) IsSigned() bool {
	return w.SignedAt != nil
}

// Sign menyimpan nama lengkap & tanda tangan (sudah terenkripsi) dan menghanguskan tautan.
func (w *Witness) Sign(fullNameEnc, signatureEnc []byte, consentToContact bool, now time.Time) {
	w.FullNameEnc = fullNameEnc
	w.SignatureEnc = signatureEnc
	w.ConsentToContact = consentToContact
	w.UsedAt = &now
	w.SignedAt = &now
}

// CountSigned menghitung saksi yang sudah menandatangani.
func CountSigned(ws []Witness) int {
	n := 0
	for i := range ws {
		if ws[i].IsSigned() {
			n++
		}
	}
	return n
}

// MaskEmail: "andi@contoh.com" → "a***@contoh.com" (sama dengan samarkanEmail di FE).
func MaskEmail(email string) string {
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || domain == "" {
		return "***"
	}
	return string([]rune(local)[0]) + "***@" + domain
}

// ValidSignature mengecek "data:image/png;base64,..." berisi PNG asli dan ≤ 300 KB.
func ValidSignature(dataURL string) bool {
	payload, ok := strings.CutPrefix(dataURL, "data:image/png;base64,")
	if !ok || payload == "" || base64.StdEncoding.DecodedLen(len(payload)) > MaxSignatureBytes+3 {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil || len(raw) > MaxSignatureBytes || len(raw) < len(pngMagic) {
		return false
	}
	return slices.Equal(raw[:len(pngMagic)], pngMagic)
}
