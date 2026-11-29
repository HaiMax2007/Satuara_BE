package contracts

import (
	"context"

	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
)

// CounselorService berisi profil konselor untuk pelapor (F7). Implementasinya ada di
// internal/app/counselor/service.go.
type CounselorService interface {
	// GetCounselor: detail satu konselor aktif (nonaktif/diundang → 404 untuk pelapor).
	GetCounselor(ctx context.Context, id string) (*dto.Counselor, error)

	CounselorDirectory
}

// CounselorDirectory membentuk dto.Counselor (termasuk sisa kuota hari ini) secara konsisten.
// Dipakai banyak fitur (faculty, auth, report, cases, chat), jadi dibuat interface kecil sendiri:
// fitur lain cukup bergantung pada kemampuan ini saja.
type CounselorDirectory interface {
	// Summaries mengubah daftar konselor menjadi dto.Counselor (satu query sisa kuota untuk semua).
	Summaries(ctx context.Context, list []entity.Counselor) ([]dto.Counselor, error)
	// SummariesByID membentuk id → dto.Counselor TANPA cek status (dipakai di kasus/chat lama yang
	// konselornya mungkin sudah dinonaktifkan). Id yang sudah tidak ada diisi dto.UnknownCounselor.
	SummariesByID(ctx context.Context, ids []string) (map[string]dto.Counselor, error)
}
