package entity

import (
	"time"

	"satuara_be/domain/enums"
	"satuara_be/pkg/crypto"
)

// Conversation adalah cermin tabel conversations: ruang chat per tiket (kind "tiket") atau
// "ingin didengar dulu" (kind "tanpa_laporan").
type Conversation struct {
	ID            string     `gorm:"primaryKey;size:40"`
	Kind          string     `gorm:"size:16;not null"`
	CaseCode      *string    `gorm:"size:16;uniqueIndex"`
	StudentUserID string     `gorm:"size:40;not null;index"`
	CounselorID   string     `gorm:"size:40;not null;index"`
	LastMessageAt *time.Time `gorm:"index"`
	CreatedAt     time.Time  `gorm:"not null"`
}

func (Conversation) TableName() string {
	return "conversations"
}

// NewTicketConversation membuat ruang chat untuk kasus code.
func NewTicketConversation(code, studentUserID, counselorID string, now time.Time) *Conversation {
	return &Conversation{
		ID:            crypto.NewID("conv"),
		Kind:          enums.ConversationTiket,
		CaseCode:      &code,
		StudentUserID: studentUserID,
		CounselorID:   counselorID,
		CreatedAt:     now,
	}
}

// NewListeningConversation membuat ruang "ingin didengar dulu" (tanpa laporan) dengan konselor ULTKSP.
func NewListeningConversation(studentUserID, counselorID string, now time.Time) *Conversation {
	return &Conversation{
		ID:            crypto.NewID("conv"),
		Kind:          enums.ConversationTanpaLaporan,
		StudentUserID: studentUserID,
		CounselorID:   counselorID,
		CreatedAt:     now,
	}
}

// IsParticipant bernilai true bila pengguna boleh membuka percakapan: pelapornya sendiri, atau
// konselor yang ditujukan.
func (c *Conversation) IsParticipant(role, userID, counselorID string) bool {
	switch role {
	case enums.RoleMahasiswa:
		return c.StudentUserID == userID
	case enums.RoleKonselor:
		return counselorID != "" && c.CounselorID == counselorID
	default:
		return false
	}
}
