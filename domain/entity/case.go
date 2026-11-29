package entity

import (
	"time"

	"satuara_be/domain/enums"
)

// NearDeadlineWindow: tiket dianggap mendekati batas waktu bila sisa ≤ 5 hari (sama dengan FE).
const NearDeadlineWindow = 5 * 24 * time.Hour

// Case adalah cermin tabel cases: laporan yang sudah dikirim (tiket untuk konselor).
type Case struct {
	Code           string     `gorm:"primaryKey;size:16"` // SAT-0013
	OwnerUserID    string     `gorm:"size:40;not null;index"`
	CounselorID    string     `gorm:"size:40;not null;index"`
	Stage          string     `gorm:"size:20;not null;index"`
	Urgency        string     `gorm:"size:16;not null"`
	IncidentEnc    []byte     `gorm:"not null"` // Incident terenkripsi
	Deadline       *time.Time `gorm:"index"`
	ConversationID string     `gorm:"size:40;not null"`
	IsSimulation   bool       `gorm:"not null;default:false"` // data seed demo
	CreatedAt      time.Time  `gorm:"not null;index"`
	UpdatedAt      time.Time  `gorm:"not null"`
}

func (Case) TableName() string {
	return "cases"
}

// NewCase membuat kasus baru di tahap "diterima" dengan batas waktu now + deadlineIn.
func NewCase(code, ownerUserID, counselorID, urgency string, incidentEnc []byte, conversationID string,
	deadlineIn time.Duration, now time.Time,
) *Case {
	deadline := now.Add(deadlineIn)
	return &Case{
		Code:           code,
		OwnerUserID:    ownerUserID,
		CounselorID:    counselorID,
		Stage:          enums.StageDiterima,
		Urgency:        urgency,
		IncidentEnc:    incidentEnc,
		Deadline:       &deadline,
		ConversationID: conversationID,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// IsUrgent bernilai true bila pelapor menandai laporan mendesak.
func (c *Case) IsUrgent() bool {
	return c.Urgency == enums.UrgencyMendesak
}

// IsDone bernilai true bila kasus sudah di tahap selesai.
func (c *Case) IsDone() bool {
	return c.Stage == enums.StageSelesai
}

// IsOwnedBy bernilai true bila kasus milik pengguna userID (pelapor).
func (c *Case) IsOwnedBy(userID string) bool {
	return c.OwnerUserID == userID
}

// IsHandledBy bernilai true bila kasus ditangani konselor counselorID.
func (c *Case) IsHandledBy(counselorID string) bool {
	return counselorID != "" && c.CounselorID == counselorID
}

// NearDeadline: tahap bukan selesai dan sisa waktu ≤ 5 hari (termasuk yang sudah lewat).
func (c *Case) NearDeadline(now time.Time) bool {
	if c.IsDone() || c.Deadline == nil {
		return false
	}
	return c.Deadline.Sub(now) <= NearDeadlineWindow
}

// ChangeStage mengubah tahap. false bila tahapnya sama (tidak ada perubahan).
func (c *Case) ChangeStage(stage string, now time.Time) bool {
	if c.Stage == stage {
		return false
	}
	c.Stage = stage
	c.UpdatedAt = now
	return true
}

// CompareTickets mengurutkan tiket konselor untuk slices.SortFunc (negatif = a lebih dulu):
// mendesak yang belum selesai dulu, lalu belum selesai sebelum selesai, lalu batas waktu terdekat,
// lalu yang terbaru diperbarui.
func CompareTickets(a, b *Case) int {
	au, bu := a.IsUrgent() && !a.IsDone(), b.IsUrgent() && !b.IsDone()
	if au != bu {
		if au {
			return -1
		}
		return 1
	}
	if a.IsDone() != b.IsDone() {
		if a.IsDone() {
			return 1
		}
		return -1
	}
	switch {
	case a.Deadline != nil && b.Deadline != nil && !a.Deadline.Equal(*b.Deadline):
		return a.Deadline.Compare(*b.Deadline)
	case a.Deadline != nil && b.Deadline == nil:
		return -1
	case a.Deadline == nil && b.Deadline != nil:
		return 1
	}
	return b.UpdatedAt.Compare(a.UpdatedAt)
}
