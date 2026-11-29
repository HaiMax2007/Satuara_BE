package auth

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// defaultNext adalah halaman FE tujuan mahasiswa setelah login bila ?next= kosong/tidak aman.
const defaultNext = "/beranda"

//go:embed simulasi.html
var simulasiHTML string

var simulasiTmpl = template.Must(template.New("simulasi").Parse(simulasiHTML))

// HandlerConfig adalah pengaturan HTTP auth dari env (dioper dari server).
type HandlerConfig struct {
	SessionCookieName string
	CookieSecure      bool
	FEBaseURL         string
	// ShowDemoAccounts menampilkan tombol akun demo di halaman login simulasi.
	ShowDemoAccounts bool
	DemoStudentEmail string
	DemoCounselor    string
	DemoAdminEmail   string
}

// AuthHandler menerima request HTTP auth, memanggil service, lalu membalas JSON / halaman login.
type AuthHandler struct {
	svc contracts.AuthService
	cfg HandlerConfig
}

func NewAuthHandler(svc contracts.AuthService, cfg HandlerConfig) *AuthHandler {
	return &AuthHandler{svc: svc, cfg: cfg}
}

// SSOLogin: GET /api/v1/auth/sso/login?next=/beranda
// Mode simulasi: arahkan ke halaman login simulasi (path relatif, tetap lewat proxy FE).
// SSO UB asli nanti cukup mengganti tujuan redirect ini ke penyedia SSO.
func (h *AuthHandler) SSOLogin(c fiber.Ctx) error {
	next := SafeNextPath(c.Query("next"), defaultNext)
	target := "/api/" + middlewares.VersionFrom(c) + "/auth/sso/simulasi?next=" + url.QueryEscape(next)
	return c.Redirect().Status(fiber.StatusFound).To(target)
}

// pageData adalah isi template simulasi.html.
type pageData struct {
	Next      string
	Email     string
	Name      string
	Error     string
	ShowDemo  bool
	FEBaseURL string
}

// SimulasiPage: GET /api/v1/auth/sso/simulasi — halaman login berlabel SIMULASI.
func (h *AuthHandler) SimulasiPage(c fiber.Ctx) error {
	return h.renderPage(c, fiber.StatusOK, pageData{Next: SafeNextPath(c.Query("next"), defaultNext)})
}

// SimulasiSubmit: POST /api/v1/auth/sso/simulasi (form email, name, next, preset).
// Berhasil → set cookie sesi, lalu 302 ke FE (konselor → /konselor, admin → /admin, mahasiswa → next).
// Gagal → halaman login ditampilkan ulang dengan pesan error.
func (h *AuthHandler) SimulasiSubmit(c fiber.Ctx) error {
	data := pageData{
		Next:  SafeNextPath(c.FormValue("next"), defaultNext),
		Email: c.FormValue("email"),
		Name:  c.FormValue("name"),
	}
	if h.cfg.ShowDemoAccounts {
		switch c.FormValue("preset") {
		case "mahasiswa":
			data.Email, data.Name = h.cfg.DemoStudentEmail, "Rina Ayu"
		case "konselor":
			data.Email, data.Name = h.cfg.DemoCounselor, ""
		case "admin":
			data.Email, data.Name = h.cfg.DemoAdminEmail, "Admin Unit"
		}
	}

	res, err := h.svc.Login(c.Context(), dto.LoginRequest{Email: data.Email, Name: data.Name, Device: middlewares.DeviceFrom(c)})
	if err != nil {
		de, ok := errx.As(err)
		if !ok || de.Kind == errx.KindTooMany {
			return err
		}
		data.Error = de.Message
		if msg, ok := de.Fields["email"]; ok {
			data.Error = msg
		}
		return h.renderPage(c, pageStatus(de.Kind), data)
	}

	h.setSessionCookie(c, res.Token, res.ExpiresAt)
	dest := data.Next
	switch res.Role {
	case enums.RoleKonselor:
		dest = "/konselor"
	case enums.RoleAdmin:
		dest = "/admin"
	}
	return c.Redirect().Status(fiber.StatusFound).To(h.cfg.FEBaseURL + dest)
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

func (h *AuthHandler) renderPage(c fiber.Ctx, status int, data pageData) error {
	data.ShowDemo = h.cfg.ShowDemoAccounts
	data.FEBaseURL = h.cfg.FEBaseURL
	var buf bytes.Buffer
	if err := simulasiTmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("render login page: %w", err)
	}
	// Halaman tanpa JavaScript; form hanya boleh dikirim ke API ini, lalu diarahkan ke FE.
	c.Set(fiber.HeaderContentSecurityPolicy, "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; "+
		"form-action 'self' "+h.cfg.FEBaseURL+"; frame-ancestors 'none'; base-uri 'none'")
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return c.Status(status).Send(buf.Bytes())
}

// pageStatus memilih status HTTP halaman login saat gagal.
func pageStatus(k errx.Kind) int {
	switch k {
	case errx.KindValidation:
		return fiber.StatusUnprocessableEntity
	case errx.KindForbidden:
		return fiber.StatusForbidden
	default:
		return fiber.StatusBadRequest
	}
}
