package repository

import (
	"context"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/errx"
)

type facultyRepository struct {
	db *gorm.DB
}

// NewFacultyRepository membuat repository fakultas. Tipe kembaliannya interface contracts.FacultyRepository.
func NewFacultyRepository(db *gorm.DB) contracts.FacultyRepository {
	return &facultyRepository{db: db}
}

func (r *facultyRepository) FindAll(ctx context.Context) ([]entity.Faculty, error) {
	var out []entity.Faculty
	err := conn(ctx, r.db).Order("sort_order ASC, name ASC").Find(&out).Error
	return out, wrap(err, "list faculties")
}

func (r *facultyRepository) FindByID(ctx context.Context, id string) (*entity.Faculty, error) {
	return findOne[entity.Faculty](conn(ctx, r.db).Where("id = ?", id), errx.ErrFacultyNotFound, "find faculty")
}
