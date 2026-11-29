package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// CaseRepository adalah "janji" cara mengakses kasus (laporan yang sudah dikirim).
// Implementasinya ada di internal/infra/repository/case_repository.go (GORM).
type CaseRepository interface {
	// NextCode mengambil kode kasus berikutnya dari sequence, mis. "SAT-0013".
	NextCode(ctx context.Context) (string, error)
	Create(ctx context.Context, c *entity.Case) error
	Update(ctx context.Context, c *entity.Case) error
	// FindByCode mengembalikan errx.ErrCaseNotFound bila tidak ada.
	FindByCode(ctx context.Context, code string) (*entity.Case, error)
	// FindByOwner mengambil kasus milik pelapor, terbaru dulu.
	FindByOwner(ctx context.Context, userID string) ([]entity.Case, error)
	// FindByCounselor mengambil tiket konselor, terbaru dulu.
	FindByCounselor(ctx context.Context, counselorID string) ([]entity.Case, error)
}
