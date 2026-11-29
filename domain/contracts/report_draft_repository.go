package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// ReportDraftRepository adalah "janji" cara mengakses draf laporan (satu per mahasiswa).
// Implementasinya ada di internal/infra/repository/report_draft_repository.go (GORM).
type ReportDraftRepository interface {
	// FindByUser mengembalikan errx.ErrDraftNotFound bila user belum punya draf.
	FindByUser(ctx context.Context, userID string) (*entity.ReportDraft, error)
	// FindByUserForUpdate mengambil & mengunci draf sampai transaksi selesai (unggah bukti & submit
	// bersamaan). Mengembalikan errx.ErrDraftNotFound bila tidak ada.
	FindByUserForUpdate(ctx context.Context, userID string) (*entity.ReportDraft, error)
	// CreateIfAbsent membuat draf bila user belum punya (aman bila dua request membuatnya bersamaan).
	CreateIfAbsent(ctx context.Context, d *entity.ReportDraft) error
	Update(ctx context.Context, d *entity.ReportDraft) error
	Delete(ctx context.Context, id string) error
}
