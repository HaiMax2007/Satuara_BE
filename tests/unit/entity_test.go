package unit

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/internal/app/auth"
)

func TestSlotTimes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name              string
		start, end, quota int
		want              []string
	}{
		{"default lewati 12", 9, 16, 5, []string{"09:00", "10:00", "11:00", "13:00", "14:00"}},
		{"kuota besar dibatasi jam", 9, 12, 8, []string{"09:00", "10:00", "11:00"}},
		{"mulai jam 12", 12, 15, 5, []string{"13:00", "14:00"}},
		{"kuota 1", 8, 17, 1, []string{"08:00"}},
		{"rentang kosong", 10, 10, 5, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := entity.SlotTimes(tt.start, tt.end, tt.quota); !slices.Equal(got, tt.want) {
				t.Errorf("SlotTimes(%d,%d,%d) = %v; want %v", tt.start, tt.end, tt.quota, got, tt.want)
			}
		})
	}
}

func TestCounselorSlotsLeft(t *testing.T) {
	t.Parallel()
	tests := []struct {
		accepting   bool
		quota, busy int
		want        int
	}{
		{true, 5, 0, 5}, {true, 5, 3, 2}, {true, 5, 7, 0}, {false, 5, 0, 0},
	}
	for _, tt := range tests {
		c := entity.Counselor{Accepting: tt.accepting, DailyQuota: tt.quota}
		if got := c.SlotsLeft(tt.busy); got != tt.want {
			t.Errorf("SlotsLeft(accepting=%v, quota=%d, busy=%d) = %d; want %d", tt.accepting, tt.quota, tt.busy, got, tt.want)
		}
	}
}

func TestCounselorServesFaculty(t *testing.T) {
	t.Parallel()
	filkom, ft := "filkom", "ft"
	tests := []struct {
		name      string
		counselor string
		faculty   *string
		want      bool
	}{
		{"fakultas sama", "filkom", &filkom, true},
		{"fakultas lain", "filkom", &ft, false},
		{"ULTKSP melayani semua", enums.ULTKSPFacultyID, &ft, true},
		{"fakultas belum dipilih", "filkom", nil, true},
	}
	for _, tt := range tests {
		c := entity.Counselor{FacultyID: tt.counselor}
		if got := c.ServesFaculty(tt.faculty); got != tt.want {
			t.Errorf("%s: ServesFaculty = %v; want %v", tt.name, got, tt.want)
		}
	}
}

func TestNewCounselorDefaults(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	c := entity.NewCounselor("k-x", "Sari Wulandari", enums.ULTKSPFacultyID, nil, "hmac", enums.CounselorDiundang, 3, now)
	if c.Unit != "ULTKSP" || c.DailyQuota != 3 || !c.Accepting || len(c.WorkDays) != 5 || c.StartHour != 9 || c.EndHour != 16 {
		t.Errorf("NewCounselor = %+v; want unit ULTKSP, kuota 3 tetap, accepting, Senin–Jumat 09–16", c)
	}
	if !strings.Contains(c.Greeting, "aku Sari dari ULTKSP") {
		t.Errorf("Greeting = %q; want memuat nama depan & unit", c.Greeting)
	}
	c.Greeting = "  "
	if c.GreetingText() != entity.DefaultGreeting(c.Name, c.Unit) {
		t.Error("GreetingText dengan sapaan kosong harus memakai sapaan bawaan")
	}
}

func TestCaseNearDeadline(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }
	tests := []struct {
		name     string
		stage    string
		deadline *time.Time
		want     bool
	}{
		{"tepat 5 hari", enums.StageDiterima, at(5 * 24 * time.Hour), true},
		{"6 hari", enums.StageDiterima, at(6 * 24 * time.Hour), false},
		{"sudah lewat", enums.StageDivalidasi, at(-time.Hour), true},
		{"selesai tidak dihitung", enums.StageSelesai, at(time.Hour), false},
		{"tanpa batas waktu", enums.StageDiterima, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := entity.Case{Stage: tt.stage, Deadline: tt.deadline}
			if got := c.NearDeadline(now); got != tt.want {
				t.Errorf("NearDeadline = %v; want %v", got, tt.want)
			}
		})
	}
}

func TestCaseChangeStage(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	c := entity.Case{Stage: enums.StageDiterima}
	if c.ChangeStage(enums.StageDiterima, now) {
		t.Error("ChangeStage ke tahap yang sama harus false")
	}
	if !c.ChangeStage(enums.StageDivalidasi, now) || c.Stage != enums.StageDivalidasi || !c.UpdatedAt.Equal(now) {
		t.Errorf("ChangeStage = %+v; want tahap divalidasi & UpdatedAt diperbarui", c)
	}
}

func TestCompareTickets(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	d := func(days int) *time.Time { v := base.AddDate(0, 0, days); return &v }
	list := []entity.Case{
		{Code: "selesai-mendesak", Urgency: enums.UrgencyMendesak, Stage: enums.StageSelesai, Deadline: d(1)},
		{Code: "biasa-jauh", Deadline: d(10)},
		{Code: "mendesak", Urgency: enums.UrgencyMendesak, Deadline: d(9)},
		{Code: "biasa-dekat", Deadline: d(2)},
		{Code: "tanpa-deadline"},
	}
	slices.SortStableFunc(list, func(a, b entity.Case) int { return entity.CompareTickets(&a, &b) })
	var got []string
	for _, c := range list {
		got = append(got, c.Code)
	}
	want := []string{"mendesak", "biasa-dekat", "biasa-jauh", "tanpa-deadline", "selesai-mendesak"}
	if !slices.Equal(got, want) {
		t.Errorf("urutan tiket = %v; want %v", got, want)
	}
}

func TestFilledSlots(t *testing.T) {
	t.Parallel()
	ev := func(slots ...int) []entity.EvidenceFile {
		var out []entity.EvidenceFile
		for _, s := range slots {
			out = append(out, entity.EvidenceFile{Slot: s})
		}
		return out
	}
	tests := []struct {
		name  string
		files []entity.EvidenceFile
		want  bool
	}{
		{"lengkap", ev(1, 2, 3), true},
		{"urutan bebas", ev(3, 1, 2), true},
		{"kurang", ev(1, 2), false},
		{"slot ganda", ev(1, 1, 3), false},
		{"slot di luar 1-3", ev(1, 2, 4), false},
	}
	for _, tt := range tests {
		if got := entity.FilledSlots(tt.files, enums.RequiredEvidence); got != tt.want {
			t.Errorf("%s: FilledSlots = %v; want %v", tt.name, got, tt.want)
		}
	}
}

func TestSafeNextPath(t *testing.T) {
	t.Parallel()
	tests := []struct{ in, want string }{
		{"/beranda", "/beranda"},
		{"/kasus/SAT-0012?tab=chat", "/kasus/SAT-0012?tab=chat"},
		{"", "/beranda"},
		{"//evil.com", "/beranda"},
		{"https://evil.com", "/beranda"},
		{"/\\evil.com", "/beranda"},
		{"beranda", "/beranda"},
		{"/a\r\nSet-Cookie: x", "/beranda"},
	}
	for _, tt := range tests {
		if got := auth.SafeNextPath(tt.in, "/beranda"); got != tt.want {
			t.Errorf("SafeNextPath(%q) = %q; want %q", tt.in, got, tt.want)
		}
	}
}

func TestValidSignature(t *testing.T) {
	t.Parallel()
	png := "\x89PNG\r\n\x1a\n" + "isi"
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"png valid", "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte(png)), true},
		{"bukan png", "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("GIF89a")), false},
		{"tipe lain", "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte(png)), false},
		{"base64 rusak", "data:image/png;base64,@@@", false},
		{"kosong", "", false},
		{"terlalu besar", "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte(png+strings.Repeat("a", entity.MaxSignatureBytes))), false},
	}
	for _, tt := range tests {
		if got := entity.ValidSignature(tt.in); got != tt.want {
			t.Errorf("%s: ValidSignature = %v; want %v", tt.name, got, tt.want)
		}
	}
}

func TestSmallEntityHelpers(t *testing.T) {
	t.Parallel()
	checks := []struct{ name, got, want string }{
		{"MaskEmail", entity.MaskEmail("andi@contoh.com"), "a***@contoh.com"},
		{"MaskEmail rusak", entity.MaskEmail("bukan-email"), "***"},
		{"Initials nama", entity.Initials("Rina Ayu Lestari", ""), "RA"},
		{"Initials email", entity.Initials("", "budi.santoso@student.ub.ac.id"), "BS"},
		{"Initials kosong", entity.Initials("", "@x"), "MH"},
		{"UnitFor ULTKSP", entity.UnitFor("*"), "ULTKSP"},
		{"UnitFor fakultas", entity.UnitFor("filkom"), "ULKT FILKOM"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q; want %q", c.name, c.got, c.want)
		}
	}
}

func TestWitnessLinkStatus(t *testing.T) {
	t.Parallel()
	now := time.Now()
	used := now.Add(-time.Hour)
	tests := []struct {
		name string
		w    entity.Witness
		want string
	}{
		{"aktif", entity.Witness{ExpiresAt: now.Add(time.Hour)}, enums.WitnessLinkAktif},
		{"kedaluwarsa", entity.Witness{ExpiresAt: now.Add(-time.Second)}, enums.WitnessLinkKedaluwarsa},
		{"terpakai mengalahkan kedaluwarsa", entity.Witness{ExpiresAt: now.Add(-time.Hour), UsedAt: &used}, enums.WitnessLinkTerpakai},
	}
	for _, tt := range tests {
		if got := tt.w.LinkStatus(now); got != tt.want {
			t.Errorf("%s: status = %q; want %q", tt.name, got, tt.want)
		}
	}
}

func TestWitnessSign(t *testing.T) {
	t.Parallel()
	now := time.Now()
	w := entity.Witness{ExpiresAt: now.Add(time.Hour)}
	w.Sign([]byte("nama"), []byte("ttd"), true, now)
	if !w.IsSigned() || w.LinkStatus(now) != enums.WitnessLinkTerpakai || !w.ConsentToContact {
		t.Errorf("setelah Sign: signed=%v status=%q consent=%v; want signed, terpakai, consent",
			w.IsSigned(), w.LinkStatus(now), w.ConsentToContact)
	}
	if n := entity.CountSigned([]entity.Witness{w, {}}); n != 1 {
		t.Errorf("CountSigned = %d; want 1", n)
	}
}
