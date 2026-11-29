package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// CaseActivityRepository adalah "janji" cara mengakses aktivitas tiket.
// Implementasinya ada di internal/infra/repository/case_activity_repository.go (GORM).
type CaseActivityRepository interface {
	Create(ctx context.Context, a *entity.CaseActivity) error
	// FindByCase mengambil aktivitas kasus, terbaru dulu.
	FindByCase(ctx context.Context, caseCode string) ([]entity.CaseActivity, error)
}
