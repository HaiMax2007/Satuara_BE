package server

import (
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/errx"
	"satuara_be/internal/app/admin"
	"satuara_be/internal/app/auditlog"
	"satuara_be/internal/app/auth"
	"satuara_be/internal/app/cases"
	"satuara_be/internal/app/chat"
	"satuara_be/internal/app/counselor"
	"satuara_be/internal/app/evidence"
	"satuara_be/internal/app/faculty"
	"satuara_be/internal/app/report"
	"satuara_be/internal/app/schedule"
	"satuara_be/internal/app/settings"
	"satuara_be/internal/app/ticket"
	"satuara_be/internal/app/witness"
	"satuara_be/internal/config"
	"satuara_be/internal/middlewares"
)

// handlers mengumpulkan handler semua fitur + middleware cek sesi.
type handlers struct {
	auth      *auth.AuthHandler
	faculty   *faculty.FacultyHandler
	counselor *counselor.CounselorHandler
	report    *report.ReportHandler
	cases     *cases.CaseHandler
	chat      *chat.ChatHandler
	witness   *witness.WitnessHandler
	ticket    *ticket.TicketHandler
	schedule  *schedule.ScheduleHandler
	settings  *settings.SettingsHandler
	auditLog  *auditlog.AuditLogHandler
	admin     *admin.AdminHandler
	evidence  *evidence.EvidenceHandler
	protected fiber.Handler // middlewares.Protected
}

// Versioning: setiap versi API punya fungsi pendaftar route-nya sendiri.
//   - v1: semua route versi stabil (registerV1).
//   - v2: route yang direvisi (registerV2Overrides) LALU semua route v1. Fiber memakai route yang
//     didaftarkan PERTAMA untuk method + path yang sama, jadi revisi v2 menggantikan versi v1-nya.
//
// Versi yang aktif dipilih lewat env API_VERSIONS (production "v1", dev/staging "v1,v2"), jadi revisi
// bisa dicoba di /api/v2 tanpa mengganggu FE yang memakai /api/v1.
var versions = map[string]func(api fiber.Router, h *handlers){
	"v1": registerV1,
	"v2": func(api fiber.Router, h *handlers) {
		registerV2Overrides(api, h)
		registerV1(api, h)
	},
}

// registerV1 mendaftarkan semua route /api/v1 (kontrak Frontend-SATUARA/docs/API_CONTRACT.md).
func registerV1(api fiber.Router, h *handlers) {
	auth.RegisterRoutes(api, h.auth, h.protected)
	faculty.RegisterRoutes(api, h.faculty, h.protected)
	counselor.RegisterRoutes(api, h.counselor, h.protected)
	report.RegisterRoutes(api, h.report, h.protected)
	cases.RegisterRoutes(api, h.cases, h.protected)
	chat.RegisterRoutes(api, h.chat, h.protected)
	witness.RegisterRoutes(api, h.witness)
	ticket.RegisterRoutes(api, h.ticket, h.protected)
	schedule.RegisterRoutes(api, h.schedule, h.protected)
	settings.RegisterRoutes(api, h.settings, h.protected)
	auditlog.RegisterRoutes(api, h.auditLog, h.protected)
	admin.RegisterRoutes(api, h.admin, h.protected)
	evidence.RegisterRoutes(api, h.evidence, h.protected)
}

// registerV2Overrides berisi route v2 yang BERBEDA dari v1. Saat ini belum ada revisi, jadi v2 identik
// dengan v1.
//
// Cara merevisi endpoint tanpa mengganggu FE yang memakai v1:
//  1. Tulis handler baru di paket fiturnya, mis. internal/app/report/handler_v2.go.
//  2. Daftarkan di sini dengan method + path yang SAMA dengan v1 (menggantikan) atau path baru, mis.
//     api.Put("/reports/draft", h.protected, middlewares.StudentOnly, h.report.SaveDraftV2)
//  3. Aktifkan di dev/staging: API_VERSIONS=v1,v2, lalu FE mencoba dengan NEXT_PUBLIC_API_PREFIX=/api/v2.
//  4. Setelah stabil, pindahkan revisi ke v1 (atau jadikan v2 default) dan tandai v1 di
//     API_DEPRECATED_VERSIONS supaya FE menerima header Deprecation.
func registerV2Overrides(_ fiber.Router, _ *handlers) {}

// registerRoutes memasang health check, grup /api/<versi> untuk setiap versi aktif, dan penangkap
// versi yang tidak aktif.
//
// Urutan middleware di grup versi: versi → no-store → API key → device key → rate limit per perangkat.
// Request tanpa API key ditolak sebelum menyentuh database maupun limiter.
func registerRoutes(app *fiber.App, cfg *config.Config, h *handlers) {
	// Healthcheck container & monitoring: tanpa API key, tanpa data.
	app.Get("/", func(c fiber.Ctx) error { return c.SendString("SATUARA API") })
	app.Get("/api/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "versions": cfg.APIVersions})
	})

	apiKey := middlewares.APIKey(cfg.APIKeys, cfg.APIKeyRequired)
	device := middlewares.Device(middlewares.DeviceConfig{
		Secret:     cfg.SessionSecret,
		CookieName: cfg.DeviceCookieName,
		Secure:     cfg.CookieSecure(),
		NewDevices: middlewares.NewWindowCounter(cfg.RateLimitNewDevicePerMin, time.Minute),
	})
	limit := middlewares.DeviceLimit(cfg.RateLimitDevicePerMin, time.Minute)

	for _, ver := range cfg.APIVersions {
		register, ok := versions[ver]
		if !ok {
			continue // config.LoadConfig sudah menolak versi yang tidak dikenal
		}
		deprecated := slices.Contains(cfg.APIDeprecatedVersions, ver)
		api := app.Group("/api/"+ver,
			middlewares.Version(ver, deprecated, cfg.APISunset), middlewares.NoStore, apiKey, device, limit)
		register(api, h)
	}

	// Semua path /api/* yang tidak cocok dengan route mana pun.
	app.Use("/api", func(c fiber.Ctx) error {
		rest := strings.TrimPrefix(c.Path(), "/api/")
		ver, _, _ := strings.Cut(rest, "/")
		if strings.HasPrefix(ver, "v") && !slices.Contains(cfg.APIVersions, ver) {
			return errx.ErrUnsupportedV
		}
		return fiber.ErrNotFound
	})
}
