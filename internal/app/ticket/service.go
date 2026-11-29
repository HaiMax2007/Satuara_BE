package ticket

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
	"satuara_be/pkg/signedurl"
)

// Deps mengumpulkan dependency service tiket.
type Deps struct {
	CaseRepo       contracts.CaseRepository
	StageEventRepo contracts.CaseStageEventRepository
	ActivityRepo   contracts.CaseActivityRepository
	WitnessRepo    contracts.WitnessRepository
	EvidenceRepo   contracts.EvidenceFileRepository
	MessageRepo    contracts.MessageRepository // jumlah pesan pelapor yang belum dibaca
	AuditRepo      contracts.AuditLogRepository
	Tx             contracts.Transactor
	Cipher         *crypto.Cipher
	Signer         *signedurl.Signer // signed URL bukti
	Now            func() time.Time
}

type ticketService struct {
	Deps
}

// NewTicketService membuat service tiket konselor. Dependency dioper dari server (dependency injection).
func NewTicketService(deps Deps) contracts.TicketService {
	return &ticketService{Deps: deps}
}

func (s *ticketService) GetSummary(ctx context.Context, a dto.Actor) (*dto.TicketSummary, error) {
	rows, err := s.myTicketRows(ctx, a)
	if err != nil {
		return nil, err
	}
	var res dto.TicketSummary
	for _, r := range rows {
		if r.Urgency == enums.UrgencyMendesak && r.Stage != enums.StageSelesai {
			res.Urgent++
		}
		if r.Stage == enums.StageDivalidasi {
			res.AwaitingValidation++
		}
		if r.NearDeadline {
			res.NearDeadline++
		}
	}
	return &res, nil
}

func (s *ticketService) GetTickets(ctx context.Context, a dto.Actor, stage string) ([]dto.TicketRow, error) {
	if stage != "" && !enums.IsStage(stage) {
		return nil, errx.ErrInvalidStage
	}
	rows, err := s.myTicketRows(ctx, a)
	if err != nil {
		return nil, err
	}
	res := make([]dto.TicketRow, 0, len(rows))
	for _, r := range rows {
		if stage == "" || r.Stage == stage {
			res = append(res, r)
		}
	}
	return res, nil
}

func (s *ticketService) GetTicket(ctx context.Context, a dto.Actor, code, version string) (*dto.TicketDetail, error) {
	c, err := s.myTicket(ctx, a, code)
	if err != nil {
		return nil, err
	}
	if err := s.AuditRepo.Create(ctx, a.NewAuditLog("Membuka detail tiket", c.Code, s.Now())); err != nil {
		return nil, err
	}
	return s.detail(ctx, c, version)
}

// UpdateStage: riwayat tahap mengikuti FE (entri tahap yang sama diganti dengan waktu terbaru).
func (s *ticketService) UpdateStage(ctx context.Context, a dto.Actor, code, stage, version string) (*dto.TicketDetail, error) {
	var c *entity.Case
	err := s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		c, err = s.myTicket(ctx, a, code)
		if err != nil {
			return err
		}
		now := s.Now()
		if !c.ChangeStage(stage, now) {
			return nil // tahap sama: tidak ada perubahan
		}
		if err := s.CaseRepo.Update(ctx, c); err != nil {
			return err
		}
		if err := s.StageEventRepo.DeleteByStage(ctx, code, stage); err != nil {
			return err
		}
		if err := s.StageEventRepo.Create(ctx, entity.NewCaseStageEvent(code, stage, now)); err != nil {
			return err
		}
		if err := s.ActivityRepo.Create(ctx, entity.NewStageChangeActivity(code, stage, a.Initials, now)); err != nil {
			return err
		}
		return s.AuditRepo.Create(ctx, a.NewAuditLog("Mengubah tahap menjadi "+enums.StageLabel[stage], code, now))
	})
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, c, version)
}

// myTicket mengambil tiket milik konselor a. Tiket konselor lain dibalas "tidak ditemukan".
func (s *ticketService) myTicket(ctx context.Context, a dto.Actor, code string) (*entity.Case, error) {
	c, err := s.CaseRepo.FindByCode(ctx, code)
	if errors.Is(err, errx.ErrNotFound) {
		return nil, errx.ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}
	if !c.IsHandledBy(a.CounselorID) {
		return nil, errx.ErrTicketNotFound
	}
	return c, nil
}

// myTicketRows membentuk TicketRow untuk semua tiket konselor, sudah terurut (entity.CompareTickets).
func (s *ticketService) myTicketRows(ctx context.Context, a dto.Actor) ([]dto.TicketRow, error) {
	if !a.IsCounselor() {
		return nil, errx.ErrForbidden
	}
	list, err := s.CaseRepo.FindByCounselor(ctx, a.CounselorID)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(list, func(x, y entity.Case) int { return entity.CompareTickets(&x, &y) })
	return s.rows(ctx, list)
}

// rows mengambil saksi & jumlah pesan belum dibaca untuk semua tiket sekaligus.
func (s *ticketService) rows(ctx context.Context, list []entity.Case) ([]dto.TicketRow, error) {
	codes := make([]string, 0, len(list))
	convIDs := make([]string, 0, len(list))
	for _, c := range list {
		codes = append(codes, c.Code)
		convIDs = append(convIDs, c.ConversationID)
	}
	witnesses, err := s.WitnessRepo.FindByCases(ctx, codes)
	if err != nil {
		return nil, err
	}
	unread, err := s.MessageRepo.CountUnread(ctx, convIDs, enums.SenderPelapor)
	if err != nil {
		return nil, err
	}
	now := s.Now()
	res := make([]dto.TicketRow, 0, len(list))
	for i := range list {
		c := &list[i]
		res = append(res, dto.NewTicketRow(c, witnesses[c.Code], unread[c.ConversationID], now))
	}
	return res, nil
}

// detail membentuk detail tiket TANPA identitas pelapor. Bukti berupa signed URL berumur pendek.
func (s *ticketService) detail(ctx context.Context, c *entity.Case, version string) (*dto.TicketDetail, error) {
	rows, err := s.rows(ctx, []entity.Case{*c})
	if err != nil {
		return nil, err
	}
	var in entity.Incident
	if err := s.Cipher.DecryptJSON(c.IncidentEnc, &in); err != nil {
		return nil, fmt.Errorf("decrypt incident: %w", err)
	}

	files, err := s.EvidenceRepo.FindByCase(ctx, c.Code)
	if err != nil {
		return nil, err
	}
	evidence := make([]dto.TicketEvidence, 0, len(files))
	for i := range files {
		name, err := s.Cipher.DecryptString(files[i].FileNameEnc)
		if err != nil {
			return nil, fmt.Errorf("decrypt file name: %w", err)
		}
		item := dto.TicketEvidence{ID: files[i].ID, FileName: name}
		if files[i].HasFile() {
			u := s.Signer.URL(dto.EvidenceBasePath(version), dto.EvidenceLinkScope, files[i].ID)
			item.URL = &u
		}
		evidence = append(evidence, item)
	}

	witnesses, err := s.WitnessRepo.FindByCases(ctx, []string{c.Code})
	if err != nil {
		return nil, err
	}
	activities, err := s.ActivityRepo.FindByCase(ctx, c.Code)
	if err != nil {
		return nil, err
	}
	return &dto.TicketDetail{
		TicketRow:      rows[0],
		Incident:       dto.TicketIncident{Location: in.Location, Activity: in.Activity, Story: in.Story},
		Evidence:       evidence,
		Witnesses:      dto.NewWitnessStatuses(witnesses[c.Code]),
		Activity:       dto.NewActivityLogs(activities),
		ConversationID: c.ConversationID,
	}, nil
}
