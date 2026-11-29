// Package integration menjalankan aplikasi LENGKAP (server.New) terhadap PostgreSQL sungguhan.
//
// Dilewati bila TEST_DATABASE_URL kosong. Database tersebut DIKOSONGKAN setiap kali test berjalan,
// jadi jangan pernah mengarahkannya ke database dev/produksi. Contoh (stack dev):
//
//	docker compose -f compose.dev.yaml exec db createdb -U <DB_USER> satuara_test
//	TEST_DATABASE_URL="postgres://<DB_USER>:<DB_PASSWORD>@localhost:5410/satuara_test?sslmode=disable" go test ./tests/integration/...
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"satuara_be/domain/contracts"
	"satuara_be/internal/config"
	"satuara_be/internal/infra/database"
	"satuara_be/internal/infra/storage"
	"satuara_be/internal/server"
	"satuara_be/pkg/crypto"
)

const apiKey = "kunci-integration-test-minimal-32-karakter"

// captureMailer menyimpan email yang "dikirim" supaya test bisa mengambil link saksi.
type captureMailer struct {
	mu   sync.Mutex
	sent []contracts.Mail
}

func (m *captureMailer) Send(_ context.Context, mail contracts.Mail) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, mail)
	return nil
}

func (m *captureMailer) all() []contracts.Mail {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]contracts.Mail(nil), m.sent...)
}

type env struct {
	t      *testing.T
	app    *server.App
	db     *gorm.DB
	mailer *captureMailer
	oauth  *fakeOAuth
}

func setup(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL kosong: integration test dilewati")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true, Logger: logger.Discard})
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	if err := db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public").Error; err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	encKey, hmacKey := bytes.Repeat([]byte{7}, 32), bytes.Repeat([]byte{9}, 32)
	cfg := &config.Config{
		AppEnv: "development", SessionSecret: []byte(strings.Repeat("s", 40)), EncryptionKey: encKey, EmailHMACKey: hmacKey,
		CORSOrigins: []string{"http://localhost:3000"}, FEBaseURL: "http://fe.test", AllowedEmailDomain: "ub.ac.id", AuthDemoLogin: true,
		AdminEmails: []string{"admin.satuara@ub.ac.id"}, SessionTTL: 12 * time.Hour, CaseDeadline: 14 * 24 * time.Hour,
		WitnessLinkTTL: 168 * time.Hour, SessionCookieName: "satuara_session", DeviceCookieName: "satuara_device",
		RateLimitDevicePerMin: 10000, RateLimitNewDevicePerMin: 10000, TrustedProxies: []string{"127.0.0.1"},
		APIKeys: map[string]string{"test": apiKey}, APIKeyRequired: true, APIVersions: []string{"v1", "v2"},
	}
	cipher, _ := crypto.NewCipher(encKey)
	now := time.Now().UTC().Truncate(time.Microsecond)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedFaculties(db); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedDemo(t.Context(), db, database.SeedDemoInput{Cipher: cipher, EmailHMACKey: hmacKey, Now: now}); err != nil {
		t.Fatal(err)
	}
	if err := database.SyncCaseSequence(db); err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	mail := &captureMailer{}
	oauth := &fakeOAuth{}
	app, err := server.New(cfg, db, server.Options{Storage: store, Mailer: mail, OAuth: oauth})
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, app: app, db: db, mailer: mail, oauth: oauth}
}

// client meniru satu browser/perangkat: menyimpan cookie (device key & sesi).
type client struct {
	e       *env
	cookies map[string]string
}

func (e *env) client() *client { return &client{e: e, cookies: map[string]string{}} }

type result struct {
	status int
	header http.Header
	body   []byte
}

func (r result) json(t *testing.T) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(r.body, &v); err != nil {
		t.Fatalf("body bukan JSON: %s", r.body)
	}
	return v
}

func (r result) errCode(t *testing.T) string {
	t.Helper()
	e, _ := r.json(t)["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func (c *client) do(method, path string, body io.Reader, contentType string) result {
	c.e.t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("X-API-Key", apiKey)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range c.cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	resp, err := c.e.app.Fiber.Test(req, fiberTestConfig)
	if err != nil {
		c.e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	for _, ck := range resp.Cookies() {
		if ck.MaxAge < 0 || ck.Value == "" {
			delete(c.cookies, ck.Name)
		} else {
			c.cookies[ck.Name] = ck.Value
		}
	}
	raw, _ := io.ReadAll(resp.Body)
	return result{status: resp.StatusCode, header: resp.Header, body: raw}
}

func (c *client) get(path string) result { return c.do(http.MethodGet, path, nil, "") }

func (c *client) send(method, path string, v any) result {
	b, _ := json.Marshal(v)
	return c.do(method, path, bytes.NewReader(b), "application/json")
}

func (c *client) login(email, name string) result {
	form := url.Values{"email": {email}, "name": {name}, "next": {"/beranda"}}
	return c.do(http.MethodPost, "/api/v1/auth/demo", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
}

func (c *client) upload(slot string, data []byte) result {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("slot", slot)
	fw, _ := w.CreateFormFile("file", "bukti-"+slot+".bin")
	_, _ = fw.Write(data)
	_ = w.Close()
	return c.do(http.MethodPost, "/api/v1/reports/draft/evidence", &buf, w.FormDataContentType())
}

func expect(t *testing.T, name string, got result, want int) {
	t.Helper()
	if got.status != want {
		t.Errorf("%s: status = %d; want %d (body: %.200s)", name, got.status, want, got.body)
	}
}
