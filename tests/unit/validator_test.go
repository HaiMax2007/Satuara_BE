package unit

import (
	"encoding/json"
	"testing"

	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/pkg/validator"
)

func TestEmailChecks(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in      string
		email   bool
		ubStaff bool
	}{
		{"dewi.anggraini@ub.ac.id", true, true},
		{"nama@filkom.ub.ac.id", true, true},
		{"budi@student.ub.ac.id", true, true},
		{"x@gmail.com", true, false},
		{"x@notub.ac.id", true, false},
		{"tanpa-at", false, false},
		{"a@b", false, false},
		{"Nama <a@b.com>", false, false},
		{"", false, false},
	}
	for _, tt := range tests {
		if got := validator.IsEmail(tt.in); got != tt.email {
			t.Errorf("IsEmail(%q) = %v; want %v", tt.in, got, tt.email)
		}
		if got := validator.IsUBStaffEmail(tt.in); got != tt.ubStaff {
			t.Errorf("IsUBStaffEmail(%q) = %v; want %v", tt.in, got, tt.ubStaff)
		}
	}
}

func TestValidateCollectsAllFields(t *testing.T) {
	t.Parallel()
	v := validator.New()
	v.Check(false, "name", "nama salah")
	v.Check(false, "email", "email salah")
	v.Check(false, "name", "pesan kedua untuk field sama diabaikan")
	v.Check(true, "quota", "tidak dicatat")
	err := v.Err()
	de, ok := errx.As(err)
	if !ok || de.Kind != errx.KindValidation || de.Code != "validation_failed" {
		t.Fatalf("Err() = %v; want 422 validation_failed", err)
	}
	if len(de.Fields) != 2 || de.Fields["name"] != "nama salah" {
		t.Errorf("fields = %v; want name & email saja, pesan pertama", de.Fields)
	}
	if validator.New().Err() != nil {
		t.Error("Err() tanpa pelanggaran harus nil")
	}
}

func TestDraftUpdateOptionalFields(t *testing.T) {
	t.Parallel()
	var upd dto.DraftUpdate
	if err := json.Unmarshal([]byte(`{"facultyId":"filkom","counselorId":null}`), &upd); err != nil {
		t.Fatal(err)
	}
	if !upd.FacultyID.Set || upd.FacultyID.Null || upd.FacultyID.Value != "filkom" {
		t.Errorf("facultyId = %+v; want set berisi filkom", upd.FacultyID)
	}
	if !upd.CounselorID.Set || !upd.CounselorID.Null {
		t.Errorf("counselorId = %+v; want set & null", upd.CounselorID)
	}
	if upd.Incident.Set || upd.Witnesses.Set || upd.LastStep.Set {
		t.Error("field yang tidak dikirim tidak boleh dianggap set")
	}
}
