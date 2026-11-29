package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// CounselorRepository adalah "janji" cara mengakses data konselor.
// Implementasinya ada di internal/infra/repository/counselor_repository.go (GORM).
type CounselorRepository interface {
	// FindActive mengambil konselor berstatus aktif. facultyID kosong = semua; untuk facultyID tertentu,
	// konselor ULTKSP ("*") ikut disertakan. Urut: konselor fakultas dulu, ULTKSP di akhir.
	FindActive(ctx context.Context, facultyID string) ([]entity.Counselor, error)
	// FindAll mengambil semua konselor (semua status), terbaru dulu.
	FindAll(ctx context.Context) ([]entity.Counselor, error)
	// FindByID mengembalikan errx.ErrCounselorNotFound bila tidak ada.
	FindByID(ctx context.Context, id string) (*entity.Counselor, error)
	// FindByIDForUpdate mengambil & mengunci baris konselor sampai transaksi selesai (cek kuota saat
	// submit, ubah status oleh admin).
	FindByIDForUpdate(ctx context.Context, id string) (*entity.Counselor, error)
	// FindByEmailHMAC mengembalikan errx.ErrCounselorNotFound bila email bukan milik konselor.
	FindByEmailHMAC(ctx context.Context, emailHMAC string) (*entity.Counselor, error)
	// Create mengembalikan errx.ErrEmailTaken bila email sudah dipakai konselor lain.
	Create(ctx context.Context, c *entity.Counselor) error
	Update(ctx context.Context, c *entity.Counselor) error
}
