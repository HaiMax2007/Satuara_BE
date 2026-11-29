package contracts

import (
	"context"

	"satuara_be/domain/entity"
)

// FacultyRepository adalah "janji" cara mengakses data fakultas.
// Implementasinya ada di internal/infra/repository/faculty_repository.go (GORM).
type FacultyRepository interface {
	// FindAll mengambil semua fakultas, urut sort_order.
	FindAll(ctx context.Context) ([]entity.Faculty, error)
	// FindByID mengembalikan errx.ErrFacultyNotFound bila tidak ada.
	FindByID(ctx context.Context, id string) (*entity.Faculty, error)
}
