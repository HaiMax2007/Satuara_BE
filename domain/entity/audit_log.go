package entity

import (
	"time"

	"satuara_be/pkg/crypto"
)

// AuditLog adalah cermin tabel audit_logs: catatan akses dan perubahan (PRD N1). Tidak pernah memuat
// isi kasus, hanya aksi + target (mis. kode tiket).
type AuditLog struct {
	ID          string    `gorm:"primaryKey;size:40"`
	ActorUserID string    `gorm:"size:40;not null;index"`
	Role        string    `gorm:"size:16;not null"`
	Action      string    `gorm:"size:200;not null"`
	Target      *string   `gorm:"size:40"`
	Device      string    `gorm:"size:80;not null;default:''"`
	Client      string    `gorm:"size:40;not null;default:''"` // nama API key, mis. "fe-web"
	At          time.Time `gorm:"not null;index"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

// NewAuditLog membuat satu catatan audit. target boleh kosong.
func NewAuditLog(actorUserID, role, device, client, action, target string, at time.Time) *AuditLog {
	log := &AuditLog{
		ID:          crypto.NewID("au"),
		ActorUserID: actorUserID,
		Role:        role,
		Action:      action,
		Device:      device,
		Client:      client,
		At:          at,
	}
	if target != "" {
		log.Target = &target
	}
	return log
}
