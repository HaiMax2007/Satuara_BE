package counselor

import (
	"context"
	"errors"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
	"satuara_be/helpers/dates"
)

type counselorService struct {
	repo         contracts.CounselorRepository
	scheduleRepo contracts.ScheduleSlotRepository // untuk menghitung slot terpakai hari ini
	now          func() time.Time
}

// NewCounselorService membuat service konselor. Dependency dioper dari server (dependency injection).
// Service ini juga memenuhi contracts.CounselorDirectory yang dipakai fitur lain.
func NewCounselorService(
	repo contracts.CounselorRepository,
	scheduleRepo contracts.ScheduleSlotRepository,
	now func() time.Time,
) contracts.CounselorService {
	return &counselorService{repo: repo, scheduleRepo: scheduleRepo, now: now}
}

// GetCounselor: konselor yang tidak aktif (diundang/nonaktif) dibalas "tidak ditemukan" untuk pelapor.
func (s *counselorService) GetCounselor(ctx context.Context, id string) (*dto.Counselor, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err // errx.ErrCounselorNotFound
	}
	if !c.IsActive() {
		return nil, errx.ErrCounselorNotFound
	}
	list, err := s.Summaries(ctx, []entity.Counselor{*c})
	if err != nil {
		return nil, err
	}
	return &list[0], nil
}

// Summaries menghitung slot terpakai hari ini (WIB) untuk semua konselor dengan satu query.
func (s *counselorService) Summaries(ctx context.Context, list []entity.Counselor) ([]dto.Counselor, error) {
	ids := make([]string, 0, len(list))
	for _, c := range list {
		ids = append(ids, c.ID)
	}
	busy, err := s.scheduleRepo.CountBusy(ctx, ids, dates.TodayYMD(s.now()))
	if err != nil {
		return nil, err
	}
	out := make([]dto.Counselor, 0, len(list))
	for i := range list {
		out = append(out, dto.NewCounselor(&list[i], busy[list[i].ID]))
	}
	return out, nil
}

func (s *counselorService) SummariesByID(ctx context.Context, ids []string) (map[string]dto.Counselor, error) {
	out := make(map[string]dto.Counselor, len(ids))
	seen := make(map[string]bool, len(ids))
	var found []entity.Counselor
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		c, err := s.repo.FindByID(ctx, id)
		if errors.Is(err, errx.ErrNotFound) {
			out[id] = dto.UnknownCounselor(id)
			continue
		}
		if err != nil {
			return nil, err
		}
		found = append(found, *c)
	}
	list, err := s.Summaries(ctx, found)
	if err != nil {
		return nil, err
	}
	for _, c := range list {
		out[c.ID] = c
	}
	return out, nil
}
