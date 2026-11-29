package dto

import (
	"time"

	"satuara_be/domain/entity"
)

// StageEvent adalah satu baris riwayat tahap.
type StageEvent struct {
	Stage string    `json:"stage"`
	At    time.Time `json:"at"`
}

// NewStageHistory mengubah riwayat tahap (urut naik). Tidak pernah nil (FE mengharapkan array).
func NewStageHistory(events []entity.CaseStageEvent) []StageEvent {
	out := make([]StageEvent, 0, len(events))
	for _, e := range events {
		out = append(out, StageEvent{Stage: e.Stage, At: e.At})
	}
	return out
}

// WitnessStatus adalah status tanda tangan saksi (email disamarkan).
type WitnessStatus struct {
	Slot        int        `json:"slot"`
	MaskedEmail string     `json:"maskedEmail"`
	Signed      bool       `json:"signed"`
	SignedAt    *time.Time `json:"signedAt"`
}

// NewWitnessStatuses mengubah saksi menjadi status tanda tangan. Tidak pernah nil.
func NewWitnessStatuses(ws []entity.Witness) []WitnessStatus {
	out := make([]WitnessStatus, 0, len(ws))
	for i := range ws {
		out = append(out, WitnessStatus{
			Slot:        ws[i].Slot,
			MaskedEmail: ws[i].MaskedEmail,
			Signed:      ws[i].IsSigned(),
			SignedAt:    ws[i].SignedAt,
		})
	}
	return out
}

// CaseSummary adalah tampilan kasus untuk pelapor (tracker).
type CaseSummary struct {
	Code           string          `json:"code"`
	Stage          string          `json:"stage"`
	Urgency        string          `json:"urgency"`
	Counselor      Counselor       `json:"counselor"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	Deadline       *time.Time      `json:"deadline"`
	StageHistory   []StageEvent    `json:"stageHistory"`
	Witnesses      []WitnessStatus `json:"witnesses"`
	ConversationID string          `json:"conversationId"`
}

// NewCaseSummary membentuk CaseSummary dari kasus beserta data pendukungnya.
func NewCaseSummary(c *entity.Case, counselor Counselor, events []entity.CaseStageEvent, ws []entity.Witness) CaseSummary {
	return CaseSummary{
		Code:           c.Code,
		Stage:          c.Stage,
		Urgency:        c.Urgency,
		Counselor:      counselor,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
		Deadline:       c.Deadline,
		StageHistory:   NewStageHistory(events),
		Witnesses:      NewWitnessStatuses(ws),
		ConversationID: c.ConversationID,
	}
}
