package contracts

import (
	"context"
	"time"

	"satuara_be/domain/dto"
)

// ChatService berisi chat "ingin didengar dulu" (F5) dan ruang chat per tiket (F10). Hanya pelapor &
// konselor terkait yang bisa membuka percakapan. Implementasinya ada di internal/app/chat/service.go.
type ChatService interface {
	// GetConversations: percakapan milik pengguna, urut pesan terakhir terbaru.
	GetConversations(ctx context.Context, a dto.Actor) ([]dto.Conversation, error)
	// StartListening mengembalikan ruang "ingin didengar dulu" milik mahasiswa, atau membuatnya dengan
	// konselor ULTKSP aktif yang paling sedikit menangani percakapan serupa.
	StartListening(ctx context.Context, a dto.Actor) (*dto.Conversation, error)
	// GetMessages: pesan percakapan (urut naik). after (opsional) dipakai polling.
	GetMessages(ctx context.Context, a dto.Actor, conversationID string, after *time.Time) ([]dto.ChatMessage, error)
	// SendMessage mengirim pesan. Pengirim ditentukan dari peran sesi, bukan dari body.
	SendMessage(ctx context.Context, a dto.Actor, conversationID string, req dto.SendMessageRequest) (*dto.ChatMessage, error)
	// MarkRead menandai pesan dari pihak lain sudah dibaca.
	MarkRead(ctx context.Context, a dto.Actor, conversationID string) error
}
