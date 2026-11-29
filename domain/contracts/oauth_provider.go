package contracts

import (
	"context"

	"satuara_be/domain/dto"
)

// OAuthProvider adalah "janji" penyedia login OAuth 2.0 / OpenID Connect (saat ini Google).
// Implementasinya ada di internal/infra/oauth/google_provider.go; integration test memakai provider palsu.
type OAuthProvider interface {
	// AuthURL membuat alamat halaman login penyedia. state (anti-CSRF), nonce (anti-replay ID token), dan
	// PKCE verifier dibuat AuthService dan disimpan di cookie flow; hanya code_challenge (SHA-256 dari
	// verifier) yang ikut di URL.
	AuthURL(state, nonce, verifier string) string
	// Exchange menukar code + verifier menjadi token, lalu MEMVERIFIKASI ID token (tanda tangan, issuer,
	// audience, kedaluwarsa, nonce) sebelum mengembalikan identitasnya.
	Exchange(ctx context.Context, code, verifier, nonce string) (*dto.OAuthIdentity, error)
}
