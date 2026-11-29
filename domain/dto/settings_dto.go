package dto

import (
	"slices"
	"strings"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/pkg/validator"
)

// NotifySettings adalah preferensi notifikasi.
type NotifySettings struct {
	NewReport   bool `json:"newReport"`
	Urgent      bool `json:"urgent"`
	NewMessage  bool `json:"newMessage"`
	DailyDigest bool `json:"dailyDigest"`
}

// CounselorSettings adalah pengaturan konselor (GET & PUT /counselor/settings).
type CounselorSettings struct {
	Accepting       bool           `json:"accepting"`
	DailyQuota      int            `json:"dailyQuota"`
	WorkDays        []int          `json:"workDays"`
	StartHour       int            `json:"startHour"`
	EndHour         int            `json:"endHour"`
	Modes           []string       `json:"modes"`
	OfflineLocation string         `json:"offlineLocation"`
	Greeting        string         `json:"greeting"`
	Notify          NotifySettings `json:"notify"`
}

// NewCounselorSettings mengambil pengaturan dari entity.Counselor. Array tidak pernah nil.
func NewCounselorSettings(c *entity.Counselor) CounselorSettings {
	workDays := c.WorkDays
	if workDays == nil {
		workDays = []int{}
	}
	modes := c.Modes
	if modes == nil {
		modes = []string{}
	}
	return CounselorSettings{
		Accepting: c.Accepting, DailyQuota: c.DailyQuota, WorkDays: workDays, StartHour: c.StartHour,
		EndHour: c.EndHour, Modes: modes, OfflineLocation: c.OfflineLocation, Greeting: c.Greeting,
		Notify: NotifySettings{NewReport: c.NotifyNewReport, Urgent: c.NotifyUrgent,
			NewMessage: c.NotifyNewMessage, DailyDigest: c.NotifyDailyDigest},
	}
}

// Validate merapikan isian (hari & mode unik + urut), lalu memeriksa: kuota 1–8, 0 ≤ jam mulai <
// jam selesai ≤ 24, hari ⊂ 1..5 (min. 1), mode ⊂ {daring, luring} (min. 1), lokasi ≤ 200, sapaan ≤ 1000.
func (s *CounselorSettings) Validate() error {
	s.OfflineLocation = validator.CollapseSpaces(s.OfflineLocation)
	s.Greeting = strings.TrimSpace(s.Greeting)
	s.WorkDays = uniqueSorted(s.WorkDays)
	s.Modes = uniqueSorted(s.Modes)

	v := validator.New()
	v.Check(s.DailyQuota >= enums.QuotaMin && s.DailyQuota <= enums.QuotaMax, "dailyQuota", "Kuota harian harus antara 1 dan 8 sesi.")
	v.Check(s.StartHour >= 0 && s.StartHour <= 23, "startHour", "Jam mulai harus 0–23.")
	v.Check(s.EndHour >= 1 && s.EndHour <= 24, "endHour", "Jam selesai harus 1–24.")
	v.Check(s.EndHour > s.StartHour, "endHour", "Jam selesai harus setelah jam mulai.")
	v.Check(len(s.WorkDays) > 0, "workDays", "Pilih minimal satu hari layanan.")
	for _, d := range s.WorkDays {
		v.Check(d >= 1 && d <= 5, "workDays", "Hari layanan hanya Senin (1) sampai Jumat (5).")
	}
	v.Check(len(s.Modes) > 0, "modes", "Pilih minimal satu mode sesi.")
	for _, m := range s.Modes {
		v.Check(enums.IsMode(m), "modes", "Mode sesi hanya daring atau luring.")
	}
	v.Check(validator.Len(s.OfflineLocation) <= 200, "offlineLocation", "Lokasi maksimal 200 karakter.")
	v.Check(validator.Len(s.Greeting) <= 1000, "greeting", "Sapaan maksimal 1000 karakter.")
	return v.Err()
}

// ApplyTo menyalin pengaturan ke entity.Counselor (sudah divalidasi).
func (s *CounselorSettings) ApplyTo(c *entity.Counselor) {
	c.Accepting, c.DailyQuota, c.WorkDays = s.Accepting, s.DailyQuota, s.WorkDays
	c.StartHour, c.EndHour, c.Modes = s.StartHour, s.EndHour, s.Modes
	c.OfflineLocation, c.Greeting = s.OfflineLocation, s.Greeting
	c.NotifyNewReport, c.NotifyUrgent = s.Notify.NewReport, s.Notify.Urgent
	c.NotifyNewMessage, c.NotifyDailyDigest = s.Notify.NewMessage, s.Notify.DailyDigest
}

func uniqueSorted[T int | string](in []T) []T {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}
