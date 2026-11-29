package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// ScheduleService berisi jadwal sesi konseling konselor (kuota ±5 sesi/hari, PRD bagian D & J).
// Implementasinya ada di internal/app/schedule/service.go.
type ScheduleService interface {
	// GetWeek membentuk jadwal Senin–Jumat (hanya hari di workDays). weekStart kosong = minggu aktif.
	GetWeek(ctx context.Context, a dto.Actor, weekStart string) (*dto.ScheduleWeek, error)
	// UpdateSlot mengubah status slot. "tersedia" menghapus slot; "terisi" wajib tiket milik konselor ini
	// yang belum selesai, lalu pelapor menerima info jadwal di chat tiketnya.
	UpdateSlot(ctx context.Context, a dto.Actor, slotID string, upd dto.SlotUpdate) (*dto.ScheduleSlot, error)
}
