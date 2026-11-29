package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// WitnessService berisi tanda tangan saksi lewat tautan sekali pakai (F9), tanpa login. Halaman saksi
// tidak pernah menerima nama pelapor maupun isi kasus. Implementasinya ada di internal/app/witness/service.go.
type WitnessService interface {
	// CheckLink mengembalikan status tautan: aktif, kedaluwarsa, atau terpakai. Token tidak dikenal → 404.
	CheckLink(ctx context.Context, token string) (*dto.WitnessSignInfo, error)
	// Sign menyimpan nama lengkap & tanda tangan (terenkripsi), lalu menghanguskan token.
	// Tautan yang sudah dipakai/kedaluwarsa → 410 link_inactive.
	Sign(ctx context.Context, token string, p dto.WitnessSignPayload) error
}

// WitnessNotifier mengirim email undangan tanda tangan ke saksi. Dipakai ReportService saat submit.
// Implementasinya ada di internal/app/witness/notifier.go.
type WitnessNotifier interface {
	// SendInvites mengirim undangan di latar belakang (submit tidak menunggu SMTP).
	SendInvites(ctx context.Context, invites []dto.WitnessInvite)
}
