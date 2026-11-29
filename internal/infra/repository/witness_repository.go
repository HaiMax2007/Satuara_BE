package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type witnessRepository struct {
	db *gorm.DB
}

// NewWitnessRepository membuat repository saksi. Tipe kembaliannya interface contracts.WitnessRepository.
func NewWitnessRepository(db *gorm.DB) contracts.WitnessRepository {
	return &witnessRepository{db: db}
}

func (r *witnessRepository) CreateMany(ctx context.Context, ws []entity.Witness) error {
	if len(ws) == 0 {
		return nil
	}
	return wrap(conn(ctx, r.db).Create(&ws).Error, "create witnesses")
}

func (r *witnessRepository) FindByCases(ctx context.Context, caseCodes []string) (map[string][]entity.Witness, error) {
	out := map[string][]entity.Witness{}
	if len(caseCodes) == 0 {
		return out, nil
	}
	var rows []entity.Witness
	if err := conn(ctx, r.db).Where("case_code IN ?", caseCodes).Order("slot ASC").Find(&rows).Error; err != nil {
		return nil, wrap(err, "list witnesses")
	}
	for _, w := range rows {
		out[w.CaseCode] = append(out[w.CaseCode], w)
	}
	return out, nil
}

func (r *witnessRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*entity.Witness, error) {
	return findOne[entity.Witness](conn(ctx, r.db).Where("token_hash = ?", tokenHash),
		errx.ErrWitnessLinkNotFound, "find witness")
}

func (r *witnessRepository) FindByTokenHashForUpdate(ctx context.Context, tokenHash string) (*entity.Witness, error) {
	return findOne[entity.Witness](conn(ctx, r.db).Clauses(forUpdate).Where("token_hash = ?", tokenHash),
		errx.ErrWitnessLinkNotFound, "lock witness")
}

func (r *witnessRepository) Update(ctx context.Context, w *entity.Witness) error {
	return wrap(conn(ctx, r.db).Save(w).Error, "update witness")
}
