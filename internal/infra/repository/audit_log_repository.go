package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
)

type auditLogRepository struct {
	db *gorm.DB
}

// NewAuditLogRepository membuat repository log audit. Tipe kembaliannya interface contracts.AuditLogRepository.
func NewAuditLogRepository(db *gorm.DB) contracts.AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(ctx context.Context, log *entity.AuditLog) error {
	return wrap(conn(ctx, r.db).Create(log).Error, "create audit log "+log.Action)
}

func (r *auditLogRepository) FindByActor(ctx context.Context, userID string, limit int) ([]entity.AuditLog, error) {
	var out []entity.AuditLog
	err := conn(ctx, r.db).Where("actor_user_id = ?", userID).Order("at DESC").Limit(limit).Find(&out).Error
	return out, wrap(err, "list audit logs")
}
