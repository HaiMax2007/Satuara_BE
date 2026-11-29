package report

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
	"satuara_be/pkg/validator"
)

// Submit: semua pelanggaran syarat dikembalikan sekaligus di fields (422). Konselor yang tidak aktif,
// menjeda penerimaan, atau kuotanya habis → 409.
//
// Dalam SATU transaksi: kasus + riwayat + aktivitas, bukti dipindah, 3 saksi + token, ruang chat +
// sapaan konselor, draf dihapus. Email saksi dikirim SETELAH commit.
func (s *reportService) Submit(ctx context.Context, a dto.Actor, req dto.SubmitReportRequest) (*dto.SubmitReportResult, error) {
	var (
		code    string
		invites []dto.WitnessInvite
	)
	err := s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		d, err := s.DraftRepo.FindByUserForUpdate(ctx, a.UserID)
		if err != nil {
			return err // errx.ErrDraftNotFound
		}
		var in entity.Incident
		if err := s.Cipher.DecryptJSON(d.IncidentEnc, &in); err != nil {
			return fmt.Errorf("decrypt incident: %w", err)
		}
		var witnesses []entity.DraftWitness
		if err := s.Cipher.DecryptJSON(d.WitnessesEnc, &witnesses); err != nil {
			return fmt.Errorf("decrypt witnesses: %w", err)
		}
		evidence, err := s.EvidenceRepo.FindByDraft(ctx, d.ID)
		if err != nil {
			return err
		}
		if err := checkSubmittable(req, d, in, witnesses, evidence); err != nil {
			return err
		}

		counselor, err := s.lockAvailableCounselor(ctx, d)
		if err != nil {
			return err
		}

		code, err = s.CaseRepo.NextCode(ctx)
		if err != nil {
			return err
		}
		now := s.Now()
		conv := entity.NewTicketConversation(code, a.UserID, counselor.ID, now)
		c := entity.NewCase(code, a.UserID, counselor.ID, *d.Urgency, d.IncidentEnc, conv.ID, s.cfg.CaseDeadline, now)
		if err := s.CaseRepo.Create(ctx, c); err != nil {
			return err
		}
		if err := s.StageEventRepo.Create(ctx, entity.NewCaseStageEvent(code, enums.StageDiterima, now)); err != nil {
			return err
		}
		if err := s.ActivityRepo.Create(ctx, entity.NewCaseActivity(code, "Laporan masuk", now)); err != nil {
			return err
		}
		if c.IsUrgent() {
			act := entity.NewCaseActivity(code, "Ditandai mendesak oleh pelapor", now.Add(time.Millisecond))
			if err := s.ActivityRepo.Create(ctx, act); err != nil {
				return err
			}
		}
		if err := s.EvidenceRepo.MoveToCase(ctx, d.ID, code); err != nil {
			return err
		}

		invites, err = s.createWitnesses(ctx, code, witnesses, now)
		if err != nil {
			return err
		}

		if err := s.ConversationRepo.Create(ctx, conv); err != nil {
			return err
		}
		greeting, err := s.Cipher.EncryptString(counselor.GreetingText())
		if err != nil {
			return fmt.Errorf("encrypt greeting: %w", err)
		}
		if err := s.MessageRepo.Create(ctx, entity.NewMessage(conv.ID, enums.SenderKonselor, greeting, now)); err != nil {
			return err
		}

		return s.DraftRepo.Delete(ctx, d.ID)
	})
	if err != nil {
		return nil, err
	}
	s.Notifier.SendInvites(ctx, invites)
	return &dto.SubmitReportResult{CaseCode: code}, nil
}

// lockAvailableCounselor mengunci baris konselor (dua submit bersamaan tidak bisa sama-sama mengambil
// slot terakhir), lalu memastikan konselor aktif, melayani fakultas draf, dan masih punya kuota hari ini.
func (s *reportService) lockAvailableCounselor(ctx context.Context, d *entity.ReportDraft) (*entity.Counselor, error) {
	counselor, err := s.CounselorRepo.FindByIDForUpdate(ctx, *d.CounselorID)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, errx.ErrCounselorBusy
	}
	if err != nil {
		return nil, err
	}
	if !counselor.IsActive() || !counselor.ServesFaculty(d.FacultyID) {
		return nil, errx.ErrCounselorBusy
	}
	summaries, err := s.Directory.Summaries(ctx, []entity.Counselor{*counselor})
	if err != nil {
		return nil, err
	}
	if summaries[0].SlotsLeftToday <= 0 {
		return nil, errx.ErrCounselorBusy
	}
	return counselor, nil
}

// createWitnesses menyimpan saksi (nama & email terenkripsi, token sebagai hash) dan menyiapkan email
// undangan berisi token asli.
func (s *reportService) createWitnesses(ctx context.Context, code string, ws []entity.DraftWitness, now time.Time) ([]dto.WitnessInvite, error) {
	rows := make([]entity.Witness, 0, len(ws))
	invites := make([]dto.WitnessInvite, 0, len(ws))
	expires := now.Add(s.cfg.WitnessLinkTTL)
	for i, w := range ws {
		name, email := validator.CollapseSpaces(w.Name), validator.NormalizeEmail(w.Email)
		token, err := crypto.RandomToken(32)
		if err != nil {
			return nil, fmt.Errorf("witness token: %w", err)
		}
		nameEnc, err := s.Cipher.EncryptString(name)
		if err != nil {
			return nil, fmt.Errorf("encrypt witness name: %w", err)
		}
		emailEnc, err := s.Cipher.EncryptString(email)
		if err != nil {
			return nil, fmt.Errorf("encrypt witness email: %w", err)
		}
		rows = append(rows, entity.NewWitness(code, i+1, nameEnc, emailEnc, email, crypto.SHA256Hex(token), expires))
		invites = append(invites, dto.WitnessInvite{Name: name, Email: email, Token: token, ExpiresAt: expires})
	}
	if err := s.WitnessRepo.CreateMany(ctx, rows); err != nil {
		return nil, err
	}
	return invites, nil
}

// checkSubmittable mengumpulkan SEMUA syarat yang belum terpenuhi (bukan berhenti di yang pertama).
func checkSubmittable(req dto.SubmitReportRequest, d *entity.ReportDraft, in entity.Incident,
	ws []entity.DraftWitness, evidence []entity.EvidenceFile,
) error {
	v := validator.New()
	v.Check(req.HonestyStatement, "honestyStatement", "Centang pernyataan bahwa laporan ini sesuai dengan yang kamu alami.")
	v.Check(d.CounselorID != nil, "counselorId", "Pilih konselor terlebih dahulu.")
	v.Check(in.Location != "", "location", "Lokasi kejadian wajib diisi.")
	v.Check(in.Activity != "", "activity", "Jenis kegiatan saat kejadian wajib diisi.")
	v.Check(in.Story != "", "story", "Kronologi singkat wajib diisi.")
	v.Check(d.Urgency != nil && enums.IsUrgency(*d.Urgency), "urgency", "Pilih apakah laporan ini mendesak.")
	v.Check(entity.FilledSlots(evidence, enums.RequiredEvidence), "evidence", "Unggah tepat 3 bukti (slot 1, 2, dan 3).")

	if len(ws) != enums.RequiredWitnesses {
		v.Add("witnesses", "Isi tepat 3 saksi.")
	}
	seen := map[string]bool{}
	for i, w := range ws {
		name, email := validator.CollapseSpaces(w.Name), validator.NormalizeEmail(w.Email)
		prefix := "witnesses." + strconv.Itoa(i+1)
		if name == "" {
			v.Add(prefix+".name", "Nama saksi wajib diisi.")
			v.Add("witnesses", "Lengkapi nama dan email ketiga saksi.")
		}
		if !validator.IsEmail(email) {
			v.Add(prefix+".email", "Email saksi tidak valid.")
			v.Add("witnesses", "Lengkapi nama dan email ketiga saksi.")
		} else if seen[email] {
			v.Add(prefix+".email", "Email saksi tidak boleh sama.")
			v.Add("witnesses", "Email saksi tidak boleh sama.")
		}
		seen[email] = true
	}
	v.Check(d.WitnessConsent, "witnessConsent", "Setujui pengiriman tautan tanda tangan ke saksi.")
	return v.Err()
}
