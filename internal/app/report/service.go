package report

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
)

// Config adalah pengaturan laporan dari env (dioper dari server).
type Config struct {
	CaseDeadline   time.Duration // batas waktu penanganan kasus sejak dikirim
	WitnessLinkTTL time.Duration // umur tautan tanda tangan saksi
}

// Deps mengumpulkan dependency service laporan (banyak tabel ikut berubah saat submit).
type Deps struct {
	DraftRepo        contracts.ReportDraftRepository
	EvidenceRepo     contracts.EvidenceFileRepository
	FacultyRepo      contracts.FacultyRepository
	CounselorRepo    contracts.CounselorRepository
	CaseRepo         contracts.CaseRepository
	StageEventRepo   contracts.CaseStageEventRepository
	ActivityRepo     contracts.CaseActivityRepository
	WitnessRepo      contracts.WitnessRepository
	ConversationRepo contracts.ConversationRepository
	MessageRepo      contracts.MessageRepository
	Storage          contracts.FileStorage
	Directory        contracts.CounselorDirectory // cek sisa kuota konselor saat submit
	Notifier         contracts.WitnessNotifier    // email undangan saksi setelah submit
	Tx               contracts.Transactor
	Cipher           *crypto.Cipher
	Now              func() time.Time
}

// reportService dibagi ke tiga file: service.go (draf), evidence.go (bukti), submit.go (kirim laporan).
type reportService struct {
	cfg Config
	Deps
}

// NewReportService membuat service laporan. Dependency dioper dari server (dependency injection).
func NewReportService(cfg Config, deps Deps) contracts.ReportService {
	return &reportService{cfg: cfg, Deps: deps}
}

// GetDraft: belum punya draf → nil (FE menerima {"data": null}).
func (s *reportService) GetDraft(ctx context.Context, a dto.Actor) (*dto.ReportDraft, error) {
	d, err := s.DraftRepo.FindByUser(ctx, a.UserID)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.draftResponse(ctx, d)
}

// SaveDraft: isian sudah divalidasi handler (dto.DraftUpdate.Validate). Fakultas & konselor dicek di sini
// karena butuh database.
func (s *reportService) SaveDraft(ctx context.Context, a dto.Actor, upd dto.DraftUpdate) (*dto.ReportDraft, error) {
	var saved *entity.ReportDraft
	err := s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		d, err := s.lockOrCreateDraft(ctx, a.UserID)
		if err != nil {
			return err
		}
		if err := s.applyFacultyCounselor(ctx, d, upd); err != nil {
			return err
		}
		if upd.Incident.Set {
			in := upd.Incident.Value // null → isian kosong
			enc, err := s.Cipher.EncryptJSON(entity.Incident{
				Location: strings.TrimSpace(in.Location),
				Activity: strings.TrimSpace(in.Activity),
				Story:    strings.TrimSpace(in.Story),
			})
			if err != nil {
				return fmt.Errorf("encrypt incident: %w", err)
			}
			d.IncidentEnc = enc
			d.Urgency = in.Urgency
		}
		if upd.Witnesses.Set {
			ws := make([]entity.DraftWitness, 0, len(upd.Witnesses.Value))
			for _, w := range upd.Witnesses.Value {
				ws = append(ws, entity.DraftWitness{Name: w.Name, Email: w.Email})
			}
			enc, err := s.Cipher.EncryptJSON(ws)
			if err != nil {
				return fmt.Errorf("encrypt witnesses: %w", err)
			}
			d.WitnessesEnc = enc
		}
		if upd.WitnessConsent.Set {
			d.WitnessConsent = !upd.WitnessConsent.Null && upd.WitnessConsent.Value
		}
		if upd.LastStep.Set {
			d.LastStep = upd.LastStep.Value
		}
		d.UpdatedAt = s.Now()
		if err := s.DraftRepo.Update(ctx, d); err != nil {
			return err
		}
		saved = d
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.draftResponse(ctx, saved)
}

// applyFacultyCounselor menerapkan facultyId/counselorId. Konselor harus aktif dan melayani fakultas
// terpilih (atau ULTKSP). Bila fakultas diganti dan konselor lama tidak cocok lagi, konselor dikosongkan.
func (s *reportService) applyFacultyCounselor(ctx context.Context, d *entity.ReportDraft, upd dto.DraftUpdate) error {
	if upd.FacultyID.Set {
		if upd.FacultyID.Null || upd.FacultyID.Value == "" {
			d.FacultyID = nil
		} else {
			f, err := s.FacultyRepo.FindByID(ctx, upd.FacultyID.Value)
			if errors.Is(err, errx.ErrNotFound) {
				return errx.Field("facultyId", "Fakultas tidak ditemukan.")
			}
			if err != nil {
				return err
			}
			d.FacultyID = &f.ID
		}
	}

	if upd.CounselorID.Set {
		if upd.CounselorID.Null || upd.CounselorID.Value == "" {
			d.CounselorID = nil
			return nil
		}
		c, err := s.CounselorRepo.FindByID(ctx, upd.CounselorID.Value)
		if err != nil && !errors.Is(err, errx.ErrNotFound) {
			return err
		}
		if err != nil || !c.IsActive() || !c.ServesFaculty(d.FacultyID) {
			return errx.Field("counselorId", "Konselor ini tidak tersedia untuk fakultas yang dipilih.")
		}
		d.CounselorID = &c.ID
		return nil
	}

	// Fakultas berubah tanpa memilih konselor baru: lepas konselor yang tidak cocok lagi.
	if upd.FacultyID.Set && d.CounselorID != nil {
		c, err := s.CounselorRepo.FindByID(ctx, *d.CounselorID)
		if err != nil && !errors.Is(err, errx.ErrNotFound) {
			return err
		}
		if err != nil || !c.ServesFaculty(d.FacultyID) {
			d.CounselorID = nil
		}
	}
	return nil
}

// DiscardDraft: tidak punya draf dianggap berhasil. File bukti dihapus dari penyimpanan setelah commit.
func (s *reportService) DiscardDraft(ctx context.Context, a dto.Actor) error {
	var keys []string
	err := s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		d, err := s.DraftRepo.FindByUserForUpdate(ctx, a.UserID)
		if errors.Is(err, errx.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		evidence, err := s.EvidenceRepo.FindByDraft(ctx, d.ID)
		if err != nil {
			return err
		}
		for _, e := range evidence {
			keys = append(keys, e.StorageKey)
		}
		if err := s.EvidenceRepo.DeleteByDraft(ctx, d.ID); err != nil {
			return err
		}
		return s.DraftRepo.Delete(ctx, d.ID)
	})
	if err != nil {
		return err
	}
	s.deleteStoredFiles(ctx, keys)
	return nil
}

// lockOrCreateDraft mengambil draf pengguna (terkunci sampai transaksi selesai), atau membuatnya.
func (s *reportService) lockOrCreateDraft(ctx context.Context, userID string) (*entity.ReportDraft, error) {
	if err := s.DraftRepo.CreateIfAbsent(ctx, entity.NewReportDraft(userID, s.Now())); err != nil {
		return nil, err
	}
	return s.DraftRepo.FindByUserForUpdate(ctx, userID)
}

// draftResponse mendekripsi isi draf lalu membentuk dto.ReportDraft.
func (s *reportService) draftResponse(ctx context.Context, d *entity.ReportDraft) (*dto.ReportDraft, error) {
	var in entity.Incident
	if err := s.Cipher.DecryptJSON(d.IncidentEnc, &in); err != nil {
		return nil, fmt.Errorf("decrypt incident: %w", err)
	}
	var ws []entity.DraftWitness
	if err := s.Cipher.DecryptJSON(d.WitnessesEnc, &ws); err != nil {
		return nil, fmt.Errorf("decrypt witnesses: %w", err)
	}
	evidence, err := s.EvidenceRepo.FindByDraft(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	files := make([]dto.EvidenceFile, 0, len(evidence))
	for i := range evidence {
		name, err := s.Cipher.DecryptString(evidence[i].FileNameEnc)
		if err != nil {
			return nil, fmt.Errorf("decrypt file name: %w", err)
		}
		files = append(files, dto.NewEvidenceFile(&evidence[i], name))
	}
	res := dto.NewReportDraft(d, in, ws, files)
	return &res, nil
}

// deleteStoredFiles menghapus file di penyimpanan (best effort; kegagalan hanya dicatat di log).
func (s *reportService) deleteStoredFiles(ctx context.Context, keys []string) {
	for _, k := range keys {
		if k == "" {
			continue
		}
		if err := s.Storage.Delete(context.WithoutCancel(ctx), k); err != nil {
			slog.Warn("delete stored evidence", "key", k, "err", err)
		}
	}
}
