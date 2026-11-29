// Package dto berisi bentuk JSON request/response. Nama & tipe field SAMA PERSIS dengan
// Frontend-SATUARA/src/lib/api/types.ts (kontrak FE ⇄ BE). Fungsi NewX mengubah entity menjadi DTO.
package dto

import (
	"time"

	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
)

// Device adalah perangkat pemanggil, diisi middleware APIKey + Device (tersedia juga sebelum login).
type Device struct {
	ID     string // device key (lihat pkg/device)
	Label  string // mis. "Chrome · Windows · a1B2c3"
	IP     string
	Client string // nama API key, mis. "fe-web"
}

// Actor adalah pengguna yang sudah login di perangkat tertentu, diisi middleware Protected.
type Actor struct {
	UserID      string
	Role        string
	Initials    string
	CounselorID string // terisi hanya untuk peran konselor
	SessionHash string // SHA-256 token sesi saat ini
	Device      Device
}

// IsCounselor bernilai true untuk peran konselor yang terikat ke data konselor.
func (a Actor) IsCounselor() bool { return a.Role == enums.RoleKonselor && a.CounselorID != "" }

// IsStudent bernilai true untuk peran mahasiswa.
func (a Actor) IsStudent() bool { return a.Role == enums.RoleMahasiswa }

// NewAuditLog membuat catatan audit atas nama pengguna ini (perangkat & klien ikut dicatat).
func (a Actor) NewAuditLog(action, target string, at time.Time) *entity.AuditLog {
	return entity.NewAuditLog(a.UserID, a.Role, a.Device.Label, a.Device.Client, action, target, at)
}

// LoginRequest adalah isian halaman SSO (simulasi). Name hanya dipakai untuk inisial, tidak disimpan.
type LoginRequest struct {
	Email  string
	Name   string
	Device Device
}

// LoginResult berisi token sesi (untuk cookie) dan peran pengguna (menentukan halaman tujuan).
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	Role      string
}

// SessionUser adalah pengguna yang sedang login (GET /auth/me).
type SessionUser struct {
	ID        string     `json:"id"`
	Role      string     `json:"role"`
	Initials  string     `json:"initials"`
	Counselor *Counselor `json:"counselor,omitempty"`
}
