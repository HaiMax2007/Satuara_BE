package entity

import (
	"time"

	"satuara_be/pkg/crypto"
)

// ReportDraft adalah cermin tabel report_drafts: draf laporan, satu per mahasiswa (user_id unik).
type ReportDraft struct {
	ID             string  `gorm:"primaryKey;size:40"`
	UserID         string  `gorm:"size:40;not null;uniqueIndex"`
	FacultyID      *string `gorm:"size:32"`
	CounselorID    *string `gorm:"size:40"`
	IncidentEnc    []byte  // Incident terenkripsi
	Urgency        *string `gorm:"size:16"`
	WitnessesEnc   []byte  // []DraftWitness terenkripsi
	WitnessConsent bool    `gorm:"not null;default:false"`
	LastStep       string  `gorm:"size:16;not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (ReportDraft) TableName() string {
	return "report_drafts"
}

// NewReportDraft membuat draf kosong di langkah pertama formulir.
func NewReportDraft(userID string, now time.Time) *ReportDraft {
	return &ReportDraft{ID: crypto.NewID("draft"), UserID: userID, LastStep: "konselor", CreatedAt: now, UpdatedAt: now}
}
