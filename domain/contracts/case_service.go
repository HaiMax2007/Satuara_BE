package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// CaseService berisi tracker kasus untuk pelapor (F11): hanya kasus miliknya sendiri.
// Implementasinya ada di internal/app/cases/service.go.
type CaseService interface {
	// GetMyCases: kasus milik pengguna, terbaru dulu.
	GetMyCases(ctx context.Context, a dto.Actor) ([]dto.CaseSummary, error)
	// GetMyCase: satu kasus. Kasus milik orang lain dijawab 404 (keberadaannya tidak dibocorkan).
	GetMyCase(ctx context.Context, a dto.Actor, code string) (*dto.CaseSummary, error)
}
