package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// AuditLogRepository adalah "janji" cara mengakses log audit. Log ditulis di dalam transaksi fitur yang
// bersangkutan, jadi aktivitas & perubahan datanya selalu tersimpan bersama.
// Implementasinya ada di internal/infra/repository/audit_log_repository.go (GORM).
type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	// FindByActor mengambil log milik userID, terbaru dulu, maksimal limit baris.
	FindByActor(ctx context.Context, userID string, limit int) ([]entity.AuditLog, error)
}
