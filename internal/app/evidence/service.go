package evidence

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
	"satuara_be/pkg/signedurl"
)

type evidenceService struct {
	repo      contracts.EvidenceFileRepository
	caseRepo  contracts.CaseRepository // memastikan bukti milik tiket konselor ini
	auditRepo contracts.AuditLogRepository
	storage   contracts.FileStorage
	cipher    *crypto.Cipher
	signer    *signedurl.Signer
	now       func() time.Time
}

// NewEvidenceService membuat service unduh bukti. Dependency dioper dari server (dependency injection).
func NewEvidenceService(
	repo contracts.EvidenceFileRepository,
	caseRepo contracts.CaseRepository,
	auditRepo contracts.AuditLogRepository,
	storage contracts.FileStorage,
	cipher *crypto.Cipher,
	signer *signedurl.Signer,
	now func() time.Time,
) contracts.EvidenceService {
	return &evidenceService{repo: repo, caseRepo: caseRepo, auditRepo: auditRepo, storage: storage,
		cipher: cipher, signer: signer, now: now}
}

// Download: bukti yang tidak ada, masih milik draf, tanpa file, atau bukan tiket konselor ini dibalas
// "tidak ditemukan" (keberadaannya tidak dibocorkan).
func (s *evidenceService) Download(ctx context.Context, a dto.Actor, id, exp, sig string) (*dto.EvidenceDownload, error) {
	if !s.signer.Verify(dto.EvidenceLinkScope, id, exp, sig) {
		return nil, errx.ErrFileLinkExpired
	}
	ev, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err // errx.ErrEvidenceNotFound
	}
	if ev.CaseCode == nil || !ev.HasFile() {
		return nil, errx.ErrEvidenceNotFound
	}
	c, err := s.caseRepo.FindByCode(ctx, *ev.CaseCode)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, errx.ErrEvidenceNotFound
	}
	if err != nil {
		return nil, err
	}
	if !c.IsHandledBy(a.CounselorID) {
		return nil, errx.ErrEvidenceNotFound
	}

	enc, err := s.storage.Open(ctx, ev.StorageKey, ev.StorageURL)
	if err != nil {
		return nil, fmt.Errorf("open evidence: %w", err)
	}
	data, err := s.cipher.Decrypt(enc)
	if err != nil {
		return nil, fmt.Errorf("decrypt evidence: %w", err)
	}
	name, err := s.cipher.DecryptString(ev.FileNameEnc)
	if err != nil {
		return nil, fmt.Errorf("decrypt file name: %w", err)
	}
	action := "Membuka bukti slot " + strconv.Itoa(ev.Slot)
	if err := s.auditRepo.Create(ctx, a.NewAuditLog(action, c.Code, s.now())); err != nil {
		return nil, err
	}
	return &dto.EvidenceDownload{FileName: name, MimeType: ev.MimeType, Data: data}, nil
}
