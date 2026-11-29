package witness

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
)

type witnessService struct {
	repo         contracts.WitnessRepository
	activityRepo contracts.CaseActivityRepository // "Saksi N menandatangani" tampil di tiket konselor
	tx           contracts.Transactor
	cipher       *crypto.Cipher // nama & tanda tangan disimpan terenkripsi
	now          func() time.Time
}

// NewWitnessService membuat service saksi. Dependency dioper dari server (dependency injection).
func NewWitnessService(
	repo contracts.WitnessRepository,
	activityRepo contracts.CaseActivityRepository,
	tx contracts.Transactor,
	cipher *crypto.Cipher,
	now func() time.Time,
) contracts.WitnessService {
	return &witnessService{repo: repo, activityRepo: activityRepo, tx: tx, cipher: cipher, now: now}
}

// CheckLink: token dicari lewat SHA-256-nya (database tidak menyimpan token asli).
func (s *witnessService) CheckLink(ctx context.Context, token string) (*dto.WitnessSignInfo, error) {
	w, err := s.repo.FindByTokenHash(ctx, crypto.SHA256Hex(token))
	if err != nil {
		return nil, err // errx.ErrWitnessLinkNotFound
	}
	expires := w.ExpiresAt
	return &dto.WitnessSignInfo{Status: w.LinkStatus(s.now()), ExpiresAt: &expires}, nil
}

// Sign: isian sudah divalidasi handler (dto.WitnessSignPayload.Validate). Baris saksi dikunci supaya
// dua kiriman bersamaan tidak sama-sama lolos.
func (s *witnessService) Sign(ctx context.Context, token string, p dto.WitnessSignPayload) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		w, err := s.repo.FindByTokenHashForUpdate(ctx, crypto.SHA256Hex(token))
		if err != nil {
			return err // errx.ErrWitnessLinkNotFound
		}
		now := s.now()
		if w.LinkStatus(now) != enums.WitnessLinkAktif {
			return errx.ErrWitnessLinkInactive
		}
		nameEnc, err := s.cipher.EncryptString(p.FullName)
		if err != nil {
			return fmt.Errorf("encrypt witness name: %w", err)
		}
		signatureEnc, err := s.cipher.EncryptString(p.Signature)
		if err != nil {
			return fmt.Errorf("encrypt signature: %w", err)
		}
		w.Sign(nameEnc, signatureEnc, *p.ConsentToContact, now)
		if err := s.repo.Update(ctx, w); err != nil {
			return err
		}
		label := "Saksi " + strconv.Itoa(w.Slot) + " menandatangani"
		return s.activityRepo.Create(ctx, entity.NewCaseActivity(w.CaseCode, label, now))
	})
}
