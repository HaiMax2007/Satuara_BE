package database

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/helpers/dates"
	"satuara_be/pkg/crypto"
)

// DemoAccounts adalah email akun demo (SIMULASI, fiktif) yang dipakai halaman akun demo.
// Admin demo hanya berperan admin bila masuk lewat halaman akun demo (bukan lewat Google).
var DemoAccounts = struct {
	Student, OtherStudent, Counselor, Admin string
}{
	Student:      "mahasiswa.demo@student.ub.ac.id",
	OtherStudent: "mahasiswa.lain@student.ub.ac.id",
	Counselor:    "dewi.anggraini@ub.ac.id",
	Admin:        "admin.demo@ub.ac.id",
}

// DemoWitnessToken adalah token tautan saksi demo yang bisa dibuka di /saksi/<token> (hanya development).
const DemoWitnessToken = "demo-saksi-sat-0012"

// SeedDemoInput adalah kunci yang dibutuhkan untuk mengenkripsi data demo.
type SeedDemoInput struct {
	Cipher       *crypto.Cipher
	EmailHMACKey []byte
	Now          time.Time
	// WithKnownWitnessToken menambahkan tautan saksi dengan token tetap (DemoWitnessToken). Hanya dev.
	WithKnownWitnessToken bool
}

type demoCounselor struct {
	id, name, facultyID string
	accepting           bool
}

// demoCounselors sama dengan seed() di src/lib/mock/store.ts.
func demoCounselors() []demoCounselor {
	out := []demoCounselor{
		{"k-dewi", "Dewi Anggraini", "filkom", true},
		{"k-bima", "Bima Santoso", "filkom", true},
	}
	names := [][2]string{
		{"Rina Kusuma", "Andi Wijaya"}, {"Maya Lestari", "Fajar Nugroho"}, {"Laras Putri", "Hendra Saputra"},
		{"Nadia Rahma", "Teguh Prasetyo"}, {"Citra Ayu", "Bayu Firmansyah"}, {"Intan Permata", "Rizky Ramadhan"},
		{"Wulan Sari", "Galih Pratama"},
	}
	for i, f := range faculties[1:] {
		out = append(out,
			demoCounselor{"k-" + f[0] + "-1", names[i][0], f[0], true},
			demoCounselor{"k-" + f[0] + "-2", names[i][1], f[0], true})
	}
	// ULTKSP (tingkat universitas). Yoga sedang menjeda penerimaan (di mock: slotsLeftToday 0).
	return append(out,
		demoCounselor{"k-sari", "Sari Wulandari", enums.ULTKSPFacultyID, true},
		demoCounselor{"k-yoga", "Yoga Pratama", enums.ULTKSPFacultyID, false})
}

// SeedDemo mengisi data SIMULASI (konselor, akun demo, kasus contoh, chat, jadwal) sekali saja.
// Semua nama & kasus fiktif; kasus diberi tanda is_simulation.
func SeedDemo(ctx context.Context, db *gorm.DB, in SeedDemoInput) error {
	var n int64
	if err := db.Model(&entity.Counselor{}).Where("id = ?", "k-dewi").Count(&n).Error; err != nil {
		return fmt.Errorf("check demo seed: %w", err)
	}
	if n > 0 {
		return nil // sudah pernah di-seed
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s := &seeder{tx: tx, in: in, now: in.Now}
		return s.run()
	})
	if err != nil {
		return err
	}
	slog.Info("data demo (simulasi) diisi", "konselor", len(demoCounselors()))
	return nil
}

type seeder struct {
	tx  *gorm.DB
	in  SeedDemoInput
	now time.Time
}

func (s *seeder) seal(v string) []byte {
	b, err := s.in.Cipher.EncryptString(v)
	if err != nil {
		panic(err) // hanya terjadi bila crypto/rand rusak
	}
	return b
}

func (s *seeder) create(v any) error { return s.tx.Create(v).Error }

func (s *seeder) run() error {
	created := s.now.AddDate(0, -3, 0)
	for i, dc := range demoCounselors() {
		email := slugEmail(dc.name)
		c := entity.Counselor{
			ID: dc.id, Name: dc.name, Unit: entity.UnitFor(dc.facultyID), FacultyID: dc.facultyID,
			EmailEnc: s.seal(email), EmailHMAC: crypto.HMACHex(s.in.EmailHMACKey, email),
			Status: enums.CounselorAktif, DailyQuota: 5,
			CreatedAt: created.Add(time.Duration(i) * time.Minute), UpdatedAt: created,
		}
		c.ApplyDefaultSettings()
		c.Accepting = dc.accepting
		if dc.id == "k-dewi" {
			c.OfflineLocation = "Ruang Konseling ULKT, Gedung F lantai 2"
		}
		if err := s.create(&c); err != nil {
			return fmt.Errorf("seed counselor %s: %w", dc.id, err)
		}
	}

	student := entity.User{ID: "u_demo_mahasiswa", Role: enums.RoleMahasiswa, Initials: "RA",
		EmailHMAC: crypto.HMACHex(s.in.EmailHMACKey, DemoAccounts.Student), CreatedAt: created, LastLoginAt: created}
	other := entity.User{ID: "u_demo_lain", Role: enums.RoleMahasiswa, Initials: "MS",
		EmailHMAC: crypto.HMACHex(s.in.EmailHMACKey, DemoAccounts.OtherStudent), CreatedAt: created, LastLoginAt: created}
	dewiID := "k-dewi"
	dewi := entity.User{ID: "u_demo_dewi", Role: enums.RoleKonselor, Initials: "DA", CounselorID: &dewiID,
		EmailHMAC: crypto.HMACHex(s.in.EmailHMACKey, DemoAccounts.Counselor), CreatedAt: created, LastLoginAt: created}
	for _, u := range []*entity.User{&student, &other, &dewi} {
		if err := s.create(u); err != nil {
			return fmt.Errorf("seed user %s: %w", u.ID, err)
		}
	}

	if err := s.seedCases(student.ID, other.ID); err != nil {
		return err
	}
	if err := s.seedListening(student.ID); err != nil {
		return err
	}
	if err := s.seedSchedule(); err != nil {
		return err
	}
	return s.seedAudit(dewi.ID)
}

type demoCase struct {
	code, stage, urgency       string
	createdDaysAgo, updatedAgo int // hari
	deadlineIn                 int // hari dari sekarang
	signed                     [3]bool
	ownedByDemoStudent         bool
}

func (s *seeder) seedCases(studentID, otherID string) error {
	list := []demoCase{
		{"SAT-0012", enums.StageDiterima, enums.UrgencyMendesak, 1, 1, 13, [3]bool{true, true, false}, true},
		{"SAT-0011", enums.StageDivalidasi, enums.UrgencyTidakMendesak, 9, 2, 3, [3]bool{true, true, true}, false},
		{"SAT-0009", enums.StageDivalidasi, enums.UrgencyTidakMendesak, 10, 3, 11, [3]bool{true, false, false}, false},
		{"SAT-0008", enums.StageDivalidasi, enums.UrgencyTidakMendesak, 11, 4, 10, [3]bool{true, true, true}, false},
		{"SAT-0005", enums.StageDitindaklanjuti, enums.UrgencyTidakMendesak, 15, 8, 16, [3]bool{true, true, true}, false},
	}
	incident, err := s.in.Cipher.EncryptJSON(entity.Incident{
		Location: "Gedung F, lantai 3",
		Activity: "Rapat kepanitiaan, kegiatan resmi kampus",
		Story: "Saat rapat kepanitiaan, pelapor mengalami perlakuan dari seorang anggota panitia yang membuatnya " +
			"tidak nyaman dan ragu untuk hadir di rapat berikutnya. Pelapor ingin mendapat pendampingan dan " +
			"mengetahui pilihan langkah selanjutnya. (DATA SIMULASI)",
	})
	if err != nil {
		return err
	}
	day := 24 * time.Hour
	for _, dc := range list {
		createdAt := s.now.Add(-time.Duration(dc.createdDaysAgo) * day)
		updatedAt := s.now.Add(-time.Duration(dc.updatedAgo) * day)
		deadline := s.now.Add(time.Duration(dc.deadlineIn) * day)
		owner := otherID
		if dc.ownedByDemoStudent {
			owner = studentID
		}
		convID := "conv-" + strings.ToLower(dc.code)
		c := entity.Case{Code: dc.code, OwnerUserID: owner, CounselorID: "k-dewi", Stage: dc.stage, Urgency: dc.urgency,
			IncidentEnc: incident, Deadline: &deadline, ConversationID: convID, IsSimulation: true,
			CreatedAt: createdAt, UpdatedAt: updatedAt}
		if err := s.create(&c); err != nil {
			return fmt.Errorf("seed case %s: %w", dc.code, err)
		}

		history := []entity.CaseStageEvent{{CaseCode: dc.code, Stage: enums.StageDiterima, At: createdAt}}
		if dc.stage != enums.StageDiterima {
			history = append(history, entity.CaseStageEvent{CaseCode: dc.code, Stage: enums.StageDivalidasi, At: updatedAt})
		}
		if dc.stage == enums.StageDitindaklanjuti {
			history = append(history, entity.CaseStageEvent{CaseCode: dc.code, Stage: enums.StageDitindaklanjuti, At: updatedAt.Add(time.Hour)})
		}
		if err := s.create(&history); err != nil {
			return err
		}

		by := "DA"
		acts := []entity.CaseActivity{{ID: crypto.NewID("act"), CaseCode: dc.code, Label: "Laporan masuk", At: createdAt}}
		if dc.urgency == enums.UrgencyMendesak {
			acts = append(acts, entity.CaseActivity{ID: crypto.NewID("act"), CaseCode: dc.code,
				Label: "Ditandai mendesak oleh pelapor", At: createdAt.Add(3 * time.Minute)})
		}
		acts = append(acts, entity.CaseActivity{ID: crypto.NewID("act"), CaseCode: dc.code,
			Label: "Tahap: " + enums.StageLabel[dc.stage], By: &by, IsStageChange: true, At: updatedAt})
		if err := s.create(&acts); err != nil {
			return err
		}

		for i, name := range []string{"bukti-1.png", "bukti-2.pdf", "bukti-3.jpg"} {
			code := dc.code
			ev := entity.EvidenceFile{ID: crypto.NewID("ev"), CaseCode: &code, Slot: i + 1, FileNameEnc: s.seal(name),
				Size: 120_000, MimeType: map[int]string{0: "image/png", 1: "application/pdf", 2: "image/jpeg"}[i],
				UploadedAt: createdAt} // StorageKey kosong: tidak ada file asli (url null di FE)
			if err := s.create(&ev); err != nil {
				return err
			}
		}

		for i, email := range []string{"a***@contoh.com", "r***@contoh.com", "m***@contoh.com"} {
			token := crypto.NewID("tok")
			if dc.code == "SAT-0012" && i == 2 && s.in.WithKnownWitnessToken {
				token = DemoWitnessToken
			}
			w := entity.Witness{ID: crypto.NewID("wit"), CaseCode: dc.code, Slot: i + 1,
				NameEnc: s.seal("Saksi Simulasi " + string(rune('1'+i))), EmailEnc: s.seal(strings.Replace(email, "***", "saksi", 1)),
				MaskedEmail: email, TokenHash: crypto.SHA256Hex(token), ExpiresAt: s.now.Add(7 * day)}
			if dc.signed[i] {
				at := updatedAt
				w.UsedAt, w.SignedAt = &at, &at
				w.FullNameEnc, w.SignatureEnc = s.seal("Saksi Simulasi"), s.seal("")
			}
			if err := s.create(&w); err != nil {
				return err
			}
		}

		code := dc.code
		if err := s.create(&entity.Conversation{ID: convID, Kind: enums.ConversationTiket, CaseCode: &code,
			StudentUserID: owner, CounselorID: "k-dewi", CreatedAt: createdAt}); err != nil {
			return err
		}
	}

	t := s.now.Add(-day)
	msgs := []struct {
		conv, sender, body string
		at                 time.Time
		read               bool
	}{
		{"conv-sat-0012", enums.SenderKonselor, "Halo, terima kasih sudah menghubungi. Kamu bisa bercerita sesuai kenyamananmu, tidak perlu terburu-buru.", t.Add(10 * time.Minute), true},
		{"conv-sat-0012", enums.SenderPelapor, "Terima kasih, Kak. Aku ingin konseling langsung. Kapan ada jadwal yang kosong?", t.Add(18 * time.Minute), true},
		{"conv-sat-0012", enums.SenderKonselor, "Minggu ini ada slot Rabu pukul 10.00 atau Kamis pukul 13.00. Mana yang lebih nyaman untukmu?", t.Add(29 * time.Minute), true},
		{"conv-sat-0012", enums.SenderPelapor, "Kamis pukul 13.00 bisa. Apakah sesinya bisa daring?", t.Add(33 * time.Minute), false},
		{"conv-sat-0009", enums.SenderPelapor, "Kak, aku sudah menambahkan satu bukti lagi.", t.Add(-2 * day), false},
		{"conv-sat-0009", enums.SenderPelapor, "Apakah ada yang perlu aku siapkan lagi?", t.Add(-2*day + 2*time.Minute), false},
	}
	for _, m := range msgs {
		if err := s.message(m.conv, m.sender, m.body, m.at, m.read); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) seedListening(studentID string) error {
	convID := "conv-listening-demo"
	if err := s.create(&entity.Conversation{ID: convID, Kind: enums.ConversationTanpaLaporan,
		StudentUserID: studentID, CounselorID: "k-sari", CreatedAt: s.now.Add(-3 * time.Hour)}); err != nil {
		return err
	}
	base := s.now.Add(-2 * time.Hour)
	lines := []struct {
		sender, body string
		min          int
	}{
		{enums.SenderKonselor, "Halo, aku Sari dari ULTKSP. Di sini kamu tidak perlu membuat laporan. Kamu boleh bercerita sedikit demi sedikit.", 0},
		{enums.SenderPelapor, "Terima kasih. Aku belum tahu harus mulai dari mana.", 3},
		{enums.SenderKonselor, "Tidak apa-apa. Kamu bisa mulai dari apa yang kamu rasakan hari ini. Aku di sini untuk mendengarkan, tanpa menghakimi.", 5},
		{enums.SenderPelapor, "Hari ini aku cuma ingin ada yang mendengarkan dulu.", 9},
	}
	for _, l := range lines {
		if err := s.message(convID, l.sender, l.body, base.Add(time.Duration(l.min)*time.Minute), true); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) message(conv, sender, body string, at time.Time, read bool) error {
	m := entity.Message{ID: crypto.NewID("msg"), ConversationID: conv, Sender: sender, BodyEnc: s.seal(body), SentAt: at}
	if read {
		m.ReadAt = &at
	}
	if err := s.create(&m); err != nil {
		return err
	}
	return s.tx.Model(&entity.Conversation{}).Where("id = ? AND (last_message_at IS NULL OR last_message_at < ?)", conv, at).
		Update("last_message_at", at).Error
}

func (s *seeder) seedSchedule() error {
	t := s.now.In(dates.WIB)
	wd := dates.ISOWeekday(t)
	monday := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, dates.WIB).AddDate(0, 0, -(wd - 1))
	if wd >= 6 {
		monday = monday.AddDate(0, 0, 7)
	}
	ymd := func(offset int) string { return monday.AddDate(0, 0, offset).Format(dates.YMDLayout) }
	str := func(v string) *string { return &v }
	slots := []entity.ScheduleSlot{
		{SlotID: ymd(0) + "T10:00", Status: enums.SlotTerisi, CaseCode: str("SAT-0009"), Mode: str(enums.ModeLuring), Note: str("Sesi lanjutan")},
		{SlotID: ymd(1) + "T13:00", Status: enums.SlotTerisi, CaseCode: str("SAT-0011"), Mode: str(enums.ModeDaring)},
		{SlotID: ymd(2) + "T14:00", Status: enums.SlotDitutup, Note: str("Rapat unit")},
		{SlotID: ymd(3) + "T13:00", Status: enums.SlotTerisi, CaseCode: str("SAT-0012"), Mode: str(enums.ModeDaring), Note: str("Disepakati lewat chat")},
		{SlotID: ymd(4) + "T09:00", Status: enums.SlotTerisi, CaseCode: str("SAT-0005"), Mode: str(enums.ModeLuring)},
		{SlotID: ymd(-7) + "T10:00", Status: enums.SlotSelesai, CaseCode: str("SAT-0008"), Mode: str(enums.ModeDaring)},
	}
	for i := range slots {
		slots[i].CounselorID = "k-dewi"
		slots[i].Date = slots[i].SlotID[:10]
		slots[i].Time = slots[i].SlotID[11:]
		slots[i].UpdatedAt = s.now
	}
	return s.create(&slots)
}

func (s *seeder) seedAudit(dewiUserID string) error {
	str := func(v string) *string { return &v }
	entries := []entity.AuditLog{
		{Action: "Masuk lewat SSO UB (simulasi)", At: s.now.Add(-27 * time.Hour)},
		{Action: "Mengubah tahap menjadi Divalidasi", Target: str("SAT-0011"), At: s.now.Add(-26 * time.Hour)},
		{Action: "Membuka detail tiket", Target: str("SAT-0012"), At: s.now.Add(-14 * time.Minute)},
	}
	for i := range entries {
		entries[i].ID = crypto.NewID("au")
		entries[i].ActorUserID = dewiUserID
		entries[i].Role = enums.RoleKonselor
		entries[i].Device = "Chrome · Windows · demo00"
		entries[i].Client = "seed"
	}
	return s.create(&entries)
}

// slugEmail: "Dewi Anggraini" → "dewi.anggraini@ub.ac.id" (sama dengan FE).
func slugEmail(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || r == ' ' {
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), ".") + "@ub.ac.id"
}
