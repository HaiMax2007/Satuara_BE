package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// AdminService berisi kelola akun konselor oleh admin unit. Admin hanya melihat data operasional,
// tidak pernah isi kasus. Implementasinya ada di internal/app/admin/service.go.
type AdminService interface {
	// GetCounselorAccounts: semua akun konselor, terbaru dulu.
	GetCounselorAccounts(ctx context.Context) ([]dto.CounselorAccount, error)
	// CreateCounselor membuat akun berstatus "diundang" lalu mengirim email undangan.
	CreateCounselor(ctx context.Context, a dto.Actor, in dto.NewCounselorInput) (*dto.CounselorAccount, error)
	// SetCounselorStatus mengaktifkan/menonaktifkan akun. Akun "diundang" yang diaktifkan tetap
	// "diundang" sampai login pertama. Menonaktifkan akun langsung mencabut semua sesinya.
	SetCounselorStatus(ctx context.Context, a dto.Actor, id, status string) (*dto.CounselorAccount, error)
}
