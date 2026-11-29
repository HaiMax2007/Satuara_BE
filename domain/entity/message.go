package entity

import (
	"time"

	"satuara_be/pkg/crypto"
)

// Message adalah cermin tabel messages: pesan chat. Isinya terenkripsi.
type Message struct {
	ID             string     `gorm:"primaryKey;size:40"`
	ConversationID string     `gorm:"size:40;not null;index:idx_messages_conv_sent,priority:1"`
	Sender         string     `gorm:"size:16;not null"`
	BodyEnc        []byte     `gorm:"not null"`
	SentAt         time.Time  `gorm:"not null;index:idx_messages_conv_sent,priority:2"`
	ReadAt         *time.Time // dibaca penerima
}

func (Message) TableName() string {
	return "messages"
}

// NewMessage membuat pesan (isi sudah terenkripsi).
func NewMessage(conversationID, sender string, bodyEnc []byte, sentAt time.Time) *Message {
	return &Message{
		ID:             crypto.NewID("msg"),
		ConversationID: conversationID,
		Sender:         sender,
		BodyEnc:        bodyEnc,
		SentAt:         sentAt,
	}
}
