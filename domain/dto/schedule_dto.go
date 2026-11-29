package dto

import (
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/pkg/validator"
)

// ScheduleSlot adalah satu slot jadwal.
type ScheduleSlot struct {
	ID       string  `json:"id"`
	Date     string  `json:"date"`
	Time     string  `json:"time"`
	Status   string  `json:"status"`
	CaseCode *string `json:"caseCode"`
	Mode     *string `json:"mode"`
	Note     *string `json:"note"`
}

// NewScheduleSlot mengubah slot tersimpan menjadi ScheduleSlot.
func NewScheduleSlot(s *entity.ScheduleSlot) ScheduleSlot {
	return ScheduleSlot{ID: s.SlotID, Date: s.Date, Time: s.Time, Status: s.Status, CaseCode: s.CaseCode, Mode: s.Mode, Note: s.Note}
}

// AvailableSlot adalah slot yang tidak tersimpan (status "tersedia").
func AvailableSlot(date, clock string) ScheduleSlot {
	return ScheduleSlot{ID: date + "T" + clock, Date: date, Time: clock, Status: enums.SlotTersedia}
}

// ScheduleDay adalah satu hari layanan.
type ScheduleDay struct {
	Date  string         `json:"date"`
	Quota int            `json:"quota"`
	Slots []ScheduleSlot `json:"slots"`
}

// ScheduleWeek adalah jadwal satu minggu (Senin–Jumat sesuai workDays).
type ScheduleWeek struct {
	WeekStart string        `json:"weekStart"`
	Days      []ScheduleDay `json:"days"`
}

// SlotUpdate adalah body PUT /counselor/schedule/slots/{id}.
type SlotUpdate struct {
	Status   string  `json:"status"`
	CaseCode *string `json:"caseCode"`
	Mode     *string `json:"mode"`
	Note     *string `json:"note"`
}

// Validate merapikan isian (teks kosong → null), lalu memeriksa status, mode, catatan ≤ 200, dan
// kelengkapan slot "terisi" (wajib tiket + mode). Slot ditutup/tersedia tidak menyimpan tiket & mode.
func (u *SlotUpdate) Validate() error {
	u.CaseCode, u.Mode, u.Note = trimPtr(u.CaseCode), trimPtr(u.Mode), trimPtr(u.Note)
	v := validator.New()
	v.Check(enums.IsSlotStatus(u.Status), "status", "Status slot tidak dikenal.")
	if u.Note != nil {
		v.Check(validator.Len(*u.Note) <= 200, "note", "Catatan maksimal 200 karakter.")
	}
	if u.Mode != nil {
		v.Check(enums.IsMode(*u.Mode), "mode", "Mode sesi harus daring atau luring.")
	}
	if u.Status == enums.SlotTerisi {
		v.Check(u.CaseCode != nil, "caseCode", "Pilih tiket untuk sesi ini.")
		v.Check(u.Mode != nil, "mode", "Pilih mode sesi (daring atau luring).")
	}
	if err := v.Err(); err != nil {
		return err
	}
	if u.Status == enums.SlotDitutup || u.Status == enums.SlotTersedia {
		u.CaseCode, u.Mode = nil, nil
	}
	return nil
}

func trimPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := validator.CollapseSpaces(*p)
	if v == "" {
		return nil
	}
	return &v
}
