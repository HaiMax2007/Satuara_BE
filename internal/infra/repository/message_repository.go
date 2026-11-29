package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
)

// maxMessagesPerFetch membatasi jumlah pesan dalam satu respons.
const maxMessagesPerFetch = 1000

type messageRepository struct {
	db *gorm.DB
}

// NewMessageRepository membuat repository pesan. Tipe kembaliannya interface contracts.MessageRepository.
func NewMessageRepository(db *gorm.DB) contracts.MessageRepository {
	return &messageRepository{db: db}
}

// Create menyimpan pesan dan memperbarui conversations.last_message_at (urutan daftar percakapan).
func (r *messageRepository) Create(ctx context.Context, m *entity.Message) error {
	db := conn(ctx, r.db)
	if err := db.Create(m).Error; err != nil {
		return wrap(err, "create message")
	}
	err := db.Model(&entity.Conversation{}).Where("id = ?", m.ConversationID).Update("last_message_at", m.SentAt).Error
	return wrap(err, "touch conversation")
}

func (r *messageRepository) FindByConversation(ctx context.Context, conversationID string, after *time.Time) ([]entity.Message, error) {
	q := conn(ctx, r.db).Where("conversation_id = ?", conversationID)
	if after != nil {
		q = q.Where("sent_at > ?", *after)
	}
	var out []entity.Message
	err := q.Order("sent_at ASC, id ASC").Limit(maxMessagesPerFetch).Find(&out).Error
	return out, wrap(err, "list messages")
}

// FindLatest mengambil pesan terakhir tiap percakapan dengan DISTINCT ON (fitur Postgres).
func (r *messageRepository) FindLatest(ctx context.Context, conversationIDs []string) (map[string]entity.Message, error) {
	out := map[string]entity.Message{}
	if len(conversationIDs) == 0 {
		return out, nil
	}
	var rows []entity.Message
	err := conn(ctx, r.db).Raw(`SELECT DISTINCT ON (conversation_id) * FROM messages
		WHERE conversation_id IN ? ORDER BY conversation_id, sent_at DESC, id DESC`, conversationIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, wrap(err, "latest messages")
	}
	for _, m := range rows {
		out[m.ConversationID] = m
	}
	return out, nil
}

func (r *messageRepository) CountUnread(ctx context.Context, conversationIDs []string, sender string) (map[string]int, error) {
	if len(conversationIDs) == 0 {
		return map[string]int{}, nil
	}
	q := conn(ctx, r.db).Model(&entity.Message{}).
		Where("conversation_id IN ? AND sender = ? AND read_at IS NULL", conversationIDs, sender)
	return countBy(q, "conversation_id", "count unread")
}

func (r *messageRepository) MarkRead(ctx context.Context, conversationID, sender string, at time.Time) error {
	err := conn(ctx, r.db).Model(&entity.Message{}).
		Where("conversation_id = ? AND sender = ? AND read_at IS NULL", conversationID, sender).
		Update("read_at", at).Error
	return wrap(err, "mark read")
}
