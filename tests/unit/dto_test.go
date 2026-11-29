package unit

import (
	"encoding/base64"
	"strings"
	"testing"

	"satuara_be/domain/dto"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
)

// fieldsOf mengambil fields dari error validasi (nil bila valid).
func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	if err == nil {
		return nil
	}
	de, ok := errx.As(err)
	if !ok || de.Kind != errx.KindValidation {
		t.Fatalf("error = %v; want 422 validation_failed", err)
	}
	return de.Fields
}

func ptr[T any](v T) *T { return &v }

func TestSlotUpdateValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		in         dto.SlotUpdate
		wantFields []string
	}{
		{"terisi lengkap", dto.SlotUpdate{Status: enums.SlotTerisi, CaseCode: ptr("SAT-0012"), Mode: ptr("daring")}, nil},
		{"terisi tanpa tiket & mode", dto.SlotUpdate{Status: enums.SlotTerisi}, []string{"caseCode", "mode"}},
		{"teks kosong dianggap null", dto.SlotUpdate{Status: enums.SlotTerisi, CaseCode: ptr("  "), Mode: ptr("daring")}, []string{"caseCode"}},
		{"status tidak dikenal", dto.SlotUpdate{Status: "libur"}, []string{"status"}},
		{"mode tidak dikenal", dto.SlotUpdate{Status: enums.SlotDitutup, Mode: ptr("telepon")}, []string{"mode"}},
		{"catatan terlalu panjang", dto.SlotUpdate{Status: enums.SlotDitutup, Note: ptr(strings.Repeat("a", 201))}, []string{"note"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fields := fieldsOf(t, tt.in.Validate())
			if len(fields) != len(tt.wantFields) {
				t.Fatalf("fields = %v; want %v", fields, tt.wantFields)
			}
			for _, f := range tt.wantFields {
				if _, ok := fields[f]; !ok {
					t.Errorf("fields = %v; want memuat %q", fields, f)
				}
			}
		})
	}

	// Slot ditutup tidak menyimpan tiket & mode.
	closed := dto.SlotUpdate{Status: enums.SlotDitutup, CaseCode: ptr("SAT-0012"), Mode: ptr("daring")}
	if err := closed.Validate(); err != nil || closed.CaseCode != nil || closed.Mode != nil {
		t.Errorf("ditutup: err=%v caseCode=%v mode=%v; want valid & keduanya nil", err, closed.CaseCode, closed.Mode)
	}
}

func TestCounselorSettingsValidate(t *testing.T) {
	t.Parallel()
	valid := func() dto.CounselorSettings {
		return dto.CounselorSettings{DailyQuota: 5, WorkDays: []int{5, 1, 1}, StartHour: 9, EndHour: 16,
			Modes: []string{"luring", "daring"}, OfflineLocation: "  Ruang   A  ", Greeting: " Halo "}
	}
	s := valid()
	if err := s.Validate(); err != nil {
		t.Fatalf("pengaturan valid ditolak: %v", err)
	}
	if len(s.WorkDays) != 2 || s.WorkDays[0] != 1 || s.Modes[0] != "daring" || s.OfflineLocation != "Ruang A" || s.Greeting != "Halo" {
		t.Errorf("hasil rapikan = %+v; want hari & mode unik terurut, spasi dirapikan", s)
	}

	bad := valid()
	bad.DailyQuota, bad.StartHour, bad.EndHour, bad.WorkDays, bad.Modes = 9, 10, 10, []int{6}, nil
	fields := fieldsOf(t, bad.Validate())
	for _, f := range []string{"dailyQuota", "endHour", "workDays", "modes"} {
		if _, ok := fields[f]; !ok {
			t.Errorf("fields = %v; want memuat %q", fields, f)
		}
	}
}

func TestWitnessSignPayloadValidate(t *testing.T) {
	t.Parallel()
	sig := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\nisi"))
	ok := dto.WitnessSignPayload{FullName: "  Andi   Saputra ", Signature: sig, ConsentToContact: ptr(false)}
	if err := ok.Validate(); err != nil || ok.FullName != "Andi Saputra" {
		t.Errorf("payload valid: err=%v nama=%q; want nil & nama dirapikan", err, ok.FullName)
	}
	bad := dto.WitnessSignPayload{FullName: "A", Signature: "bukan-gambar"}
	fields := fieldsOf(t, bad.Validate())
	if len(fields) != 3 {
		t.Errorf("fields = %v; want fullName, signature, consentToContact", fields)
	}
}

func TestNewCounselorInputValidate(t *testing.T) {
	t.Parallel()
	in := dto.NewCounselorInput{Name: " Dewi  Anggraini ", Email: " Dewi.A@FILKOM.ub.ac.id ", FacultyID: "filkom", DailyQuota: 5}
	if err := in.Validate(); err != nil || in.Email != "dewi.a@filkom.ub.ac.id" || in.Name != "Dewi Anggraini" {
		t.Errorf("input valid: err=%v email=%q nama=%q", err, in.Email, in.Name)
	}
	bad := dto.NewCounselorInput{Name: "Di", Email: "dewi@gmail.com", DailyQuota: 0}
	fields := fieldsOf(t, bad.Validate())
	for _, f := range []string{"name", "email", "facultyId", "dailyQuota"} {
		if _, ok := fields[f]; !ok {
			t.Errorf("fields = %v; want memuat %q", fields, f)
		}
	}
}

func TestSendMessageRequestValidate(t *testing.T) {
	t.Parallel()
	req := dto.SendMessageRequest{Body: "  halo  "}
	if err := req.Validate(); err != nil || req.Body != "halo" {
		t.Errorf("pesan valid: err=%v body=%q", err, req.Body)
	}
	for _, body := range []string{"   ", strings.Repeat("a", dto.MaxMessageLength+1)} {
		r := dto.SendMessageRequest{Body: body}
		if _, ok := fieldsOf(t, r.Validate())["body"]; !ok {
			t.Errorf("body %d karakter harus ditolak", len(body))
		}
	}
}
