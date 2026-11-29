package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
)

type conversationRepository struct {
	db *gorm.DB
}

// NewConversationRepository membuat repository percakapan. Tipe kembaliannya interface
// contracts.ConversationRepository.
func NewConversationRepository(db *gorm.DB) contracts.ConversationRepository {
	return &conversationRepository{db: db}
}

func (r *conversationRepository) Create(ctx context.Context, c *entity.Conversation) error {
	return wrap(conn(ctx, r.db).Create(c).Error, "create conversation")
}

func (r *conversationRepository) FindByID(ctx context.Context, id string) (*entity.Conversation, error) {
	return findOne[entity.Conversation](conn(ctx, r.db).Where("id = ?", id), errx.ErrConversationNotFound, "find conversation")
}

func (r *conversationRepository) FindListening(ctx context.Context, studentUserID string) (*entity.Conversation, error) {
	q := conn(ctx, r.db).Where("student_user_id = ? AND kind = ?", studentUserID, enums.ConversationTanpaLaporan).
		Order("created_at ASC")
	return findOne[entity.Conversation](q, errx.ErrConversationNotFound, "find listening conversation")
}

// LockStudent: pg_advisory_xact_lock dilepas otomatis saat transaksi selesai.
func (r *conversationRepository) LockStudent(ctx context.Context, studentUserID string) error {
	err := conn(ctx, r.db).Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "listening:"+studentUserID).Error
	return wrap(err, "lock student")
}

func (r *conversationRepository) FindByStudent(ctx context.Context, studentUserID string) ([]entity.Conversation, error) {
	var out []entity.Conversation
	err := conn(ctx, r.db).Where("student_user_id = ?", studentUserID).Find(&out).Error
	return out, wrap(err, "list student conversations")
}

func (r *conversationRepository) FindByCounselor(ctx context.Context, counselorID string) ([]entity.Conversation, error) {
	var out []entity.Conversation
	err := conn(ctx, r.db).Where("counselor_id = ?", counselorID).Find(&out).Error
	return out, wrap(err, "list counselor conversations")
}

func (r *conversationRepository) CountListening(ctx context.Context, counselorIDs []string) (map[string]int, error) {
	if len(counselorIDs) == 0 {
		return map[string]int{}, nil
	}
	q := conn(ctx, r.db).Model(&entity.Conversation{}).
		Where("counselor_id IN ? AND kind = ?", counselorIDs, enums.ConversationTanpaLaporan)
	return countBy(q, "counselor_id", "count listening conversations")
}
