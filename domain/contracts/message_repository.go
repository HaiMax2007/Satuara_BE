package contracts

import (
	"context"
	"time"

	"satuara_be/domain/entity"
)

// MessageRepository adalah "janji" cara mengakses pesan chat.
// Implementasinya ada di internal/infra/repository/message_repository.go (GORM).
type MessageRepository interface {
	// Create menyimpan pesan dan memperbarui waktu pesan terakhir percakapannya.
	Create(ctx context.Context, m *entity.Message) error
	// FindByConversation mengambil pesan (urut naik). after (opsional): hanya pesan setelahnya (polling).
	FindByConversation(ctx context.Context, conversationID string, after *time.Time) ([]entity.Message, error)
	// FindLatest mengambil pesan terakhir tiap percakapan: id percakapan → pesan.
	FindLatest(ctx context.Context, conversationIDs []string) (map[string]entity.Message, error)
	// CountUnread menghitung pesan dari sender yang belum dibaca, per percakapan.
	CountUnread(ctx context.Context, conversationIDs []string, sender string) (map[string]int, error)
	// MarkRead menandai pesan dari sender di percakapan sudah dibaca.
	MarkRead(ctx context.Context, conversationID, sender string, at time.Time) error
}
