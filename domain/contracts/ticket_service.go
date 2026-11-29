package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// TicketService berisi dasbor konselor: ringkasan, daftar tiket, detail tiket (tanpa identitas
// pelapor), dan perubahan tahap. Konselor hanya melihat tiket yang dipilihkan pelapor kepadanya.
// Implementasinya ada di internal/app/ticket/service.go.
type TicketService interface {
	// GetSummary: urgent (mendesak & belum selesai), awaitingValidation (tahap divalidasi), nearDeadline.
	GetSummary(ctx context.Context, a dto.Actor) (*dto.TicketSummary, error)
	// GetTickets: tiket konselor (opsional difilter tahap), mendesak dulu lalu batas waktu terdekat.
	GetTickets(ctx context.Context, a dto.Actor, stage string) ([]dto.TicketRow, error)
	// GetTicket: tiket lengkap. Bukti berupa signed URL /api/<version>/files/evidence/... (5 menit).
	// Setiap pembukaan dicatat di log audit.
	GetTicket(ctx context.Context, a dto.Actor, code, version string) (*dto.TicketDetail, error)
	// UpdateStage mengubah tahap tiket. Tahap yang sama → tidak ada perubahan.
	UpdateStage(ctx context.Context, a dto.Actor, code, stage, version string) (*dto.TicketDetail, error)
}
