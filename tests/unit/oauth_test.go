package unit

import (
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"

	"satuara_be/internal/infra/oauth"
)

// AuthURL Google dibentuk tanpa panggilan jaringan; test ini memastikan parameter keamanannya lengkap.
func TestGoogleAuthURL(t *testing.T) {
	t.Parallel()
	p := oauth.NewGoogleProvider("client-id.apps.googleusercontent.com", "rahasia-jangan-bocor",
		"http://localhost:3000/api/v1/auth/oauth/callback")
	verifier := strings.Repeat("v", 43)
	raw := p.AuthURL("state-123", "nonce-456", verifier)

	u, err := url.Parse(raw)
	if err != nil || u.Host != "accounts.google.com" {
		t.Fatalf("AuthURL = %q; want halaman accounts.google.com", raw)
	}
	sum := sha256.Sum256([]byte(verifier))
	q := u.Query()
	want := map[string]string{
		"client_id":             "client-id.apps.googleusercontent.com",
		"redirect_uri":          "http://localhost:3000/api/v1/auth/oauth/callback",
		"response_type":         "code",
		"scope":                 "openid email profile",
		"state":                 "state-123",
		"nonce":                 "nonce-456",
		"code_challenge_method": "S256",
		"code_challenge":        base64.RawURLEncoding.EncodeToString(sum[:]),
		"prompt":                "select_account",
	}
	for k, v := range want {
		if q.Get(k) != v {
			t.Errorf("%s = %q; want %q", k, q.Get(k), v)
		}
	}
	if q.Has("hd") {
		t.Error("parameter hd tidak boleh dipakai (mahasiswa memakai student.ub.ac.id)")
	}
	if strings.Contains(raw, "rahasia") || strings.Contains(raw, verifier) {
		t.Error("AuthURL tidak boleh memuat client secret maupun PKCE verifier")
	}
}
