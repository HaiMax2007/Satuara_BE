package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
)

type scheduleSlotRepository struct {
	db *gorm.DB
}

// NewScheduleSlotRepository membuat repository slot jadwal. Tipe kembaliannya interface
// contracts.ScheduleSlotRepository.
func NewScheduleSlotRepository(db *gorm.DB) contracts.ScheduleSlotRepository {
	return &scheduleSlotRepository{db: db}
}

func (r *scheduleSlotRepository) CountBusy(ctx context.Context, counselorIDs []string, date string) (map[string]int, error) {
	if len(counselorIDs) == 0 {
		return map[string]int{}, nil
	}
	q := conn(ctx, r.db).Model(&entity.ScheduleSlot{}).
		Where("counselor_id IN ? AND date = ? AND status <> ?", counselorIDs, date, enums.SlotTersedia)
	return countBy(q, "counselor_id", "count busy slots")
}

func (r *scheduleSlotRepository) FindRange(ctx context.Context, counselorID, fromDate, toDate string) ([]entity.ScheduleSlot, error) {
	var out []entity.ScheduleSlot
	err := conn(ctx, r.db).
		Where("counselor_id = ? AND date >= ? AND date <= ?", counselorID, fromDate, toDate).
		Order("slot_id ASC").Find(&out).Error
	return out, wrap(err, "list slots")
}

// Upsert: primary key (counselor_id, slot_id), jadi Save menimpa slot yang sama.
func (r *scheduleSlotRepository) Upsert(ctx context.Context, s *entity.ScheduleSlot) error {
	return wrap(conn(ctx, r.db).Save(s).Error, "save slot")
}

func (r *scheduleSlotRepository) Delete(ctx context.Context, counselorID, slotID string) error {
	err := conn(ctx, r.db).Where("counselor_id = ? AND slot_id = ?", counselorID, slotID).
		Delete(&entity.ScheduleSlot{}).Error
	return wrap(err, "delete slot")
}
