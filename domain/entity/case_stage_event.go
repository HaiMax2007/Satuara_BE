package entity

import "time"

// CaseStageEvent adalah cermin tabel case_stage_events: riwayat tahap kasus (stageHistory di FE).
type CaseStageEvent struct {
	ID       uint      `gorm:"primaryKey"`
	CaseCode string    `gorm:"size:16;not null;index"`
	Stage    string    `gorm:"size:20;not null"`
	At       time.Time `gorm:"not null"`
}

func (CaseStageEvent) TableName() string {
	return "case_stage_events"
}

// NewCaseStageEvent mencatat kasus code masuk tahap stage pada waktu at.
func NewCaseStageEvent(code, stage string, at time.Time) *CaseStageEvent {
	return &CaseStageEvent{CaseCode: code, Stage: stage, At: at}
}
