package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// AuthService berisi aturan login & sesi. Implementasinya ada di internal/app/auth/service.go.
type AuthService interface {
	// Login menentukan peran dari email, membuat/memperbarui akun, lalu membuat sesi BARU untuk perangkat
	// pemanggil. Sesi lama di perangkat yang sama dihapus (satu perangkat = satu sesi aktif).
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResult, error)
	// Me membentuk pengguna yang sedang login (konselor: beserta data konselornya).
	Me(ctx context.Context, a dto.Actor) (*dto.SessionUser, error)
	// Logout menghapus sesi milik token (bila ada).
	Logout(ctx context.Context, token string) error
	// RevokeOthers menghapus semua sesi pengguna di perangkat lain; perangkat ini tetap login.
	RevokeOthers(ctx context.Context, a dto.Actor) error
	// CleanupExpired menghapus sesi kedaluwarsa (dipanggil berkala).
	CleanupExpired(ctx context.Context) error

	SessionResolver
}

// SessionResolver memeriksa token sesi + perangkat. Dipakai middlewares.Protected, jadi dibuat interface
// kecil sendiri: middleware cukup bergantung pada kemampuan ini saja.
type SessionResolver interface {
	// Resolve mengembalikan pengguna login. Sesi hanya sah di perangkat tempat login: cookie sesi yang
	// disalin ke perangkat lain ditolak (errx.ErrUnauthorized).
	Resolve(ctx context.Context, token string, dev dto.Device) (*dto.Actor, error)
}
