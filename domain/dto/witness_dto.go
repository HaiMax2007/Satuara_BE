package dto

import (
	"time"

	"satuara_be/domain/entity"
	"satuara_be/pkg/validator"
)

// WitnessSignInfo adalah status tautan saksi (GET /witness/sign/{token}).
type WitnessSignInfo struct {
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

// WitnessSignPayload adalah body POST /witness/sign/{token}.
type WitnessSignPayload struct {
	FullName         string `json:"fullName"`
	Signature        string `json:"signature"`
	ConsentToContact *bool  `json:"consentToContact"`
}

// Validate merapikan nama, lalu memeriksa nama (3–100), tanda tangan PNG, dan pilihan persetujuan.
func (p *WitnessSignPayload) Validate() error {
	p.FullName = validator.CollapseSpaces(p.FullName)
	v := validator.New()
	v.Check(validator.Len(p.FullName) >= 3 && validator.Len(p.FullName) <= 100, "fullName", "Nama lengkap 3–100 karakter.")
	v.Check(entity.ValidSignature(p.Signature), "signature", "Tanda tangan belum diisi atau formatnya tidak valid.")
	v.Check(p.ConsentToContact != nil, "consentToContact", "Pilih apakah kamu bersedia dihubungi.")
	return v.Err()
}

// WitnessInvite adalah satu email undangan tanda tangan untuk saksi. Token asli hanya ada di memori &
// email; database menyimpan hash-nya.
type WitnessInvite struct {
	Name      string
	Email     string
	Token     string
	ExpiresAt time.Time
}
