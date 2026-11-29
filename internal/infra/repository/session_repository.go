package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type sessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository membuat repository sesi. Tipe kembaliannya interface contracts.SessionRepository.
func NewSessionRepository(db *gorm.DB) contracts.SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(ctx context.Context, s *entity.Session) error {
	return wrap(conn(ctx, r.db).Create(s).Error, "create session")
}

// FindValid: sesi yang belum kedaluwarsa + pemiliknya. Sesi tidak ada / pemilik hilang → ErrUnauthorized.
func (r *sessionRepository) FindValid(ctx context.Context, tokenHash string, now time.Time) (*entity.Session, *entity.User, error) {
	db := conn(ctx, r.db)
	s, err := findOne[entity.Session](db.Where("token_hash = ? AND expires_at > ?", tokenHash, now),
		errx.ErrUnauthorized, "find session")
	if err != nil {
		return nil, nil, err
	}
	u, err := findOne[entity.User](db.Where("id = ?", s.UserID), errx.ErrUnauthorized, "find session user")
	if err != nil {
		return nil, nil, err
	}
	return s, u, nil
}

func (r *sessionRepository) Delete(ctx context.Context, tokenHash string) error {
	return wrap(conn(ctx, r.db).Where("token_hash = ?", tokenHash).Delete(&entity.Session{}).Error, "delete session")
}

func (r *sessionRepository) DeleteByDevice(ctx context.Context, deviceID string) error {
	return wrap(conn(ctx, r.db).Where("device_id = ?", deviceID).Delete(&entity.Session{}).Error, "delete device sessions")
}

func (r *sessionRepository) DeleteOthers(ctx context.Context, userID, keepDeviceID string) error {
	err := conn(ctx, r.db).Where("user_id = ? AND device_id <> ?", userID, keepDeviceID).Delete(&entity.Session{}).Error
	return wrap(err, "revoke other sessions")
}

func (r *sessionRepository) DeleteByUser(ctx context.Context, userID string) error {
	return wrap(conn(ctx, r.db).Where("user_id = ?", userID).Delete(&entity.Session{}).Error, "delete user sessions")
}

func (r *sessionRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	return wrap(conn(ctx, r.db).Where("expires_at <= ?", now).Delete(&entity.Session{}).Error, "delete expired sessions")
}
