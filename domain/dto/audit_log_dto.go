package dto

import (
	"time"

	"satuara_be/domain/entity"
)

// AuditEntry adalah satu baris log akses (GET /counselor/audit-log).
type AuditEntry struct {
	ID     string    `json:"id"`
	Action string    `json:"action"`
	Target *string   `json:"target"`
	At     time.Time `json:"at"`
	Device *string   `json:"device"`
}

// NewAuditEntry mengubah entity.AuditLog menjadi AuditEntry (perangkat kosong → null).
func NewAuditEntry(e *entity.AuditLog) AuditEntry {
	out := AuditEntry{ID: e.ID, Action: e.Action, Target: e.Target, At: e.At}
	if e.Device != "" {
		dev := e.Device
		out.Device = &dev
	}
	return out
}
