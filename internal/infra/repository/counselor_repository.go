package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"satuara_be/domain/contracts"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
)

type counselorRepository struct {
	db *gorm.DB
}

// NewCounselorRepository membuat repository konselor. Tipe kembaliannya interface contracts.CounselorRepository.
func NewCounselorRepository(db *gorm.DB) contracts.CounselorRepository {
	return &counselorRepository{db: db}
}

func (r *counselorRepository) FindActive(ctx context.Context, facultyID string) ([]entity.Counselor, error) {
	q := conn(ctx, r.db).Where("status = ?", enums.CounselorAktif)
	if facultyID != "" {
		q = q.Where("faculty_id IN ?", []string{facultyID, enums.ULTKSPFacultyID})
	}
	var out []entity.Counselor
	// Konselor fakultas dulu, ULTKSP di akhir; lalu urut waktu dibuat & nama.
	err := q.Order("CASE WHEN faculty_id = '*' THEN 1 ELSE 0 END, created_at ASC, name ASC").Find(&out).Error
	return out, wrap(err, "list active counselors")
}

func (r *counselorRepository) FindAll(ctx context.Context) ([]entity.Counselor, error) {
	var out []entity.Counselor
	err := conn(ctx, r.db).Order("created_at DESC, name ASC").Find(&out).Error
	return out, wrap(err, "list counselors")
}

func (r *counselorRepository) FindByID(ctx context.Context, id string) (*entity.Counselor, error) {
	return findOne[entity.Counselor](conn(ctx, r.db).Where("id = ?", id), errx.ErrCounselorNotFound, "find counselor")
}

// FindByIDForUpdate: SELECT * FROM counselors WHERE id = ? FOR UPDATE.
func (r *counselorRepository) FindByIDForUpdate(ctx context.Context, id string) (*entity.Counselor, error) {
	return findOne[entity.Counselor](conn(ctx, r.db).Clauses(forUpdate).Where("id = ?", id),
		errx.ErrCounselorNotFound, "lock counselor")
}

func (r *counselorRepository) FindByEmailHMAC(ctx context.Context, emailHMAC string) (*entity.Counselor, error) {
	return findOne[entity.Counselor](conn(ctx, r.db).Where("email_hmac = ?", emailHMAC),
		errx.ErrCounselorNotFound, "find counselor by email")
}

// Create mengubah pelanggaran unique (email_hmac) menjadi errx.ErrEmailTaken.
// gorm.ErrDuplicatedKey muncul karena koneksi dibuka dengan TranslateError: true (database.NewPostgres).
func (r *counselorRepository) Create(ctx context.Context, c *entity.Counselor) error {
	if err := conn(ctx, r.db).Create(c).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errx.ErrEmailTaken
		}
		return fmt.Errorf("create counselor: %w", err)
	}
	return nil
}

func (r *counselorRepository) Update(ctx context.Context, c *entity.Counselor) error {
	return wrap(conn(ctx, r.db).Save(c).Error, "update counselor "+c.ID)
}
