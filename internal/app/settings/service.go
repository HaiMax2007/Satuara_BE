package settings

import (
	"context"
	"errors"
	"strconv"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type settingsService struct {
	counselorRepo contracts.CounselorRepository
	auditRepo     contracts.AuditLogRepository
	tx            contracts.Transactor
	now           func() time.Time
}

// NewSettingsService membuat service pengaturan konselor. Dependency dioper dari server.
func NewSettingsService(
	counselorRepo contracts.CounselorRepository,
	auditRepo contracts.AuditLogRepository,
	tx contracts.Transactor,
	now func() time.Time,
) contracts.SettingsService {
	return &settingsService{counselorRepo: counselorRepo, auditRepo: auditRepo, tx: tx, now: now}
}

func (s *settingsService) GetSettings(ctx context.Context, a dto.Actor) (*dto.CounselorSettings, error) {
	c, err := s.myCounselor(ctx, a)
	if err != nil {
		return nil, err
	}
	res := dto.NewCounselorSettings(c)
	return &res, nil
}

// UpdateSettings: isian sudah divalidasi handler (dto.CounselorSettings.Validate).
func (s *settingsService) UpdateSettings(ctx context.Context, a dto.Actor, in dto.CounselorSettings) (*dto.CounselorSettings, error) {
	var res dto.CounselorSettings
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		c, err := s.myCounselor(ctx, a)
		if err != nil {
			return err
		}
		now := s.now()
		// Perubahan penting dicatat terpisah supaya mudah dilacak di log akses.
		if c.Accepting != in.Accepting {
			action := "Menjeda penerimaan laporan baru"
			if in.Accepting {
				action = "Membuka penerimaan laporan baru"
			}
			if err := s.auditRepo.Create(ctx, a.NewAuditLog(action, "", now)); err != nil {
				return err
			}
		}
		if c.DailyQuota != in.DailyQuota {
			action := "Mengubah kuota harian menjadi " + strconv.Itoa(in.DailyQuota) + " sesi"
			if err := s.auditRepo.Create(ctx, a.NewAuditLog(action, "", now)); err != nil {
				return err
			}
		}
		in.ApplyTo(c)
		c.UpdatedAt = now
		if err := s.counselorRepo.Update(ctx, c); err != nil {
			return err
		}
		res = dto.NewCounselorSettings(c)
		return s.auditRepo.Create(ctx, a.NewAuditLog("Menyimpan pengaturan", "", now))
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// myCounselor mengambil data konselor milik pengguna login.
func (s *settingsService) myCounselor(ctx context.Context, a dto.Actor) (*entity.Counselor, error) {
	if !a.IsCounselor() {
		return nil, errx.ErrForbidden
	}
	c, err := s.counselorRepo.FindByID(ctx, a.CounselorID)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, errx.ErrForbidden
	}
	return c, err
}
