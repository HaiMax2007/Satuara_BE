package faculty

import (
	"context"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/enums"
)

type facultyService struct {
	repo          contracts.FacultyRepository
	counselorRepo contracts.CounselorRepository
	directory     contracts.CounselorDirectory // membentuk dto.Counselor + sisa kuota hari ini
}

// NewFacultyService membuat service fakultas. Dependency dioper dari server (dependency injection).
func NewFacultyService(
	repo contracts.FacultyRepository,
	counselorRepo contracts.CounselorRepository,
	directory contracts.CounselorDirectory,
) contracts.FacultyService {
	return &facultyService{repo: repo, counselorRepo: counselorRepo, directory: directory}
}

// GetFaculties: availableCounselors menghitung konselor fakultas itu + ULTKSP yang masih punya slot.
func (s *facultyService) GetFaculties(ctx context.Context) ([]dto.Faculty, error) {
	faculties, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	active, err := s.counselorRepo.FindActive(ctx, "")
	if err != nil {
		return nil, err
	}
	counselors, err := s.directory.Summaries(ctx, active)
	if err != nil {
		return nil, err
	}

	res := make([]dto.Faculty, 0, len(faculties))
	for _, f := range faculties {
		available := 0
		for _, c := range counselors {
			if (c.FacultyID == f.ID || c.FacultyID == enums.ULTKSPFacultyID) && c.SlotsLeftToday > 0 {
				available++
			}
		}
		res = append(res, dto.Faculty{ID: f.ID, Name: f.Name, AvailableCounselors: available})
	}
	return res, nil
}

func (s *facultyService) GetFacultyCounselors(ctx context.Context, facultyID string) ([]dto.Counselor, error) {
	if _, err := s.repo.FindByID(ctx, facultyID); err != nil {
		return nil, err // errx.ErrFacultyNotFound
	}
	list, err := s.counselorRepo.FindActive(ctx, facultyID)
	if err != nil {
		return nil, err
	}
	return s.directory.Summaries(ctx, list)
}
