package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// CaseStageEventRepository adalah "janji" cara mengakses riwayat tahap kasus.
// Implementasinya ada di internal/infra/repository/case_stage_event_repository.go (GORM).
type CaseStageEventRepository interface {
	Create(ctx context.Context, e *entity.CaseStageEvent) error
	// DeleteByStage menghapus riwayat tahap stage (diganti dengan waktu terbaru saat tahap diulang).
	DeleteByStage(ctx context.Context, caseCode, stage string) error
	// FindByCases mengambil riwayat beberapa kasus sekaligus: kode kasus → riwayat (urut waktu naik).
	FindByCases(ctx context.Context, caseCodes []string) (map[string][]entity.CaseStageEvent, error)
}
