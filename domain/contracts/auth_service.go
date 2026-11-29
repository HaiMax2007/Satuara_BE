package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// AuthService berisi aturan login (Google OAuth + akun demo) & sesi. Implementasinya ada di
// internal/app/auth (service.go, oauth.go).
type AuthService interface {
	// BeginOAuth menyiapkan login Google untuk perangkat dev: membuat state, nonce, dan PKCE verifier acak,
	// lalu mengembalikan alamat halaman Google + cookie flow terenkripsi. next = halaman FE setelah login.
	BeginOAuth(next string, dev dto.Device) (*dto.OAuthStart, error)
	// CompleteOAuth memeriksa cookie flow (state, perangkat, kedaluwarsa), menukar code ke Google,
	// memeriksa email_verified & domain email, lalu membuat sesi BARU untuk perangkat ini.
	// Error berupa errx dengan Code yang dikirim ke FE lewat /login?error=<code>.
	CompleteOAuth(ctx context.Context, cb dto.OAuthCallback) (*dto.LoginResult, error)

	// DemoEnabled bernilai true bila halaman akun demo dinyalakan (AUTH_DEMO_LOGIN).
	DemoEnabled() bool
	// DemoLogin masuk tanpa Google, untuk demo & pengujian. Di production hanya akun demo (preset) yang
	// diterima; email bebas hanya di development.
	DemoLogin(ctx context.Context, req dto.LoginRequest) (*dto.LoginResult, error)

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
