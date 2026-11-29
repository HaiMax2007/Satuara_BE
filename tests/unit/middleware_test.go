package unit

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
)

type errBody struct {
	Error struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Fields  map[string]string `json:"fields"`
	} `json:"error"`
}

func newApp(handlers ...any) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler})
	app.Get("/x", handlers[0], handlers[1:]...)
	return app
}

func do(t *testing.T, app *fiber.App, req *http.Request) (*http.Response, errBody) {
	t.Helper()
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var body errBody
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &body)
	return resp, body
}

func ok(c fiber.Ctx) error {
	return c.SendString(middlewares.DeviceFrom(c).Client + "|" + middlewares.DeviceFrom(c).ID)
}

func TestAPIKey(t *testing.T) {
	t.Parallel()
	keys := map[string]string{"fe-web": strings.Repeat("a", 32), "staging": strings.Repeat("b", 32)}
	app := newApp(middlewares.APIKey(keys, true), ok)
	tests := []struct {
		name, key  string
		wantStatus int
		wantBody   string
	}{
		{"tanpa key", "", 403, ""},
		{"key salah", strings.Repeat("c", 32), 403, ""},
		{"key fe-web", strings.Repeat("a", 32), 200, "fe-web|"},
		{"key staging (rotasi)", strings.Repeat("b", 32), 200, "staging|"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			if tt.key != "" {
				req.Header.Set(middlewares.APIKeyHeader, tt.key)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d; want %d (%s)", resp.StatusCode, tt.wantStatus, raw)
			}
			if tt.wantStatus == 403 && !strings.Contains(string(raw), `"code":"invalid_api_key"`) {
				t.Errorf("body = %s; want code invalid_api_key", raw)
			}
			if tt.wantBody != "" && string(raw) != tt.wantBody {
				t.Errorf("body = %q; want %q", raw, tt.wantBody)
			}
		})
	}

	devApp := newApp(middlewares.APIKey(nil, false), ok)
	resp, _ := do(t, devApp, httptest.NewRequest(http.MethodGet, "/x", nil))
	if resp.StatusCode != 200 {
		t.Errorf("APIKEY_REQUIRED=false: status = %d; want 200", resp.StatusCode)
	}
}

func deviceConfig(newPerMin int) middlewares.DeviceConfig {
	return middlewares.DeviceConfig{
		Secret:     []byte(strings.Repeat("s", 32)),
		CookieName: "satuara_device",
		NewDevices: middlewares.NewWindowCounter(newPerMin, time.Minute),
	}
}

func deviceCookie(resp *http.Response) string {
	for _, c := range resp.Cookies() {
		if c.Name == "satuara_device" {
			return c.Value
		}
	}
	return ""
}

func TestDeviceMiddleware(t *testing.T) {
	t.Parallel()
	app := newApp(middlewares.Device(deviceConfig(100)), ok)

	resp, _ := do(t, app, httptest.NewRequest(http.MethodGet, "/x", nil))
	cookie := deviceCookie(resp)
	if cookie == "" {
		t.Fatal("device cookie tidak diterbitkan")
	}
	for _, c := range resp.Cookies() {
		if c.Name == "satuara_device" && (!c.HttpOnly || c.SameSite != http.SameSiteLaxMode) {
			t.Errorf("cookie device harus HttpOnly & SameSite=Lax: %+v", c)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(&http.Cookie{Name: "satuara_device", Value: cookie})
	resp, _ = do(t, app, req)
	if deviceCookie(resp) != "" {
		t.Error("cookie valid tidak boleh diterbitkan ulang")
	}

	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(&http.Cookie{Name: "satuara_device", Value: "palsu.palsu"})
	resp, _ = do(t, app, req)
	if v := deviceCookie(resp); v == "" || v == cookie {
		t.Error("cookie palsu harus diganti device key baru")
	}
}

func TestNewDeviceLimitPerIP(t *testing.T) {
	t.Parallel()
	app := newApp(middlewares.Device(deviceConfig(3)), ok)
	var last *http.Response
	var body errBody
	for range 4 { // klien yang selalu membuang cookie
		last, body = do(t, app, httptest.NewRequest(http.MethodGet, "/x", nil))
	}
	if last.StatusCode != 429 || body.Error.Code != "rate_limited" || last.Header.Get("Retry-After") == "" {
		t.Errorf("penerbitan device ke-4 = %d %q Retry-After=%q; want 429 rate_limited + Retry-After",
			last.StatusCode, body.Error.Code, last.Header.Get("Retry-After"))
	}
}

// Inti permintaan user: dua perangkat di IP yang SAMA punya jatah rate limit masing-masing.
func TestDeviceLimitIsPerDevice(t *testing.T) {
	t.Parallel()
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler})
	app.Get("/x", middlewares.Device(deviceConfig(100)), middlewares.DeviceLimit(3, time.Minute), ok)

	newDevice := func() string {
		resp, _ := do(t, app, httptest.NewRequest(http.MethodGet, "/x", nil))
		return deviceCookie(resp)
	}
	call := func(cookie string) (*http.Response, errBody) {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.AddCookie(&http.Cookie{Name: "satuara_device", Value: cookie})
		return do(t, app, req)
	}

	a := newDevice() // request pertama perangkat A (1/3)
	call(a)          // 2/3
	call(a)          // 3/3
	resp, body := call(a)
	if resp.StatusCode != 429 || body.Error.Code != "rate_limited" {
		t.Fatalf("perangkat A request ke-4 = %d %q; want 429 rate_limited", resp.StatusCode, body.Error.Code)
	}
	if resp.Header.Get("Retry-After") == "" || !strings.Contains(body.Error.Message, "detik") {
		t.Errorf("429 harus membawa Retry-After & pesan detik: header=%q msg=%q", resp.Header.Get("Retry-After"), body.Error.Message)
	}

	b := newDevice() // perangkat B dari IP yang sama
	if resp, _ := call(b); resp.StatusCode != 200 {
		t.Errorf("perangkat B (IP sama) = %d; want 200", resp.StatusCode)
	}
}

func TestErrorHandlerFormat(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"validasi", errx.Validation(map[string]string{"email": "salah"}), 422, "validation_failed"},
		{"domain dibungkus", errors.Join(errors.New("ctx"), errx.ErrNotFound), 404, "not_found"},
		{"gone", errx.ErrWitnessLinkInactive, 410, "link_inactive"},
		{"fiber 413", fiber.ErrRequestEntityTooLarge, 413, "payload_too_large"},
		{"error tak terduga", errors.New("db mati: password=rahasia"), 500, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := newApp(func(fiber.Ctx) error { return tt.err })
			resp, body := do(t, app, httptest.NewRequest(http.MethodGet, "/x", nil))
			if resp.StatusCode != tt.wantStatus || body.Error.Code != tt.wantCode {
				t.Errorf("= %d %q; want %d %q", resp.StatusCode, body.Error.Code, tt.wantStatus, tt.wantCode)
			}
			if strings.Contains(body.Error.Message, "rahasia") {
				t.Error("pesan 500 membocorkan detail internal")
			}
		})
	}
}
