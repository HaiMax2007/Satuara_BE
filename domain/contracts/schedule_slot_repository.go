package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// ScheduleSlotRepository adalah "janji" cara mengakses slot jadwal yang statusnya BUKAN "tersedia".
// Implementasinya ada di internal/infra/repository/schedule_slot_repository.go (GORM).
type ScheduleSlotRepository interface {
	// CountBusy menghitung slot bukan "tersedia" per konselor pada tanggal date (YYYY-MM-DD).
	CountBusy(ctx context.Context, counselorIDs []string, date string) (map[string]int, error)
	// FindRange mengambil slot konselor dari tanggal fromDate sampai toDate (inklusif).
	FindRange(ctx context.Context, counselorID, fromDate, toDate string) ([]entity.ScheduleSlot, error)
	// Upsert menyimpan slot (membuat atau menimpa).
	Upsert(ctx context.Context, s *entity.ScheduleSlot) error
	// Delete menghapus slot (kembali "tersedia").
	Delete(ctx context.Context, counselorID, slotID string) error
}
