package cases

import (
	"context"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type caseService struct {
	repo           contracts.CaseRepository
	stageEventRepo contracts.CaseStageEventRepository
	witnessRepo    contracts.WitnessRepository
	directory      contracts.CounselorDirectory // data konselor penangan kasus
}

// NewCaseService membuat service tracker kasus. Dependency dioper dari server (dependency injection).
func NewCaseService(
	repo contracts.CaseRepository,
	stageEventRepo contracts.CaseStageEventRepository,
	witnessRepo contracts.WitnessRepository,
	directory contracts.CounselorDirectory,
) contracts.CaseService {
	return &caseService{repo: repo, stageEventRepo: stageEventRepo, witnessRepo: witnessRepo, directory: directory}
}

func (s *caseService) GetMyCases(ctx context.Context, a dto.Actor) ([]dto.CaseSummary, error) {
	list, err := s.repo.FindByOwner(ctx, a.UserID)
	if err != nil {
		return nil, err
	}
	return s.summaries(ctx, list)
}

// GetMyCase: kasus milik orang lain dibalas "tidak ditemukan", sama seperti kasus yang tidak ada.
func (s *caseService) GetMyCase(ctx context.Context, a dto.Actor, code string) (*dto.CaseSummary, error) {
	c, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		return nil, err // errx.ErrCaseNotFound
	}
	if !c.IsOwnedBy(a.UserID) {
		return nil, errx.ErrCaseNotFound
	}
	res, err := s.summaries(ctx, []entity.Case{*c})
	if err != nil {
		return nil, err
	}
	return &res[0], nil
}

// summaries mengambil riwayat tahap, saksi, dan konselor untuk semua kasus sekaligus (bukan per kasus).
func (s *caseService) summaries(ctx context.Context, list []entity.Case) ([]dto.CaseSummary, error) {
	codes := make([]string, 0, len(list))
	counselorIDs := make([]string, 0, len(list))
	for _, c := range list {
		codes = append(codes, c.Code)
		counselorIDs = append(counselorIDs, c.CounselorID)
	}
	events, err := s.stageEventRepo.FindByCases(ctx, codes)
	if err != nil {
		return nil, err
	}
	witnesses, err := s.witnessRepo.FindByCases(ctx, codes)
	if err != nil {
		return nil, err
	}
	counselors, err := s.directory.SummariesByID(ctx, counselorIDs)
	if err != nil {
		return nil, err
	}
	res := make([]dto.CaseSummary, 0, len(list))
	for i := range list {
		c := &list[i]
		res = append(res, dto.NewCaseSummary(c, counselors[c.CounselorID], events[c.Code], witnesses[c.Code]))
	}
	return res, nil
}
