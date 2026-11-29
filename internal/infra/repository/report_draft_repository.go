package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type reportDraftRepository struct {
	db *gorm.DB
}

// NewReportDraftRepository membuat repository draf laporan. Tipe kembaliannya interface
// contracts.ReportDraftRepository.
func NewReportDraftRepository(db *gorm.DB) contracts.ReportDraftRepository {
	return &reportDraftRepository{db: db}
}

func (r *reportDraftRepository) FindByUser(ctx context.Context, userID string) (*entity.ReportDraft, error) {
	return findOne[entity.ReportDraft](conn(ctx, r.db).Where("user_id = ?", userID), errx.ErrDraftNotFound, "find draft")
}

// FindByUserForUpdate: SELECT * FROM report_drafts WHERE user_id = ? FOR UPDATE.
func (r *reportDraftRepository) FindByUserForUpdate(ctx context.Context, userID string) (*entity.ReportDraft, error) {
	return findOne[entity.ReportDraft](conn(ctx, r.db).Clauses(forUpdate).Where("user_id = ?", userID),
		errx.ErrDraftNotFound, "lock draft")
}

// CreateIfAbsent: INSERT ... ON CONFLICT (user_id) DO NOTHING.
func (r *reportDraftRepository) CreateIfAbsent(ctx context.Context, d *entity.ReportDraft) error {
	err := conn(ctx, r.db).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, DoNothing: true}).
		Create(d).Error
	return wrap(err, "create draft")
}

func (r *reportDraftRepository) Update(ctx context.Context, d *entity.ReportDraft) error {
	return wrap(conn(ctx, r.db).Save(d).Error, "update draft")
}

func (r *reportDraftRepository) Delete(ctx context.Context, id string) error {
	return wrap(conn(ctx, r.db).Where("id = ?", id).Delete(&entity.ReportDraft{}).Error, "delete draft")
}
