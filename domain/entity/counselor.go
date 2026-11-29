package entity

import (
	"fmt"
	"strings"
	"time"

	"satuara_be/domain/enums"
)

// Counselor adalah cermin tabel counselors: konselor ULKT (per fakultas) atau ULTKSP (FacultyID "*").
// Nama konselor tidak rahasia (ditampilkan ke pelapor); email konselor dienkripsi.
type Counselor struct {
	ID        string `gorm:"primaryKey;size:40"`
	Name      string `gorm:"size:120;not null"`
	Unit      string `gorm:"size:64;not null"`
	FacultyID string `gorm:"size:32;not null;index"`
	EmailEnc  []byte `gorm:"not null"`
	EmailHMAC string `gorm:"size:64;not null;uniqueIndex"`
	Status    string `gorm:"size:16;not null;index"`

	// Sengaja TANPA tag default: GORM melewati nilai nol (false/0) saat Create bila ada default, sehingga
	// konselor yang dibuat dalam keadaan "jeda" (Accepting=false) akan tersimpan true. Nilai awal diisi
	// ApplyDefaultSettings.
	Accepting       bool     `gorm:"not null"`
	DailyQuota      int      `gorm:"not null"`
	WorkDays        []int    `gorm:"type:jsonb;serializer:json;not null"`
	StartHour       int      `gorm:"not null"`
	EndHour         int      `gorm:"not null"`
	Modes           []string `gorm:"type:jsonb;serializer:json;not null"`
	OfflineLocation string   `gorm:"size:200;not null"`
	Greeting        string   `gorm:"type:text;not null"`

	NotifyNewReport   bool `gorm:"not null"`
	NotifyUrgent      bool `gorm:"not null"`
	NotifyNewMessage  bool `gorm:"not null"`
	NotifyDailyDigest bool `gorm:"not null"`

	CreatedAt time.Time `gorm:"not null;index"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (Counselor) TableName() string {
	return "counselors"
}

// NewCounselor membuat konselor dengan pengaturan awal (sama dengan DEFAULT_SETTINGS di FE).
func NewCounselor(id, name, facultyID string, emailEnc []byte, emailHMAC, status string, dailyQuota int, now time.Time) *Counselor {
	c := &Counselor{
		ID:         id,
		Name:       name,
		Unit:       UnitFor(facultyID),
		FacultyID:  facultyID,
		EmailEnc:   emailEnc,
		EmailHMAC:  emailHMAC,
		Status:     status,
		DailyQuota: dailyQuota,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	c.ApplyDefaultSettings()
	return c
}

// UnitFor: "*" → "ULTKSP", selain itu "ULKT " + huruf besar facultyID.
func UnitFor(facultyID string) string {
	if facultyID == enums.ULTKSPFacultyID {
		return "ULTKSP"
	}
	return "ULKT " + strings.ToUpper(facultyID)
}

// DefaultGreeting adalah sapaan pembuka chat tiket untuk konselor baru.
func DefaultGreeting(name, unit string) string {
	return fmt.Sprintf("Halo, aku %s dari %s. Terima kasih sudah mempercayakan ceritamu. "+
		"Kamu bisa bercerita sesuai kenyamananmu, tidak perlu terburu-buru.", firstName(name), unit)
}

// ApplyDefaultSettings mengisi pengaturan awal konselor. DailyQuota yang sudah diisi tidak diubah.
func (c *Counselor) ApplyDefaultSettings() {
	c.Accepting = true
	if c.DailyQuota == 0 {
		c.DailyQuota = 5
	}
	c.WorkDays = []int{1, 2, 3, 4, 5}
	c.StartHour = 9
	c.EndHour = 16
	c.Modes = []string{enums.ModeDaring, enums.ModeLuring}
	if c.IsULTKSP() {
		c.OfflineLocation = "Ruang Konseling ULTKSP, Gedung Rektorat"
	} else {
		c.OfflineLocation = "Ruang Konseling " + c.Unit
	}
	c.Greeting = DefaultGreeting(c.Name, c.Unit)
	c.NotifyNewReport = true
	c.NotifyUrgent = true
	c.NotifyNewMessage = true
	c.NotifyDailyDigest = false
}

// IsActive bernilai true bila konselor bisa dipilih pelapor.
func (c *Counselor) IsActive() bool {
	return c.Status == enums.CounselorAktif
}

// IsULTKSP bernilai true untuk konselor tingkat universitas.
func (c *Counselor) IsULTKSP() bool {
	return c.FacultyID == enums.ULTKSPFacultyID
}

// ServesFaculty: konselor ULTKSP melayani semua fakultas; konselor ULKT hanya fakultasnya.
// facultyID nil (belum dipilih) dianggap cocok.
func (c *Counselor) ServesFaculty(facultyID *string) bool {
	return c.IsULTKSP() || facultyID == nil || c.FacultyID == *facultyID
}

// SlotsLeft: sisa kuota hari ini = kuota − slot terpakai, atau 0 bila konselor menjeda penerimaan.
func (c *Counselor) SlotsLeft(busyToday int) int {
	if !c.Accepting {
		return 0
	}
	return max(0, c.DailyQuota-busyToday)
}

// SlotTimes adalah jam slot harian konselor sesuai pengaturannya.
func (c *Counselor) SlotTimes() []string {
	return SlotTimes(c.StartHour, c.EndHour, c.DailyQuota)
}

// GreetingText adalah sapaan pembuka chat tiket (sapaan bawaan bila konselor mengosongkannya).
func (c *Counselor) GreetingText() string {
	if g := strings.TrimSpace(c.Greeting); g != "" {
		return g
	}
	return DefaultGreeting(c.Name, c.Unit)
}

// FirstName adalah kata pertama nama konselor, mis. "Sari" dari "Sari Wulandari".
func (c *Counselor) FirstName() string {
	return firstName(c.Name)
}

func firstName(name string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")
	return first
}
