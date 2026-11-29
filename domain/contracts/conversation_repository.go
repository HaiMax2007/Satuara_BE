package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// ConversationRepository adalah "janji" cara mengakses percakapan.
// Implementasinya ada di internal/infra/repository/conversation_repository.go (GORM).
type ConversationRepository interface {
	Create(ctx context.Context, c *entity.Conversation) error
	// FindByID mengembalikan errx.ErrConversationNotFound bila tidak ada.
	FindByID(ctx context.Context, id string) (*entity.Conversation, error)
	// FindListening mengambil ruang "ingin didengar dulu" milik mahasiswa, atau
	// errx.ErrConversationNotFound bila belum ada.
	FindListening(ctx context.Context, studentUserID string) (*entity.Conversation, error)
	// LockStudent mengunci (advisory lock, sampai transaksi selesai) pembuatan percakapan untuk satu
	// mahasiswa, supaya dua klik bersamaan tidak membuat dua ruang "ingin didengar dulu".
	LockStudent(ctx context.Context, studentUserID string) error
	FindByStudent(ctx context.Context, studentUserID string) ([]entity.Conversation, error)
	FindByCounselor(ctx context.Context, counselorID string) ([]entity.Conversation, error)
	// CountListening menghitung percakapan "tanpa_laporan" per konselor (pembagian beban ULTKSP).
	CountListening(ctx context.Context, counselorIDs []string) (map[string]int, error)
}
