package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// FacultyService berisi daftar fakultas & konselornya (F6). Implementasinya ada di
// internal/app/faculty/service.go.
type FacultyService interface {
	// GetFaculties: availableCounselors = konselor aktif fakultas itu + ULTKSP yang masih punya slot hari ini.
	GetFaculties(ctx context.Context) ([]dto.Faculty, error)
	// GetFacultyCounselors: konselor aktif fakultas itu + ULTKSP. Fakultas tidak dikenal → 404.
	GetFacultyCounselors(ctx context.Context, facultyID string) ([]dto.Counselor, error)
}
