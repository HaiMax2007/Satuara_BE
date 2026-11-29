package report

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
)

// maxFileName adalah panjang maksimal nama file asli yang disimpan.
const maxFileName = 200

// allowedMime adalah jenis file bukti yang diterima, dideteksi dari ISI file (bukan nama/ekstensi).
var allowedMime = []string{"image/jpeg", "image/png", "application/pdf"}

// defaultExt dipakai bila nama file asli kosong.
var defaultExt = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "application/pdf": ".pdf"}

// UploadEvidence: file dienkripsi SEBELUM dikirim ke penyimpanan; slot yang sudah terisi diganti dan
// file lamanya dihapus setelah commit.
func (s *reportService) UploadEvidence(ctx context.Context, a dto.Actor, up dto.EvidenceUpload) (*dto.EvidenceFile, error) {
	if up.Slot < 1 || up.Slot > enums.RequiredEvidence {
		return nil, errx.ErrEvidenceSlot
	}
	if len(up.Data) == 0 {
		return nil, errx.ErrEvidenceEmpty
	}
	if len(up.Data) > enums.MaxEvidenceBytes {
		return nil, errx.ErrEvidenceTooLarge
	}
	mime, _, _ := strings.Cut(http.DetectContentType(up.Data), ";")
	if !slices.Contains(allowedMime, mime) {
		return nil, errx.ErrEvidenceType
	}
	name := cleanFileName(up.FileName, mime)

	encData, err := s.Cipher.Encrypt(up.Data)
	if err != nil {
		return nil, fmt.Errorf("encrypt evidence: %w", err)
	}
	encName, err := s.Cipher.EncryptString(name)
	if err != nil {
		return nil, fmt.Errorf("encrypt file name: %w", err)
	}
	random, err := crypto.RandomHex(16)
	if err != nil {
		return nil, fmt.Errorf("evidence key: %w", err)
	}
	key := "evidence/" + random
	url, err := s.Storage.Save(ctx, key, encData)
	if err != nil {
		return nil, fmt.Errorf("store evidence: %w", err)
	}

	now := s.Now()
	var (
		ev       *entity.EvidenceFile
		replaced []string
	)
	err = s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		d, err := s.lockOrCreateDraft(ctx, a.UserID)
		if err != nil {
			return err
		}
		existing, err := s.EvidenceRepo.FindByDraft(ctx, d.ID)
		if err != nil {
			return err
		}
		for _, e := range existing {
			if e.Slot == up.Slot {
				if err := s.EvidenceRepo.Delete(ctx, e.ID); err != nil {
					return err
				}
				replaced = append(replaced, e.StorageKey)
			}
		}
		ev = entity.NewEvidenceFile(d.ID, up.Slot, encName, int64(len(up.Data)), mime, key, url, now)
		if err := s.EvidenceRepo.Create(ctx, ev); err != nil {
			return err
		}
		d.UpdatedAt = now
		return s.DraftRepo.Update(ctx, d)
	})
	if err != nil {
		s.deleteStoredFiles(ctx, []string{key}) // jangan tinggalkan file yatim
		return nil, err
	}
	s.deleteStoredFiles(ctx, replaced)
	res := dto.NewEvidenceFile(ev, name)
	return &res, nil
}

// DeleteEvidence: bukti yang bukan milik draf pengguna dibalas "tidak ditemukan".
func (s *reportService) DeleteEvidence(ctx context.Context, a dto.Actor, id string) error {
	var key string
	err := s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		d, err := s.DraftRepo.FindByUserForUpdate(ctx, a.UserID)
		if errors.Is(err, errx.ErrNotFound) {
			return errx.ErrEvidenceNotFound
		}
		if err != nil {
			return err
		}
		ev, err := s.EvidenceRepo.FindByID(ctx, id)
		if err != nil {
			return err // errx.ErrEvidenceNotFound
		}
		if !ev.BelongsToDraft(d.ID) {
			return errx.ErrEvidenceNotFound
		}
		if err := s.EvidenceRepo.Delete(ctx, ev.ID); err != nil {
			return err
		}
		key = ev.StorageKey
		d.UpdatedAt = s.Now()
		return s.DraftRepo.Update(ctx, d)
	})
	if err != nil {
		return err
	}
	s.deleteStoredFiles(ctx, []string{key})
	return nil
}

// cleanFileName menyimpan nama file asli secukupnya (tanpa path & karakter kontrol), maks. 200 karakter.
func cleanFileName(name, mime string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '"' || r == '/' {
			return -1
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" || name == "." {
		name = "bukti" + defaultExt[mime]
	}
	if r := []rune(name); len(r) > maxFileName {
		name = string(r[len(r)-maxFileName:])
	}
	return name
}
