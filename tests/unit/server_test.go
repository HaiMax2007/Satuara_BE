package unit

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/config"
	"satuara_be/internal/infra/mailer"
	"satuara_be/internal/infra/storage"
	"satuara_be/internal/server"
)

// newTestServer merakit aplikasi lengkap TANPA database: cukup untuk memeriksa route & middleware
// (request yang sampai ke repository tidak dikirim di test ini).
func newTestServer(t *testing.T, versions, deprecated []string) *fiber.App {
	t.Helper()
	store, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	cfg := &config.Config{
		AppEnv: "development", SessionSecret: []byte(strings.Repeat("s", 40)),
		EncryptionKey: bytes.Repeat([]byte{7}, 32), EmailHMACKey: bytes.Repeat([]byte{9}, 32),
		FEBaseURL: "http://fe.test", CORSOrigins: []string{"http://fe.test"}, SessionCookieName: "satuara_session", DeviceCookieName: "satuara_device",
		SessionTTL: time.Hour, RateLimitDevicePerMin: 1000, RateLimitNewDevicePerMin: 1000,
		APIKeyRequired: false, AuthDemoLogin: true, AllowedEmailDomain: "ub.ac.id", APIVersions: versions, APIDeprecatedVersions: deprecated,
		APISunset: "Wed, 31 Mar 2027 00:00:00 GMT",
	}
	app, err := server.New(cfg, nil, server.Options{Storage: store, Mailer: mailer.LogMailer{}})
	if err != nil {
		t.Fatal(err)
	}
	return app.Fiber
}

// routesOf mengumpulkan "METHOD /path" di bawah prefix (tanpa prefix-nya).
func routesOf(app *fiber.App, prefix string) []string {
	var out []string
	for _, r := range app.GetRoutes(true) {
		if rest, ok := strings.CutPrefix(r.Path, prefix); ok && r.Method != fiber.MethodHead {
			out = append(out, r.Method+" "+rest)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func TestV2InheritsAllV1Routes(t *testing.T) {
	t.Parallel()
	app := newTestServer(t, []string{"v1", "v2"}, nil)
	v1, v2 := routesOf(app, "/api/v1"), routesOf(app, "/api/v2")
	for _, r := range []string{"GET /auth/oauth/login", "GET /auth/oauth/callback", "GET /auth/demo", "POST /auth/demo"} {
		if !slices.Contains(v1, r) {
			t.Errorf("route %q tidak terdaftar di v1", r)
		}
	}
	if len(v1) < 30 {
		t.Fatalf("v1 hanya punya %d route; want semua route kontrak FE", len(v1))
	}
	for _, r := range v1 {
		if !slices.Contains(v2, r) {
			t.Errorf("route v1 %q tidak ada di v2", r)
		}
	}
}

// Versioning bergantung pada perilaku Fiber ini: untuk method + path yang sama, route yang didaftarkan
// PERTAMA yang dipakai. registerV2Overrides didaftarkan sebelum registerV1, jadi revisi v2 menang.
func TestFirstRegisteredRouteWins(t *testing.T) {
	t.Parallel()
	app := fiber.New()
	api := app.Group("/api/v2")
	api.Get("/reports/draft", func(c fiber.Ctx) error { return c.SendString("v2") })
	api.Get("/reports/draft", func(c fiber.Ctx) error { return c.SendString("v1") })
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v2/reports/draft", nil))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	if string(raw) != "v2" {
		t.Errorf("GET /api/v2/reports/draft = %q; want handler v2 (didaftarkan pertama)", raw)
	}
}

func TestVersionGroupMiddleware(t *testing.T) {
	t.Parallel()
	app := newTestServer(t, []string{"v1"}, []string{"v1"})

	resp, body := do(t, app, httptest.NewRequest(http.MethodGet, "/api/v2/faculties", nil))
	if resp.StatusCode != 404 || body.Error.Code != "unsupported_api_version" {
		t.Errorf("/api/v2 saat nonaktif = %d %q; want 404 unsupported_api_version", resp.StatusCode, body.Error.Code)
	}
	resp, body = do(t, app, httptest.NewRequest(http.MethodGet, "/api/v1/tidak-ada", nil))
	if resp.StatusCode != 404 || body.Error.Code != "not_found" {
		t.Errorf("route tidak ada = %d %q; want 404 not_found", resp.StatusCode, body.Error.Code)
	}
	// Middleware grup versi tetap berjalan untuk path yang tidak punya route.
	if resp.Header.Get("X-API-Version") != "v1" || resp.Header.Get("Deprecation") != "true" || resp.Header.Get("Sunset") == "" {
		t.Errorf("header versi = %q deprecation=%q sunset=%q", resp.Header.Get("X-API-Version"),
			resp.Header.Get("Deprecation"), resp.Header.Get("Sunset"))
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q; want no-store", resp.Header.Get("Cache-Control"))
	}

	// Endpoint yang butuh login menolak request tanpa cookie sesi sebelum menyentuh database.
	resp, body = do(t, app, httptest.NewRequest(http.MethodGet, "/api/v1/faculties", nil))
	if resp.StatusCode != 401 || body.Error.Code != "unauthorized" {
		t.Errorf("/api/v1/faculties tanpa sesi = %d %q; want 401 unauthorized", resp.StatusCode, body.Error.Code)
	}

	resp, _ = do(t, app, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if resp.StatusCode != 200 {
		t.Errorf("/api/health = %d; want 200", resp.StatusCode)
	}
}
