// Package entity berisi struct tabel database (GORM) beserta aturan bisnis yang melekat pada datanya.
//
// Kolom berakhiran _enc berisi data terenkripsi AES-256-GCM (pkg/crypto); kolom berakhiran _hmac berisi
// HMAC-SHA256 untuk pencarian. Developer yang membuka database tidak bisa membaca isi laporan, pesan,
// data saksi, maupun email login (PRD N1).
package entity

// Faculty adalah cermin tabel faculties: fakultas di UB (data referensi, diisi database.SeedFaculties).
type Faculty struct {
	ID        string `gorm:"primaryKey;size:32"` // slug, mis. "filkom"
	Name      string `gorm:"size:120;not null"`
	SortOrder int    `gorm:"not null;default:0"`
}

func (Faculty) TableName() string {
	return "faculties"
}
