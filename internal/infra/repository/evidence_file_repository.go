package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type evidenceFileRepository struct {
	db *gorm.DB
}

// NewEvidenceFileRepository membuat repository bukti. Tipe kembaliannya interface
// contracts.EvidenceFileRepository.
func NewEvidenceFileRepository(db *gorm.DB) contracts.EvidenceFileRepository {
	return &evidenceFileRepository{db: db}
}

func (r *evidenceFileRepository) FindByDraft(ctx context.Context, draftID string) ([]entity.EvidenceFile, error) {
	var out []entity.EvidenceFile
	err := conn(ctx, r.db).Where("draft_id = ?", draftID).Order("slot ASC").Find(&out).Error
	return out, wrap(err, "list draft evidence")
}

func (r *evidenceFileRepository) FindByCase(ctx context.Context, caseCode string) ([]entity.EvidenceFile, error) {
	var out []entity.EvidenceFile
	err := conn(ctx, r.db).Where("case_code = ?", caseCode).Order("slot ASC").Find(&out).Error
	return out, wrap(err, "list case evidence")
}

func (r *evidenceFileRepository) FindByID(ctx context.Context, id string) (*entity.EvidenceFile, error) {
	return findOne[entity.EvidenceFile](conn(ctx, r.db).Where("id = ?", id), errx.ErrEvidenceNotFound, "find evidence")
}

func (r *evidenceFileRepository) Create(ctx context.Context, e *entity.EvidenceFile) error {
	return wrap(conn(ctx, r.db).Create(e).Error, "create evidence")
}

func (r *evidenceFileRepository) Delete(ctx context.Context, id string) error {
	return wrap(conn(ctx, r.db).Where("id = ?", id).Delete(&entity.EvidenceFile{}).Error, "delete evidence")
}

func (r *evidenceFileRepository) DeleteByDraft(ctx context.Context, draftID string) error {
	return wrap(conn(ctx, r.db).Where("draft_id = ?", draftID).Delete(&entity.EvidenceFile{}).Error, "delete draft evidence")
}

func (r *evidenceFileRepository) MoveToCase(ctx context.Context, draftID, caseCode string) error {
	err := conn(ctx, r.db).Model(&entity.EvidenceFile{}).Where("draft_id = ?", draftID).
		Updates(map[string]any{"draft_id": nil, "case_code": caseCode}).Error
	return wrap(err, "move evidence to case")
}
