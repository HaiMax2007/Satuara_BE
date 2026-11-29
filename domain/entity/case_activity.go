package entity

import (
	"time"

	"satuara_be/domain/enums"
	"satuara_be/pkg/crypto"
)

// CaseActivity adalah cermin tabel case_activities: aktivitas tiket yang tampil ke konselor.
type CaseActivity struct {
	ID            string    `gorm:"primaryKey;size:40"`
	CaseCode      string    `gorm:"size:16;not null;index"`
	Label         string    `gorm:"size:200;not null"`
	By            *string   `gorm:"size:4"` // inisial konselor
	IsStageChange bool      `gorm:"not null;default:false"`
	At            time.Time `gorm:"not null;index"`
}

func (CaseActivity) TableName() string {
	return "case_activities"
}

// NewCaseActivity membuat aktivitas sistem (tanpa pelaku), mis. "Laporan masuk".
func NewCaseActivity(code, label string, at time.Time) *CaseActivity {
	return &CaseActivity{ID: crypto.NewID("act"), CaseCode: code, Label: label, At: at}
}

// NewStageChangeActivity membuat aktivitas "Tahap: <label>" oleh konselor berinisial by.
func NewStageChangeActivity(code, stage, by string, at time.Time) *CaseActivity {
	a := NewCaseActivity(code, "Tahap: "+enums.StageLabel[stage], at)
	a.By = &by
	a.IsStageChange = true
	return a
}
