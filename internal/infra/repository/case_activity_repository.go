package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
)

type caseActivityRepository struct {
	db *gorm.DB
}

// NewCaseActivityRepository membuat repository aktivitas tiket. Tipe kembaliannya interface
// contracts.CaseActivityRepository.
func NewCaseActivityRepository(db *gorm.DB) contracts.CaseActivityRepository {
	return &caseActivityRepository{db: db}
}

func (r *caseActivityRepository) Create(ctx context.Context, a *entity.CaseActivity) error {
	return wrap(conn(ctx, r.db).Create(a).Error, "create activity")
}

func (r *caseActivityRepository) FindByCase(ctx context.Context, caseCode string) ([]entity.CaseActivity, error) {
	var out []entity.CaseActivity
	err := conn(ctx, r.db).Where("case_code = ?", caseCode).Order("at DESC, id DESC").Find(&out).Error
	return out, wrap(err, "list activities")
}
