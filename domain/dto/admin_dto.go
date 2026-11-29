package dto

import (
	"time"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/validator"
)

// CounselorAccount adalah akun konselor untuk admin (email didekripsi).
type CounselorAccount struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Unit       string    `json:"unit"`
	FacultyID  string    `json:"facultyId"`
	DailyQuota int       `json:"dailyQuota"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

// NewCounselorAccount mengubah entity.Counselor menjadi CounselorAccount.
func NewCounselorAccount(c *entity.Counselor, email string) CounselorAccount {
	return CounselorAccount{ID: c.ID, Name: c.Name, Email: email, Unit: c.Unit, FacultyID: c.FacultyID,
		DailyQuota: c.DailyQuota, Status: c.Status, CreatedAt: c.CreatedAt}
}

// NewCounselorInput adalah body POST /admin/counselors.
type NewCounselorInput struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	FacultyID  string `json:"facultyId"`
	DailyQuota int    `json:"dailyQuota"`
}

// Validate merapikan nama & email, lalu memeriksa nama 3–120, email UB, unit dipilih, kuota 1–8.
// Keberadaan fakultas dicek service (butuh database).
func (in *NewCounselorInput) Validate() error {
	in.Name = validator.CollapseSpaces(in.Name)
	in.Email = validator.NormalizeEmail(in.Email)
	v := validator.New()
	v.Check(validator.Len(in.Name) >= 3, "name", "Nama minimal 3 huruf.")
	v.Check(validator.Len(in.Name) <= 120, "name", "Nama maksimal 120 karakter.")
	v.Check(validator.IsUBStaffEmail(in.Email), "email", "Gunakan email resmi UB (…@ub.ac.id).")
	v.Check(in.DailyQuota >= enums.QuotaMin && in.DailyQuota <= enums.QuotaMax, "dailyQuota", "Kuota harian 1–8 sesi.")
	v.Check(in.FacultyID != "", "facultyId", "Pilih unit penempatan.")
	return v.Err()
}

// CounselorStatusUpdate adalah body PATCH /admin/counselors/{id}.
type CounselorStatusUpdate struct {
	Status string `json:"status"`
}

// Validate: admin hanya boleh mengirim aktif atau nonaktif ("diundang" diatur sistem).
func (u *CounselorStatusUpdate) Validate() error {
	if u.Status != enums.CounselorAktif && u.Status != enums.CounselorNonaktif {
		return errx.ErrInvalidCounselorStatus
	}
	return nil
}
