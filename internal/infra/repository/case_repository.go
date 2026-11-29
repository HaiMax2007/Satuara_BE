package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type caseRepository struct {
	db *gorm.DB
}

// NewCaseRepository membuat repository kasus. Tipe kembaliannya interface contracts.CaseRepository.
func NewCaseRepository(db *gorm.DB) contracts.CaseRepository {
	return &caseRepository{db: db}
}

// NextCode mengambil nomor berikutnya dari sequence Postgres (dibuat di database.Migrate), mis. SAT-0013.
// Sequence aman dipakai beberapa submit bersamaan (tidak ada nomor ganda).
func (r *caseRepository) NextCode(ctx context.Context) (string, error) {
	var n int64
	if err := conn(ctx, r.db).Raw("SELECT nextval('case_code_seq')").Scan(&n).Error; err != nil {
		return "", fmt.Errorf("next case code: %w", err)
	}
	return fmt.Sprintf("SAT-%04d", n), nil
}

func (r *caseRepository) Create(ctx context.Context, c *entity.Case) error {
	return wrap(conn(ctx, r.db).Create(c).Error, "create case")
}

func (r *caseRepository) Update(ctx context.Context, c *entity.Case) error {
	return wrap(conn(ctx, r.db).Save(c).Error, "update case "+c.Code)
}

func (r *caseRepository) FindByCode(ctx context.Context, code string) (*entity.Case, error) {
	return findOne[entity.Case](conn(ctx, r.db).Where("code = ?", code), errx.ErrCaseNotFound, "find case")
}

func (r *caseRepository) FindByOwner(ctx context.Context, userID string) ([]entity.Case, error) {
	var out []entity.Case
	err := conn(ctx, r.db).Where("owner_user_id = ?", userID).Order("created_at DESC").Find(&out).Error
	return out, wrap(err, "list owner cases")
}

func (r *caseRepository) FindByCounselor(ctx context.Context, counselorID string) ([]entity.Case, error) {
	var out []entity.Case
	err := conn(ctx, r.db).Where("counselor_id = ?", counselorID).Order("created_at DESC").Find(&out).Error
	return out, wrap(err, "list counselor cases")
}
