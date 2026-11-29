package auth

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"time"

	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
)

// FlowTTL adalah batas waktu dari klik "Masuk dengan Google" sampai kembali ke callback.
const FlowTTL = 10 * time.Minute

// oauthFlow adalah isi cookie flow (terenkripsi AES-GCM, jadi tidak bisa dibaca atau diubah klien).
//   - State: anti-CSRF, harus sama dengan ?state= di callback
//   - Nonce: harus sama dengan klaim nonce di ID token (anti-replay)
//   - Verifier: PKCE; hanya SHA-256-nya yang dikirim ke Google saat login
//   - DeviceID: callback harus datang dari perangkat yang sama (cegah login-CSRF lintas perangkat)
type oauthFlow struct {
	State     string    `json:"s"`
	Nonce     string    `json:"n"`
	Verifier  string    `json:"v"`
	Next      string    `json:"x"`
	DeviceID  string    `json:"d"`
	ExpiresAt time.Time `json:"e"`
}

// BeginOAuth: state, nonce, dan verifier = 32 byte acak (base64url 43 karakter, sesuai syarat PKCE).
func (s *authService) BeginOAuth(next string, dev dto.Device) (*dto.OAuthStart, error) {
	if s.OAuth == nil {
		return nil, errx.ErrOAuthUnavailable
	}
	if dev.ID == "" {
		return nil, errx.ErrOAuthSessionExpired
	}
	var secrets [3]string
	for i := range secrets {
		v, err := crypto.RandomToken(32)
		if err != nil {
			return nil, fmt.Errorf("oauth random: %w", err)
		}
		secrets[i] = v
	}
	flow := oauthFlow{
		State: secrets[0], Nonce: secrets[1], Verifier: secrets[2],
		Next: SafeNextPath(next, DefaultNext), DeviceID: dev.ID, ExpiresAt: s.Now().Add(FlowTTL),
	}
	cookie, err := s.encodeFlow(flow)
	if err != nil {
		return nil, err
	}
	return &dto.OAuthStart{AuthURL: s.OAuth.AuthURL(flow.State, flow.Nonce, flow.Verifier), FlowCookie: cookie}, nil
}

// CompleteOAuth: urutan cek: penolakan dari Google → cookie flow (ada, utuh, belum kedaluwarsa, perangkat
// sama, state cocok) → tukar code & verifikasi ID token → email_verified → domain & peran → sesi.
func (s *authService) CompleteOAuth(ctx context.Context, cb dto.OAuthCallback) (*dto.LoginResult, error) {
	switch {
	case cb.ProviderError == "access_denied":
		return nil, errx.ErrOAuthDenied
	case cb.ProviderError != "":
		return nil, errx.ErrOAuthFailed
	}

	flow, err := s.decodeFlow(cb.FlowCookie)
	if err != nil {
		return nil, errx.ErrOAuthSessionExpired
	}
	if !s.Now().Before(flow.ExpiresAt) || cb.Device.ID == "" || cb.Device.ID != flow.DeviceID ||
		cb.State == "" || subtle.ConstantTimeCompare([]byte(cb.State), []byte(flow.State)) != 1 {
		return nil, errx.ErrOAuthSessionExpired
	}
	if s.OAuth == nil {
		return nil, errx.ErrOAuthUnavailable
	}
	if cb.Code == "" {
		return nil, errx.ErrOAuthFailed
	}

	identity, err := s.OAuth.Exchange(ctx, cb.Code, flow.Verifier, flow.Nonce)
	if err != nil {
		return nil, fmt.Errorf("oauth exchange: %w", err) // handler mencatat di log, FE menerima oauth_failed
	}
	if !identity.EmailVerified {
		return nil, errx.ErrEmailNotVerified
	}
	return s.createSession(ctx, loginInput{
		email: identity.Email, name: identity.Name, next: flow.Next, device: cb.Device,
		audit: "Masuk dengan Google",
	})
}

func (s *authService) encodeFlow(f oauthFlow) (string, error) {
	enc, err := s.Cipher.EncryptJSON(f)
	if err != nil {
		return "", fmt.Errorf("encrypt oauth flow: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(enc), nil
}

// decodeFlow gagal bila cookie kosong, bukan base64, atau diubah (GCM menolak data yang diubah).
func (s *authService) decodeFlow(raw string) (oauthFlow, error) {
	var f oauthFlow
	if raw == "" {
		return f, errx.ErrOAuthSessionExpired
	}
	enc, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return f, err
	}
	err = s.Cipher.DecryptJSON(enc, &f)
	return f, err
}
