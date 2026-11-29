package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// EvidenceService membuka file bukti untuk konselor lewat signed URL. Implementasinya ada di
// internal/app/evidence/service.go.
type EvidenceService interface {
	// Download memeriksa tanda tangan (salah/kedaluwarsa → 403), memastikan bukti milik tiket konselor
	// ini (bukan → 404), lalu mendekripsi file. Setiap pembukaan dicatat di log audit.
	Download(ctx context.Context, a dto.Actor, id, exp, sig string) (*dto.EvidenceDownload, error)
}
