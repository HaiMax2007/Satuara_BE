package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// UserRepository adalah "janji" cara mengakses akun login.
// Implementasinya ada di internal/infra/repository/user_repository.go (GORM).
type UserRepository interface {
	// FindByEmailHMAC mengembalikan errx.ErrUserNotFound bila email belum pernah login.
	FindByEmailHMAC(ctx context.Context, emailHMAC string) (*entity.User, error)
	// FindByCounselorID mengembalikan errx.ErrUserNotFound bila konselor belum pernah login.
	FindByCounselorID(ctx context.Context, counselorID string) (*entity.User, error)
	// Save membuat atau memperbarui akun.
	Save(ctx context.Context, u *entity.User) error
}
