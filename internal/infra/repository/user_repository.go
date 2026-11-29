package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository membuat repository akun. Tipe kembaliannya interface contracts.UserRepository.
func NewUserRepository(db *gorm.DB) contracts.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByEmailHMAC(ctx context.Context, emailHMAC string) (*entity.User, error) {
	return findOne[entity.User](conn(ctx, r.db).Where("email_hmac = ?", emailHMAC), errx.ErrUserNotFound, "find user by email")
}

func (r *userRepository) FindByCounselorID(ctx context.Context, counselorID string) (*entity.User, error) {
	return findOne[entity.User](conn(ctx, r.db).Where("counselor_id = ?", counselorID), errx.ErrUserNotFound, "find user by counselor")
}

func (r *userRepository) Save(ctx context.Context, u *entity.User) error {
	return wrap(conn(ctx, r.db).Save(u).Error, "save user")
}
