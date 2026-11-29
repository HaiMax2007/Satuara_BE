package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
)

type caseStageEventRepository struct {
	db *gorm.DB
}

// NewCaseStageEventRepository membuat repository riwayat tahap. Tipe kembaliannya interface
// contracts.CaseStageEventRepository.
func NewCaseStageEventRepository(db *gorm.DB) contracts.CaseStageEventRepository {
	return &caseStageEventRepository{db: db}
}

func (r *caseStageEventRepository) Create(ctx context.Context, e *entity.CaseStageEvent) error {
	return wrap(conn(ctx, r.db).Create(e).Error, "create stage event")
}

func (r *caseStageEventRepository) DeleteByStage(ctx context.Context, caseCode, stage string) error {
	err := conn(ctx, r.db).Where("case_code = ? AND stage = ?", caseCode, stage).Delete(&entity.CaseStageEvent{}).Error
	return wrap(err, "delete stage events")
}

func (r *caseStageEventRepository) FindByCases(ctx context.Context, caseCodes []string) (map[string][]entity.CaseStageEvent, error) {
	out := map[string][]entity.CaseStageEvent{}
	if len(caseCodes) == 0 {
		return out, nil
	}
	var rows []entity.CaseStageEvent
	if err := conn(ctx, r.db).Where("case_code IN ?", caseCodes).Order("at ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, wrap(err, "list stage events")
	}
	for _, e := range rows {
		out[e.CaseCode] = append(out[e.CaseCode], e)
	}
	return out, nil
}
