package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// EvidenceFileRepository adalah "janji" cara mengakses data file bukti (isi file ada di FileStorage).
// Implementasinya ada di internal/infra/repository/evidence_file_repository.go (GORM).
type EvidenceFileRepository interface {
	// FindByDraft mengambil bukti milik draf, urut slot.
	FindByDraft(ctx context.Context, draftID string) ([]entity.EvidenceFile, error)
	// FindByCase mengambil bukti milik kasus, urut slot.
	FindByCase(ctx context.Context, caseCode string) ([]entity.EvidenceFile, error)
	// FindByID mengembalikan errx.ErrEvidenceNotFound bila tidak ada.
	FindByID(ctx context.Context, id string) (*entity.EvidenceFile, error)
	Create(ctx context.Context, e *entity.EvidenceFile) error
	Delete(ctx context.Context, id string) error
	DeleteByDraft(ctx context.Context, draftID string) error
	// MoveToCase memindahkan semua bukti draf menjadi milik kasus (saat submit).
	MoveToCase(ctx context.Context, draftID, caseCode string) error
}
