package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// SettingsService berisi pengaturan konselor. Implementasinya ada di internal/app/settings/service.go.
type SettingsService interface {
	GetSettings(ctx context.Context, a dto.Actor) (*dto.CounselorSettings, error)
	// UpdateSettings menyimpan pengaturan lengkap (sudah divalidasi handler). Jeda/buka penerimaan dan
	// perubahan kuota dicatat di log audit.
	UpdateSettings(ctx context.Context, a dto.Actor, in dto.CounselorSettings) (*dto.CounselorSettings, error)
}
