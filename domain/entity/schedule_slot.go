package entity

import (
	"fmt"
	"time"
)

// SlotIDLayout adalah format ID slot: YYYY-MM-DDTHH:MM (WIB).
const SlotIDLayout = "2006-01-02T15:04"

// ScheduleSlot adalah cermin tabel schedule_slots: slot jadwal yang statusnya BUKAN "tersedia".
// Slot tersedia tidak disimpan; jadwal mingguan dibentuk dari pengaturan konselor + baris tabel ini.
type ScheduleSlot struct {
	CounselorID string    `gorm:"primaryKey;size:40"`
	SlotID      string    `gorm:"primaryKey;size:16"` // YYYY-MM-DDTHH:MM (WIB)
	Date        string    `gorm:"size:10;not null;index"`
	Time        string    `gorm:"size:5;not null"`
	Status      string    `gorm:"size:16;not null"`
	CaseCode    *string   `gorm:"size:16"`
	Mode        *string   `gorm:"size:16"`
	Note        *string   `gorm:"size:200"`
	UpdatedAt   time.Time `gorm:"not null"`
}

func (ScheduleSlot) TableName() string {
	return "schedule_slots"
}

// NewScheduleSlot membuat slot dari ID "YYYY-MM-DDTHH:MM" (sudah divalidasi).
func NewScheduleSlot(counselorID, slotID, status string, caseCode, mode, note *string, now time.Time) *ScheduleSlot {
	return &ScheduleSlot{
		CounselorID: counselorID,
		SlotID:      slotID,
		Date:        slotID[:10],
		Time:        slotID[11:],
		Status:      status,
		CaseCode:    caseCode,
		Mode:        mode,
		Note:        note,
		UpdatedAt:   now,
	}
}

// SlotTimes: jam slot dari startHour, melewati 12.00 (istirahat), maksimal quota slot, sebelum endHour.
func SlotTimes(startHour, endHour, quota int) []string {
	var out []string
	for h := startHour; h < endHour && len(out) < quota; h++ {
		if h == 12 {
			continue
		}
		out = append(out, fmt.Sprintf("%02d:00", h))
	}
	return out
}
