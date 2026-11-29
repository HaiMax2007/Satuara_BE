package schedule

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/helpers/dates"
	"satuara_be/pkg/crypto"
)

// Deps mengumpulkan dependency service jadwal.
type Deps struct {
	CounselorRepo contracts.CounselorRepository
	ScheduleRepo  contracts.ScheduleSlotRepository
	CaseRepo      contracts.CaseRepository
	MessageRepo   contracts.MessageRepository // info jadwal dikirim ke chat tiket pelapor
	AuditRepo     contracts.AuditLogRepository
	Tx            contracts.Transactor
	Cipher        *crypto.Cipher
	Now           func() time.Time
}

type scheduleService struct {
	Deps
}

// NewScheduleService membuat service jadwal. Dependency dioper dari server (dependency injection).
func NewScheduleService(deps Deps) contracts.ScheduleService {
	return &scheduleService{Deps: deps}
}

// GetWeek: jam slot dari pengaturan konselor; slot yang tersimpan tetap tampil walau jam layanan sudah
// diubah.
func (s *scheduleService) GetWeek(ctx context.Context, a dto.Actor, weekStart string) (*dto.ScheduleWeek, error) {
	if weekStart == "" {
		weekStart = activeWeekStart(s.Now())
	}
	start, err := dates.ParseYMD(weekStart)
	if err != nil || start.Weekday() != time.Monday {
		return nil, errx.ErrInvalidWeekStart
	}
	c, err := s.myCounselor(ctx, a)
	if err != nil {
		return nil, err
	}
	friday := start.AddDate(0, 0, 4).Format(dates.YMDLayout)
	stored, err := s.ScheduleRepo.FindRange(ctx, c.ID, weekStart, friday)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*entity.ScheduleSlot, len(stored))
	for i := range stored {
		byID[stored[i].SlotID] = &stored[i]
	}

	base := c.SlotTimes()
	days := []dto.ScheduleDay{}
	for i := range 5 { // Senin–Jumat
		day := start.AddDate(0, 0, i)
		if !slices.Contains(c.WorkDays, dates.ISOWeekday(day)) {
			continue
		}
		date := day.Format(dates.YMDLayout)
		times := slices.Clone(base)
		for _, st := range stored {
			if st.Date == date && st.Status != enums.SlotTersedia && !slices.Contains(times, st.Time) {
				times = append(times, st.Time)
			}
		}
		slices.Sort(times)
		slots := make([]dto.ScheduleSlot, 0, len(times))
		for _, t := range times {
			if st, ok := byID[date+"T"+t]; ok {
				slots = append(slots, dto.NewScheduleSlot(st))
			} else {
				slots = append(slots, dto.AvailableSlot(date, t))
			}
		}
		days = append(days, dto.ScheduleDay{Date: date, Quota: c.DailyQuota, Slots: slots})
	}
	return &dto.ScheduleWeek{WeekStart: weekStart, Days: days}, nil
}

// UpdateSlot: isian sudah divalidasi handler (dto.SlotUpdate.Validate).
func (s *scheduleService) UpdateSlot(ctx context.Context, a dto.Actor, slotID string, upd dto.SlotUpdate) (*dto.ScheduleSlot, error) {
	when, err := time.ParseInLocation(entity.SlotIDLayout, slotID, dates.WIB)
	if err != nil || when.Format(entity.SlotIDLayout) != slotID {
		return nil, errx.ErrInvalidSlotID
	}
	slot := entity.NewScheduleSlot("", slotID, upd.Status, upd.CaseCode, upd.Mode, upd.Note, s.Now())
	slotLabel := dates.LabelHariPanjang(slot.Date) + " pukul " + dates.JamLabel(slot.Time)

	err = s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		c, err := s.myCounselor(ctx, a)
		if err != nil {
			return err
		}
		slot.CounselorID = c.ID

		ticket, err := s.ticketForSlot(ctx, c.ID, upd)
		if err != nil {
			return err
		}

		if upd.Status == enums.SlotTersedia {
			err = s.ScheduleRepo.Delete(ctx, c.ID, slotID)
		} else {
			err = s.ScheduleRepo.Upsert(ctx, slot)
		}
		if err != nil {
			return err
		}

		target := ""
		if upd.CaseCode != nil {
			target = *upd.CaseCode
		}
		if err := s.AuditRepo.Create(ctx, a.NewAuditLog(auditAction[upd.Status]+slotLabel, target, s.Now())); err != nil {
			return err
		}

		// Sesi dijadwalkan: pelapor menerima info jadwal di chat tiketnya (atas nama konselor).
		if upd.Status == enums.SlotTerisi && ticket != nil {
			msg := "Sesi konseling dijadwalkan: " + slotLabel + " (" + *upd.Mode + "). Kabari aku kalau waktunya perlu diubah ya."
			enc, err := s.Cipher.EncryptString(msg)
			if err != nil {
				return fmt.Errorf("encrypt schedule message: %w", err)
			}
			return s.MessageRepo.Create(ctx, entity.NewMessage(ticket.ConversationID, enums.SenderKonselor, enc, s.Now()))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	res := dto.NewScheduleSlot(slot)
	return &res, nil
}

// auditAction adalah awalan catatan audit per status slot baru.
var auditAction = map[string]string{
	enums.SlotTerisi:   "Menjadwalkan sesi ",
	enums.SlotDitutup:  "Menutup slot ",
	enums.SlotSelesai:  "Menandai sesi selesai ",
	enums.SlotTersedia: "Membuka slot ",
}

// ticketForSlot memastikan tiket yang dipilih milik konselor ini (dan belum selesai bila slot "terisi").
// Tanpa caseCode → nil.
func (s *scheduleService) ticketForSlot(ctx context.Context, counselorID string, upd dto.SlotUpdate) (*entity.Case, error) {
	if upd.CaseCode == nil {
		return nil, nil
	}
	ticket, err := s.CaseRepo.FindByCode(ctx, *upd.CaseCode)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, errx.ErrSlotCaseNotFound
	}
	if err != nil {
		return nil, err
	}
	if !ticket.IsHandledBy(counselorID) {
		return nil, errx.ErrSlotCaseNotFound
	}
	if upd.Status == enums.SlotTerisi && ticket.IsDone() {
		return nil, errx.ErrSlotCaseFinished
	}
	return ticket, nil
}

// myCounselor mengambil data konselor milik pengguna login.
func (s *scheduleService) myCounselor(ctx context.Context, a dto.Actor) (*entity.Counselor, error) {
	if !a.IsCounselor() {
		return nil, errx.ErrForbidden
	}
	c, err := s.CounselorRepo.FindByID(ctx, a.CounselorID)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, errx.ErrForbidden
	}
	return c, err
}

// activeWeekStart: Senin minggu ini, atau minggu depan bila akhir pekan (sama dengan FE).
func activeWeekStart(now time.Time) string {
	t := now.In(dates.WIB)
	wd := dates.ISOWeekday(t)
	monday := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, dates.WIB).AddDate(0, 0, -(wd - 1))
	if wd >= 6 {
		monday = monday.AddDate(0, 0, 7)
	}
	return monday.Format(dates.YMDLayout)
}
