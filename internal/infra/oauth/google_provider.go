// Package oauth berisi implementasi contracts.OAuthProvider.
//
// GoogleProvider memakai alur Authorization Code + PKCE (golang.org/x/oauth2) dan memverifikasi ID token
// OpenID Connect dengan go-oidc: tanda tangan (kunci publik Google/JWKS), issuer, audience (client id),
// waktu kedaluwarsa, dan nonce. Email hanya dipercaya dari ID token yang lolos verifikasi.
package oauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
)

const (
	googleIssuer  = "https://accounts.google.com"
	googleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"
	// exchangeTimeout membatasi waktu tukar code & ambil kunci publik Google.
	exchangeTimeout = 15 * time.Second
)

// GoogleProvider login dengan akun Google (termasuk akun Google Workspace UB).
type GoogleProvider struct {
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
	http     *http.Client
}

var _ contracts.OAuthProvider = (*GoogleProvider)(nil)

// NewGoogleProvider membuat provider. Tidak ada panggilan jaringan di sini: endpoint Google ditulis tetap
// dan kunci publik untuk verifikasi ID token diambil (lalu di-cache) saat pertama dibutuhkan.
// clientSecret tidak pernah dicetak.
func NewGoogleProvider(clientID, clientSecret, redirectURL string) *GoogleProvider {
	httpClient := &http.Client{Timeout: exchangeTimeout}
	keyCtx := oidc.ClientContext(context.Background(), httpClient)
	return &GoogleProvider{
		oauth: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     google.Endpoint,
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		verifier: oidc.NewVerifier(googleIssuer, oidc.NewRemoteKeySet(keyCtx, googleJWKSURL), &oidc.Config{ClientID: clientID}),
		http:     httpClient,
	}
}

// AuthURL: code_challenge = S256(verifier). Parameter hd TIDAK dipakai: mahasiswa ada di student.ub.ac.id,
// sedangkan hd hanya cocok dengan satu domain. Penyaringan domain dilakukan AuthService setelah callback.
func (p *GoogleProvider) AuthURL(state, nonce, verifier string) string {
	return p.oauth.AuthCodeURL(state,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	)
}

// googleClaims adalah klaim ID token yang dipakai.
type googleClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
}

func (p *GoogleProvider) Exchange(ctx context.Context, code, verifier, nonce string) (*dto.OAuthIdentity, error) {
	ctx, cancel := context.WithTimeout(ctx, exchangeTimeout)
	defer cancel()
	ctx = context.WithValue(ctx, oauth2.HTTPClient, p.http)

	token, err := p.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("google exchange code: %w", redact(err))
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, errors.New("google exchange code: respons tanpa id_token")
	}
	idToken, err := p.verifier.Verify(oidc.ClientContext(ctx, p.http), rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verify id token: %w", err)
	}
	if idToken.Nonce != nonce {
		return nil, errors.New("verify id token: nonce tidak cocok")
	}
	var claims googleClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("read id token claims: %w", err)
	}
	return &dto.OAuthIdentity{
		Email:         strings.ToLower(strings.TrimSpace(claims.Email)),
		EmailVerified: claims.EmailVerified,
		Name:          claims.Name,
	}, nil
}

// redact membuang isi respons token endpoint dari error (bisa memuat detail permintaan), cukup kodenya.
func redact(err error) error {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) {
		status := 0
		if re.Response != nil {
			status = re.Response.StatusCode
		}
		return fmt.Errorf("token endpoint %d %s", status, re.ErrorCode)
	}
	return err
}
