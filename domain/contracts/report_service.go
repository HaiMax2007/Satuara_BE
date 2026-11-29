package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// ReportService berisi aturan draf laporan, unggah bukti, dan pengiriman laporan (F8).
// Implementasinya ada di internal/app/report (service.go, evidence.go, submit.go).
type ReportService interface {
	// GetDraft mengembalikan draf milik pengguna, atau nil bila belum ada.
	GetDraft(ctx context.Context, a dto.Actor) (*dto.ReportDraft, error)
	// SaveDraft memperbarui draf secara parsial (membuatnya bila belum ada).
	SaveDraft(ctx context.Context, a dto.Actor, upd dto.DraftUpdate) (*dto.ReportDraft, error)
	// DiscardDraft menghapus draf beserta file buktinya.
	DiscardDraft(ctx context.Context, a dto.Actor) error

	// UploadEvidence menyimpan bukti (terenkripsi) di slot 1–3; slot yang sudah terisi diganti.
	UploadEvidence(ctx context.Context, a dto.Actor, up dto.EvidenceUpload) (*dto.EvidenceFile, error)
	// DeleteEvidence menghapus bukti milik draf pengguna. Bukti milik orang lain → 404.
	DeleteEvidence(ctx context.Context, a dto.Actor, id string) error

	// Submit mengubah draf menjadi tiket untuk konselor terpilih (tahap "diterima"). Syarat: pernyataan
	// kejujuran, konselor, isian kejadian, TEPAT 3 bukti, TEPAT 3 saksi valid, persetujuan saksi.
	Submit(ctx context.Context, a dto.Actor, req dto.SubmitReportRequest) (*dto.SubmitReportResult, error)
}
