package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// WitnessRepository adalah "janji" cara mengakses saksi & tautan tanda tangannya.
// Implementasinya ada di internal/infra/repository/witness_repository.go (GORM).
type WitnessRepository interface {
	CreateMany(ctx context.Context, ws []entity.Witness) error
	// FindByCases mengambil saksi beberapa kasus sekaligus: kode kasus → saksi (urut slot).
	FindByCases(ctx context.Context, caseCodes []string) (map[string][]entity.Witness, error)
	// FindByTokenHash mengembalikan errx.ErrWitnessLinkNotFound bila token tidak dikenal.
	FindByTokenHash(ctx context.Context, tokenHash string) (*entity.Witness, error)
	// FindByTokenHashForUpdate sama dengan FindByTokenHash, tapi baris dikunci (tanda tangan bersamaan).
	FindByTokenHashForUpdate(ctx context.Context, tokenHash string) (*entity.Witness, error)
	Update(ctx context.Context, w *entity.Witness) error
}
