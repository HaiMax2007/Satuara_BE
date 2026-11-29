package dto

import (
	"strings"
	"time"

	"satuara_be/domain/entity"
	"satuara_be/pkg/validator"
)

// MaxMessageLength sama dengan maxLength input chat di FE.
const MaxMessageLength = 4000

// LastMessage adalah ringkasan pesan terakhir.
type LastMessage struct {
	Body   string    `json:"body"`
	Sender string    `json:"sender"`
	SentAt time.Time `json:"sentAt"`
}

// Conversation adalah percakapan.
type Conversation struct {
	ID          string       `json:"id"`
	Kind        string       `json:"kind"`
	CaseCode    *string      `json:"caseCode"`
	Counselor   Counselor    `json:"counselor"`
	LastMessage *LastMessage `json:"lastMessage"`
	Unread      int          `json:"unread"`
}

// ChatMessage adalah satu pesan.
type ChatMessage struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversationId"`
	Sender         string    `json:"sender"`
	Body           string    `json:"body"`
	SentAt         time.Time `json:"sentAt"`
	Unread         bool      `json:"unread"`
}

// NewChatMessage mengubah entity.Message menjadi ChatMessage (isi sudah didekripsi).
func NewChatMessage(m *entity.Message, body string) ChatMessage {
	return ChatMessage{
		ID:             m.ID,
		ConversationID: m.ConversationID,
		Sender:         m.Sender,
		Body:           body,
		SentAt:         m.SentAt,
		Unread:         m.ReadAt == nil,
	}
}

// SendMessageRequest adalah body POST /conversations/{id}/messages.
type SendMessageRequest struct {
	Body string `json:"body"`
}

// Validate merapikan & memeriksa isi pesan (1–4000 karakter).
func (r *SendMessageRequest) Validate() error {
	r.Body = strings.TrimSpace(r.Body)
	v := validator.New()
	v.Check(r.Body != "", "body", "Pesan tidak boleh kosong.")
	v.Check(validator.Len(r.Body) <= MaxMessageLength, "body", "Pesan maksimal 4000 karakter.")
	return v.Err()
}
