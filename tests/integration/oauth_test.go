package integration

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"satuara_be/domain/dto"
)

// fakeOAuth menggantikan Google di test. Code berbentuk "<email>" (terverifikasi) atau
// "unverified:<email>"; "boom" mensimulasikan Google gagal. Verifier & nonce yang diterima dicatat supaya
// test bisa memastikan PKCE & nonce dari cookie flow benar-benar dipakai.
type fakeOAuth struct {
	mu                  sync.Mutex
	lastVerifier, nonce string
}

func (f *fakeOAuth) AuthURL(state, nonce, verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{"state": {state}, "nonce": {nonce}, "code_challenge_method": {"S256"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}}
	return "https://oauth.test/authorize?" + q.Encode()
}

func (f *fakeOAuth) Exchange(_ context.Context, code, verifier, nonce string) (*dto.OAuthIdentity, error) {
	f.mu.Lock()
	f.lastVerifier, f.nonce = verifier, nonce
	f.mu.Unlock()
	if code == "boom" {
		return nil, errors.New("google tidak bisa dihubungi")
	}
	email, unverified := strings.CutPrefix(code, "unverified:")
	return &dto.OAuthIdentity{Email: email, EmailVerified: !unverified, Name: "Uji Google"}, nil
}

// startOAuth memulai login Google; mengembalikan query URL Google palsu (state, nonce, code_challenge).
func (c *client) startOAuth(next string) url.Values {
	c.e.t.Helper()
	res := c.get("/api/v1/auth/oauth/login?next=" + url.QueryEscape(next))
	if res.status != http.StatusFound {
		c.e.t.Fatalf("oauth login = %d; want 302", res.status)
	}
	u, err := url.Parse(res.header.Get("Location"))
	if err != nil || u.Host != "oauth.test" {
		c.e.t.Fatalf("Location = %q; want halaman provider", res.header.Get("Location"))
	}
	if c.cookies["satuara_oauth"] == "" {
		c.e.t.Fatal("cookie flow satuara_oauth tidak dipasang")
	}
	return u.Query()
}

func (c *client) callback(query string) result {
	return c.get("/api/v1/auth/oauth/callback?" + query)
}

func location(r result) string { return r.header.Get("Location") }

func TestOAuthLoginSuccess(t *testing.T) {
	e := setup(t)
	c := e.client()
	q := c.startOAuth("/lapor")

	res := c.callback(url.Values{"code": {"rina@student.ub.ac.id"}, "state": {q.Get("state")}}.Encode())
	if res.status != http.StatusFound || location(res) != "http://fe.test/lapor" {
		t.Fatalf("callback = %d %q; want 302 http://fe.test/lapor", res.status, location(res))
	}
	if c.cookies["satuara_session"] == "" {
		t.Fatal("cookie sesi tidak dipasang")
	}
	if c.cookies["satuara_oauth"] != "" {
		t.Error("cookie flow harus dihapus setelah callback (sekali pakai)")
	}

	// PKCE & nonce dari cookie flow dipakai saat tukar code.
	sum := sha256.Sum256([]byte(e.oauth.lastVerifier))
	if base64.RawURLEncoding.EncodeToString(sum[:]) != q.Get("code_challenge") || e.oauth.nonce != q.Get("nonce") {
		t.Error("verifier/nonce saat Exchange tidak cocok dengan yang dikirim di URL login")
	}

	me := c.get("/api/v1/auth/me")
	expect(t, "/auth/me setelah login Google", me, http.StatusOK)
	data, _ := me.json(t)["data"].(map[string]any)
	if data["role"] != "mahasiswa" || data["initials"] != "UG" {
		t.Errorf("me = %v; want mahasiswa berinisial UG", data)
	}

	// State yang sama tidak bisa dipakai ulang (cookie flow sudah dihapus).
	again := c.callback(url.Values{"code": {"rina@student.ub.ac.id"}, "state": {q.Get("state")}}.Encode())
	if location(again) != "http://fe.test/login?error=session_expired" {
		t.Errorf("callback ulang = %q; want session_expired", location(again))
	}
}

func TestOAuthRoleByEmail(t *testing.T) {
	e := setup(t)
	tests := []struct{ email, wantLocation string }{
		{"dosen@filkom.ub.ac.id", "http://fe.test/beranda"},    // email UB lain → pelapor
		{"dewi.anggraini@ub.ac.id", "http://fe.test/konselor"}, // akun konselor
		{"admin.satuara@ub.ac.id", "http://fe.test/admin"},     // ADMIN_EMAILS
		{"admin.demo@ub.ac.id", "http://fe.test/beranda"},      // admin demo hanya lewat halaman demo
		{"x@ub.ac.id.evil.com", "http://fe.test/login?error=domain_not_allowed"},
	}
	for _, tt := range tests {
		c := e.client()
		q := c.startOAuth("/beranda")
		res := c.callback(url.Values{"code": {tt.email}, "state": {q.Get("state")}}.Encode())
		if location(res) != tt.wantLocation {
			t.Errorf("%s: Location = %q; want %q", tt.email, location(res), tt.wantLocation)
		}
	}
}

func TestOAuthLoginErrors(t *testing.T) {
	e := setup(t)

	// Konselor nonaktif.
	admin := e.client()
	expect(t, "login admin (demo)", admin.login("admin.demo@ub.ac.id", ""), http.StatusFound)
	expect(t, "nonaktifkan bima", admin.send(http.MethodPatch, "/api/v1/admin/counselors/k-bima",
		map[string]string{"status": "nonaktif"}), http.StatusOK)

	tests := []struct {
		name, code, wantError string
		tamper                func(c *client, q url.Values) string // menghasilkan query callback
	}{
		{"email gmail", "orang@gmail.com", "domain_not_allowed", nil},
		{"email belum terverifikasi", "unverified:rina@student.ub.ac.id", "email_not_verified", nil},
		{"konselor nonaktif", "bima.santoso@ub.ac.id", "account_inactive", nil},
		{"google gagal", "boom", "oauth_failed", nil},
		{"dibatalkan di google", "", "access_denied", func(_ *client, q url.Values) string {
			return url.Values{"error": {"access_denied"}, "state": {q.Get("state")}}.Encode()
		}},
		{"state salah", "rina@student.ub.ac.id", "session_expired", func(_ *client, _ url.Values) string {
			return url.Values{"code": {"rina@student.ub.ac.id"}, "state": {"palsu"}}.Encode()
		}},
		{"tanpa cookie flow", "rina@student.ub.ac.id", "session_expired", func(c *client, q url.Values) string {
			delete(c.cookies, "satuara_oauth")
			return url.Values{"code": {"rina@student.ub.ac.id"}, "state": {q.Get("state")}}.Encode()
		}},
		{"cookie flow diubah", "rina@student.ub.ac.id", "session_expired", func(c *client, q url.Values) string {
			c.cookies["satuara_oauth"] = "A" + c.cookies["satuara_oauth"][1:]
			return url.Values{"code": {"rina@student.ub.ac.id"}, "state": {q.Get("state")}}.Encode()
		}},
		{"callback dari perangkat lain", "rina@student.ub.ac.id", "session_expired", func(c *client, q url.Values) string {
			other := e.client()
			other.get("/api/v1/auth/me") // terbitkan device key perangkat lain
			c.cookies["satuara_device"] = other.cookies["satuara_device"]
			return url.Values{"code": {"rina@student.ub.ac.id"}, "state": {q.Get("state")}}.Encode()
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := e.client()
			q := c.startOAuth("/beranda")
			query := url.Values{"code": {tt.code}, "state": {q.Get("state")}}.Encode()
			if tt.tamper != nil {
				query = tt.tamper(c, q)
			}
			res := c.callback(query)
			want := "http://fe.test/login?error=" + tt.wantError
			if res.status != http.StatusFound || location(res) != want {
				t.Errorf("callback = %d %q; want 302 %q", res.status, location(res), want)
			}
			if c.cookies["satuara_session"] != "" {
				t.Error("login gagal tidak boleh memasang cookie sesi")
			}
		})
	}
}

func TestOAuthOpenRedirect(t *testing.T) {
	e := setup(t)
	c := e.client()
	q := c.startOAuth("//evil.com")
	res := c.callback(url.Values{"code": {"rina@student.ub.ac.id"}, "state": {q.Get("state")}}.Encode())
	if location(res) != "http://fe.test/beranda" {
		t.Errorf("next=//evil.com → %q; want http://fe.test/beranda", location(res))
	}
}

func TestDemoLoginAccounts(t *testing.T) {
	e := setup(t)
	c := e.client()
	form := url.Values{"preset": {"konselor"}, "next": {"/beranda"}}
	res := c.do(http.MethodPost, "/api/v1/auth/demo", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if res.status != http.StatusFound || location(res) != "http://fe.test/konselor" {
		t.Errorf("preset konselor = %d %q; want 302 http://fe.test/konselor", res.status, location(res))
	}
	admin := e.client()
	admin.login("admin.demo@ub.ac.id", "")
	expect(t, "admin demo membuka /admin/counselors", admin.get("/api/v1/admin/counselors"), http.StatusOK)
}
