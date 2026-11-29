package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// AuditLogService berisi log akses milik pengguna (PRD N1). Implementasinya ada di
// internal/app/auditlog/service.go.
type AuditLogService interface {
	// GetMyAuditLog mengembalikan log akses milik pengguna ini, terbaru dulu (maks. 100).
	GetMyAuditLog(ctx context.Context, a dto.Actor) ([]dto.AuditEntry, error)
}
