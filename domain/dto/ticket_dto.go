package dto

import (
	"time"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
)

// TicketRow adalah baris tiket di dasbor konselor.
type TicketRow struct {
	Code            string     `json:"code"`
	Stage           string     `json:"stage"`
	Urgency         string     `json:"urgency"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	Deadline        *time.Time `json:"deadline"`
	NearDeadline    bool       `json:"nearDeadline"`
	WitnessesSigned int        `json:"witnessesSigned"`
	WitnessesTotal  int        `json:"witnessesTotal"`
	UnreadMessages  int        `json:"unreadMessages"`
}

// NewTicketRow membentuk TicketRow. unread = pesan pelapor yang belum dibaca konselor.
func NewTicketRow(c *entity.Case, ws []entity.Witness, unread int, now time.Time) TicketRow {
	return TicketRow{
		Code:            c.Code,
		Stage:           c.Stage,
		Urgency:         c.Urgency,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
		Deadline:        c.Deadline,
		NearDeadline:    c.NearDeadline(now),
		WitnessesSigned: entity.CountSigned(ws),
		WitnessesTotal:  len(ws),
		UnreadMessages:  unread,
	}
}

// TicketSummary adalah ringkasan angka di dasbor konselor.
type TicketSummary struct {
	Urgent             int `json:"urgent"`
	AwaitingValidation int `json:"awaitingValidation"`
	NearDeadline       int `json:"nearDeadline"`
}

// ActivityLog adalah aktivitas tiket.
type ActivityLog struct {
	ID            string    `json:"id"`
	Label         string    `json:"label"`
	At            time.Time `json:"at"`
	By            *string   `json:"by"`
	IsStageChange bool      `json:"isStageChange"`
}

// NewActivityLogs mengubah aktivitas tiket. Tidak pernah nil.
func NewActivityLogs(acts []entity.CaseActivity) []ActivityLog {
	out := make([]ActivityLog, 0, len(acts))
	for _, a := range acts {
		out = append(out, ActivityLog{ID: a.ID, Label: a.Label, At: a.At, By: a.By, IsStageChange: a.IsStageChange})
	}
	return out
}

// TicketEvidence adalah bukti yang bisa dibuka konselor lewat signed URL (url null = tidak ada file).
type TicketEvidence struct {
	ID       string  `json:"id"`
	FileName string  `json:"fileName"`
	URL      *string `json:"url"`
}

// TicketIncident adalah isi kejadian tanpa urgensi.
type TicketIncident struct {
	Location string `json:"location"`
	Activity string `json:"activity"`
	Story    string `json:"story"`
}

// TicketDetail adalah detail tiket TANPA identitas pelapor.
type TicketDetail struct {
	TicketRow
	Incident       TicketIncident   `json:"incident"`
	Evidence       []TicketEvidence `json:"evidence"`
	Witnesses      []WitnessStatus  `json:"witnesses"`
	Activity       []ActivityLog    `json:"activity"`
	ConversationID string           `json:"conversationId"`
}

// StageUpdate adalah body PATCH /counselor/tickets/{code}/stage.
type StageUpdate struct {
	Stage string `json:"stage"`
}

// Validate memastikan tahap dikenal.
func (r *StageUpdate) Validate() error {
	if !enums.IsStage(r.Stage) {
		return errx.ErrInvalidStage
	}
	return nil
}
