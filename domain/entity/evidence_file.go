package entity

import (
	"time"

	"satuara_be/pkg/crypto"
)

// EvidenceFile adalah cermin tabel evidence_files: file bukti terenkripsi. Milik draf (DraftID) sampai
// laporan dikirim, lalu milik kasus (CaseCode).
type EvidenceFile struct {
	ID          string  `gorm:"primaryKey;size:40"`
	DraftID     *string `gorm:"size:40;index"`
	CaseCode    *string `gorm:"size:16;index"`
	Slot        int     `gorm:"not null"`
	FileNameEnc []byte  `gorm:"not null"`
	Size        int64   `gorm:"not null"`
	MimeType    string  `gorm:"size:64;not null"`
	StorageKey  string  `gorm:"size:200;not null"`
	StorageURL  string  `gorm:"size:500;not null;default:''"` // URL Cloudinary (isi file tetap terenkripsi)
	UploadedAt  time.Time
}

func (EvidenceFile) TableName() string {
	return "evidence_files"
}

// NewEvidenceFile membuat data bukti untuk file yang SUDAH disimpan di penyimpanan (key & url).
func NewEvidenceFile(draftID string, slot int, fileNameEnc []byte, size int64, mimeType, storageKey, storageURL string, now time.Time) *EvidenceFile {
	return &EvidenceFile{
		ID:          crypto.NewID("ev"),
		DraftID:     &draftID,
		Slot:        slot,
		FileNameEnc: fileNameEnc,
		Size:        size,
		MimeType:    mimeType,
		StorageKey:  storageKey,
		StorageURL:  storageURL,
		UploadedAt:  now,
	}
}

// HasFile bernilai false untuk bukti contoh (data demo) yang tidak punya file asli.
func (e *EvidenceFile) HasFile() bool {
	return e.StorageKey != ""
}

// BelongsToDraft bernilai true bila bukti masih milik draf draftID.
func (e *EvidenceFile) BelongsToDraft(draftID string) bool {
	return e.DraftID != nil && *e.DraftID == draftID
}

// FilledSlots bernilai true bila bukti mengisi TEPAT slot 1 sampai n, masing-masing satu file.
func FilledSlots(files []EvidenceFile, n int) bool {
	if len(files) != n {
		return false
	}
	seen := make(map[int]bool, n)
	for _, f := range files {
		if f.Slot < 1 || f.Slot > n || seen[f.Slot] {
			return false
		}
		seen[f.Slot] = true
	}
	return true
}
