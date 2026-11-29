package contracts

import (
	"context"
	"time"

	"satuara_be/domain/entity"
)

// SessionRepository adalah "janji" cara mengakses sesi login (terikat perangkat).
// Implementasinya ada di internal/infra/repository/session_repository.go (GORM).
type SessionRepository interface {
	Create(ctx context.Context, s *entity.Session) error
	// FindValid mengambil sesi yang belum kedaluwarsa beserta pemiliknya.
	// Mengembalikan errx.ErrUnauthorized bila sesi tidak ada/kedaluwarsa.
	FindValid(ctx context.Context, tokenHash string, now time.Time) (*entity.Session, *entity.User, error)
	Delete(ctx context.Context, tokenHash string) error
	// DeleteByDevice menghapus sesi perangkat deviceID (satu perangkat = satu sesi aktif).
	DeleteByDevice(ctx context.Context, deviceID string) error
	// DeleteOthers menghapus sesi user di perangkat selain keepDeviceID.
	DeleteOthers(ctx context.Context, userID, keepDeviceID string) error
	// DeleteByUser menghapus semua sesi user (akun dinonaktifkan).
	DeleteByUser(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context, now time.Time) error
}
