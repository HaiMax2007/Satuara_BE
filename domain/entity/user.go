package entity

import (
	"strings"
	"time"
	"unicode"

	"satuara_be/domain/enums"
	"satuara_be/pkg/crypto"
)

// User adalah cermin tabel users: akun login. Email hanya disimpan sebagai HMAC; nama tidak disimpan,
// hanya inisial.
type User struct {
	ID          string  `gorm:"primaryKey;size:40"`
	Role        string  `gorm:"size:16;not null"`
	EmailHMAC   string  `gorm:"size:64;not null;uniqueIndex"`
	Initials    string  `gorm:"size:4;not null"`
	CounselorID *string `gorm:"size:40;index"` // terisi hanya untuk peran konselor
	CreatedAt   time.Time
	LastLoginAt time.Time
}

func (User) TableName() string {
	return "users"
}

// NewUser membuat akun baru (login pertama). Peran & inisial diisi lewat ApplyLogin.
func NewUser(emailHMAC string, now time.Time) *User {
	return &User{ID: crypto.NewID("u"), EmailHMAC: emailHMAC, CreatedAt: now}
}

// ApplyLogin memperbarui peran, konselor terkait, inisial, dan waktu login terakhir.
func (u *User) ApplyLogin(role, counselorID, initials string, now time.Time) {
	u.Role = role
	u.CounselorID = nil
	if counselorID != "" {
		u.CounselorID = &counselorID
	}
	u.Initials = initials
	u.LastLoginAt = now
}

// IsCounselor bernilai true untuk akun konselor yang terikat ke data konselor.
func (u *User) IsCounselor() bool {
	return u.Role == enums.RoleKonselor && u.CounselorID != nil
}

// Initials: dua huruf pertama dari nama (kata pertama & kedua). Tanpa nama, diambil dari email
// ("rina.ayu@..." → "RA"). Hanya inisial yang disimpan; nama lengkap tidak.
func Initials(name, email string) string {
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) })
	if len(words) == 0 {
		local, _, _ := strings.Cut(email, "@")
		words = strings.FieldsFunc(local, func(r rune) bool { return !unicode.IsLetter(r) })
	}
	var b strings.Builder
	for _, w := range words {
		if b.Len() >= 2 {
			break
		}
		b.WriteRune(unicode.ToUpper([]rune(w)[0]))
	}
	if b.Len() == 0 {
		return "MH"
	}
	return b.String()
}
