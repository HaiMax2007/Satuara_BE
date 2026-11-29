package auth

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// FlowCookieName adalah cookie sementara (10 menit) yang menyimpan state/nonce/PKCE login Google.
const FlowCookieName = "satuara_oauth"

//go:embed demo.html
var demoHTML string

var demoTmpl = template.Must(template.New("demo").Parse(demoHTML))

// HandlerConfig adalah pengaturan HTTP auth dari env (dioper dari server).
type HandlerConfig struct {
	SessionCookieName string
	CookieSecure      bool
	FEBaseURL         string
	DemoAccounts      []DemoAccount // tombol di halaman akun demo
	DemoAnyEmail      bool          // development: tampilkan kolom email bebas
}

// AuthHandler menerima request HTTP auth, memanggil service, lalu membalas redirect / JSON.
type AuthHandler struct {
	svc contracts.AuthService
	cfg HandlerConfig
}

func NewAuthHandler(svc contracts.AuthService, cfg HandlerConfig) *AuthHandler {
	return &AuthHandler{svc: svc, cfg: cfg}
}

// DemoEnabled bernilai true bila route akun demo perlu didaftarkan.
func (h *AuthHandler) DemoEnabled() bool {
	return h.svc.DemoEnabled()
}

// OAuthLogin: GET /api/v1/auth/oauth/login?next=/beranda
// Memasang cookie flow lalu mengarahkan browser ke halaman pilih akun Google.
func (h *AuthHandler) OAuthLogin(c fiber.Ctx) error {
	start, err := h.svc.BeginOAuth(c.Query("next"), middlewares.DeviceFrom(c))
	if err != nil {
		return h.redirectLoginError(c, err)
	}
	h.setFlowCookie(c, start.FlowCookie, int(FlowTTL.Seconds()))
	return c.Redirect().Status(fiber.StatusFound).To(start.AuthURL)
}

// OAuthCallback: GET /api/v1/auth/oauth/callback?code=…&state=… (dipanggil browser setelah Google).
// Selalu redirect ke FE: berhasil → halaman sesuai peran; gagal → /login?error=<kode>.
// Cookie flow selalu dihapus (sekali pakai).
func (h *AuthHandler) OAuthCallback(c fiber.Ctx) error {
	cb := dto.OAuthCallback{
		Code:          c.Query("code"),
		State:         c.Query("state"),
		ProviderError: c.Query("error"),
		FlowCookie:    c.Cookies(FlowCookieName),
		Device:        middlewares.DeviceFrom(c),
	}
	h.setFlowCookie(c, "", -1)

	res, err := h.svc.CompleteOAuth(c.Context(), cb)
	if err != nil {
		return h.redirectLoginError(c, err)
	}
	h.setSessionCookie(c, res.Token, res.ExpiresAt)
	return c.Redirect().Status(fiber.StatusFound).To(res.RedirectURL)
}

// redirectLoginError mengarahkan ke /login?error=<kode> FE. Error tak terduga (mis. Google tidak bisa
// dihubungi) dicatat di log lalu dikirim sebagai "oauth_failed".
func (h *AuthHandler) redirectLoginError(c fiber.Ctx, err error) error {
	code := errx.ErrOAuthFailed.Code
	if de, ok := errx.As(err); ok {
		code = de.Code
	} else {
		slog.Error("oauth login", "request_id", requestid.FromContext(c), "err", err)
	}
	return c.Redirect().Status(fiber.StatusFound).To(h.cfg.FEBaseURL + loginErrorPath(code))
}

// demoPage adalah isi template demo.html.
type demoPage struct {
	Next      string
	Email     string
	Name      string
	Error     string
	Presets   []DemoAccount
	AnyEmail  bool
	FEBaseURL string
}

// DemoPage: GET /api/v1/auth/demo?next=/beranda — halaman "masuk dengan akun demo" (SIMULASI).
func (h *AuthHandler) DemoPage(c fiber.Ctx) error {
	return h.renderDemo(c, fiber.StatusOK, demoPage{Next: SafeNextPath(c.Query("next"), DefaultNext)})
}

// DemoSubmit: POST /api/v1/auth/demo (form preset, atau email + name saat development).
// Berhasil → set cookie sesi lalu 302 ke FE; gagal → halaman ditampilkan ulang dengan pesan.
func (h *AuthHandler) DemoSubmit(c fiber.Ctx) error {
	page := demoPage{
		Next:  SafeNextPath(c.FormValue("next"), DefaultNext),
		Email: c.FormValue("email"),
		Name:  c.FormValue("name"),
	}
	if preset := c.FormValue("preset"); preset != "" {
		for _, d := range h.cfg.DemoAccounts {
			if d.Key == preset {
				page.Email, page.Name = d.Email, d.Name
			}
		}
	}

	res, err := h.svc.DemoLogin(c.Context(), dto.LoginRequest{
		Email: page.Email, Name: page.Name, Next: page.Next, Device: middlewares.DeviceFrom(c),
	})
	if err != nil {
		de, ok := errx.As(err)
		if !ok || de.Kind == errx.KindTooMany {
			return err
		}
		page.Error = de.Message
		if msg, ok := de.Fields["email"]; ok {
			page.Error = msg
		}
		return h.renderDemo(c, pageStatus(de.Kind), page)
	}
	h.setSessionCookie(c, res.Token, res.ExpiresAt)
	return c.Redirect().Status(fiber.StatusFound).To(res.RedirectURL)
}

// Me: GET /api/v1/auth/me
func (h *AuthHandler) Me(c fiber.Ctx) error {
	res, err := h.svc.Me(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// Logout: POST /api/v1/auth/logout — selalu 204, cookie sesi dihapus (device key tetap).
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	if err := h.svc.Logout(c.Context(), c.Cookies(h.cfg.SessionCookieName)); err != nil {
		return err
	}
	h.setSessionCookie(c, "", time.Unix(0, 0))
	return response.NoContent(c)
}

// RevokeOthers: POST /api/v1/auth/sessions/revoke-others
func (h *AuthHandler) RevokeOthers(c fiber.Ctx) error {
	if err := h.svc.RevokeOthers(c.Context(), middlewares.MustActor(c)); err != nil {
		return err
	}
	return response.NoContent(c)
}

// setSessionCookie memasang cookie sesi httpOnly. token kosong = hapus cookie.
func (h *AuthHandler) setSessionCookie(c fiber.Ctx, token string, expires time.Time) {
	maxAge := int(time.Until(expires).Seconds())
	if token == "" || maxAge <= 0 {
		maxAge = -1
	}
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   maxAge,
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

// setFlowCookie memasang (maxAge > 0) atau menghapus (maxAge < 0) cookie flow OAuth.
// SameSite=Lax: cookie tetap terkirim saat Google mengarahkan browser kembali (navigasi GET tingkat atas).
// Path /api/ supaya berlaku untuk callback di semua versi API.
func (h *AuthHandler) setFlowCookie(c fiber.Ctx, value string, maxAge int) {
	c.Cookie(&fiber.Cookie{
		Name:     FlowCookieName,
		Value:    value,
		Path:     "/api/",
		MaxAge:   maxAge,
		HTTPOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: fiber.CookieSameSiteLaxMode,
	})
}

func (h *AuthHandler) renderDemo(c fiber.Ctx, status int, page demoPage) error {
	page.Presets = h.cfg.DemoAccounts
	page.AnyEmail = h.cfg.DemoAnyEmail
	page.FEBaseURL = h.cfg.FEBaseURL
	var buf bytes.Buffer
	if err := demoTmpl.Execute(&buf, page); err != nil {
		return fmt.Errorf("render demo page: %w", err)
	}
	// Halaman tanpa JavaScript; form hanya boleh dikirim ke API ini, lalu diarahkan ke FE.
	c.Set(fiber.HeaderContentSecurityPolicy, "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; "+
		"form-action 'self' "+h.cfg.FEBaseURL+"; frame-ancestors 'none'; base-uri 'none'")
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return c.Status(status).Send(buf.Bytes())
}

// pageStatus memilih status HTTP halaman demo saat gagal.
func pageStatus(k errx.Kind) int {
	switch k {
	case errx.KindValidation:
		return fiber.StatusUnprocessableEntity
	case errx.KindForbidden:
		return fiber.StatusForbidden
	case errx.KindNotFound:
		return fiber.StatusNotFound
	default:
		return fiber.StatusBadRequest
	}
}
