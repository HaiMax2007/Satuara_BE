package entity

import "time"

// Session adalah cermin tabel sessions: sesi login. Hanya SHA-256 token yang disimpan; tokennya ada di
// cookie httpOnly. Satu perangkat (DeviceID) hanya punya satu sesi aktif.
type Session struct {
	TokenHash string    `gorm:"primaryKey;size:64"`
	UserID    string    `gorm:"size:40;not null;index"`
	DeviceID  string    `gorm:"size:32;not null;index"`
	UserAgent string    `gorm:"size:64;not null;default:''"` // label singkat, mis. "Chrome · Windows"
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"not null"`
}

func (Session) TableName() string {
	return "sessions"
}

// NewSession membuat sesi untuk perangkat deviceID. Label perangkat dipotong 64 karakter.
func NewSession(tokenHash, userID, deviceID, deviceLabel string, expiresAt, now time.Time) *Session {
	label := []rune(deviceLabel)
	if len(label) > 64 {
		label = label[:64]
	}
	return &Session{
		TokenHash: tokenHash,
		UserID:    userID,
		DeviceID:  deviceID,
		UserAgent: string(label),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
}
