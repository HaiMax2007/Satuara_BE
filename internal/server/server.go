// Package server merakit seluruh aplikasi (repository → service → handler → route) menjadi *fiber.App.
// Dipakai cmd/app/main.go dan integration test, supaya keduanya menjalankan rakitan yang sama persis.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"gorm.io/gorm"

	"satuara_be/domain/contracts"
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
	"satuara_be/internal/infra/database"
	"satuara_be/internal/infra/mailer"
	"satuara_be/internal/infra/oauth"
	"satuara_be/internal/infra/repository"
	"satuara_be/internal/infra/storage"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/crypto"
	"satuara_be/pkg/signedurl"
)

// BodyLimit: bukti maks. 10 MB + data multipart lain. Body lebih besar ditolak Fiber dengan 413.
const BodyLimit = 12 << 20

// EvidenceLinkTTL adalah umur signed URL bukti di detail tiket.
const EvidenceLinkTTL = 5 * time.Minute

// Options memungkinkan test mengganti dependency luar.
type Options struct {
	Storage contracts.FileStorage // nil → dari config (Cloudinary / folder lokal)
	Mailer  contracts.Mailer      // nil → dari config (SMTP / log)
	OAuth   contracts.OAuthProvider
	Now     func() time.Time // nil → waktu sekarang (UTC, presisi mikrodetik seperti Postgres)
}

// App adalah aplikasi yang sudah dirakit.
type App struct {
	Fiber *fiber.App
	Auth  contracts.AuthService
}

// New merakit aplikasi dari config dan koneksi database.
func New(cfg *config.Config, db *gorm.DB, opts Options) (*App, error) {
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }
	}

	// 1. Dependency luar: enkripsi, penyimpanan file bukti, pengirim email.
	cipher, err := crypto.NewCipher(cfg.EncryptionKey)
	if err != nil {
		return nil, err
	}
	fileStorage := opts.Storage
	if fileStorage == nil {
		if fileStorage, err = newFileStorage(cfg); err != nil {
			return nil, err
		}
	}
	mail := opts.Mailer
	if mail == nil {
		if mail, err = newMailer(cfg); err != nil {
			return nil, err
		}
	}
	evidenceSigner := signedurl.New(cfg.SessionSecret, EvidenceLinkTTL, now)
	oauthProvider := opts.OAuth
	if oauthProvider == nil {
		oauthProvider = newOAuthProvider(cfg)
	}
	demoAccounts := []auth.DemoAccount{
		{Key: "mahasiswa", Label: "Masuk sebagai mahasiswa demo", Email: database.DemoAccounts.Student, Name: "Rina Ayu"},
		{Key: "konselor", Label: "Masuk sebagai konselor demo (Dewi)", Email: database.DemoAccounts.Counselor},
		{Key: "admin", Label: "Masuk sebagai admin unit demo", Email: database.DemoAccounts.Admin, Name: "Admin Demo", Admin: true},
	}

	// 2. Repository (akses database), satu per entity.
	facultyRepo := repository.NewFacultyRepository(db)
	counselorRepo := repository.NewCounselorRepository(db)
	scheduleRepo := repository.NewScheduleSlotRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	draftRepo := repository.NewReportDraftRepository(db)
	evidenceRepo := repository.NewEvidenceFileRepository(db)
	caseRepo := repository.NewCaseRepository(db)
	stageEventRepo := repository.NewCaseStageEventRepository(db)
	activityRepo := repository.NewCaseActivityRepository(db)
	witnessRepo := repository.NewWitnessRepository(db)
	conversationRepo := repository.NewConversationRepository(db)
	messageRepo := repository.NewMessageRepository(db)
	transactor := repository.NewTransactor(db) // menjalankan beberapa repository dalam satu transaksi

	// 3. Service (aturan bisnis). counselorSvc dibuat lebih dulu: fitur lain memakainya sebagai
	//    contracts.CounselorDirectory untuk membentuk data konselor + sisa kuota hari ini.
	counselorSvc := counselor.NewCounselorService(counselorRepo, scheduleRepo, now)
	facultySvc := faculty.NewFacultyService(facultyRepo, counselorRepo, counselorSvc)
	authSvc := auth.NewAuthService(
		auth.Config{
			EmailHMACKey: cfg.EmailHMACKey, AdminEmails: cfg.AdminEmails, AllowedEmailDomain: cfg.AllowedEmailDomain,
			SessionTTL: cfg.SessionTTL, FEBaseURL: cfg.FEBaseURL,
			DemoLogin: cfg.AuthDemoLogin, DemoAnyEmail: cfg.IsDevelopment(), DemoAccounts: demoAccounts,
		},
		auth.Deps{
			UserRepo: userRepo, SessionRepo: sessionRepo, CounselorRepo: counselorRepo, AuditRepo: auditRepo,
			Directory: counselorSvc, OAuth: oauthProvider, Tx: transactor, Cipher: cipher, Now: now,
		})
	witnessNotifier := witness.NewWitnessNotifier(mail, cfg.FEBaseURL)
	reportSvc := report.NewReportService(
		report.Config{CaseDeadline: cfg.CaseDeadline, WitnessLinkTTL: cfg.WitnessLinkTTL},
		report.Deps{
			DraftRepo: draftRepo, EvidenceRepo: evidenceRepo, FacultyRepo: facultyRepo, CounselorRepo: counselorRepo,
			CaseRepo: caseRepo, StageEventRepo: stageEventRepo, ActivityRepo: activityRepo, WitnessRepo: witnessRepo,
			ConversationRepo: conversationRepo, MessageRepo: messageRepo, Storage: fileStorage,
			Directory: counselorSvc, Notifier: witnessNotifier, Tx: transactor, Cipher: cipher, Now: now,
		})
	caseSvc := cases.NewCaseService(caseRepo, stageEventRepo, witnessRepo, counselorSvc)
	chatSvc := chat.NewChatService(conversationRepo, messageRepo, counselorRepo, counselorSvc, transactor, cipher, now)
	witnessSvc := witness.NewWitnessService(witnessRepo, activityRepo, transactor, cipher, now)
	ticketSvc := ticket.NewTicketService(ticket.Deps{
		CaseRepo: caseRepo, StageEventRepo: stageEventRepo, ActivityRepo: activityRepo, WitnessRepo: witnessRepo,
		EvidenceRepo: evidenceRepo, MessageRepo: messageRepo, AuditRepo: auditRepo, Tx: transactor,
		Cipher: cipher, Signer: evidenceSigner, Now: now,
	})
	scheduleSvc := schedule.NewScheduleService(schedule.Deps{
		CounselorRepo: counselorRepo, ScheduleRepo: scheduleRepo, CaseRepo: caseRepo, MessageRepo: messageRepo,
		AuditRepo: auditRepo, Tx: transactor, Cipher: cipher, Now: now,
	})
	settingsSvc := settings.NewSettingsService(counselorRepo, auditRepo, transactor, now)
	auditLogSvc := auditlog.NewAuditLogService(auditRepo)
	adminSvc := admin.NewAdminService(
		admin.Config{EmailHMACKey: cfg.EmailHMACKey, FEBaseURL: cfg.FEBaseURL},
		admin.Deps{
			CounselorRepo: counselorRepo, FacultyRepo: facultyRepo, UserRepo: userRepo, SessionRepo: sessionRepo,
			AuditRepo: auditRepo, Mailer: mail, Tx: transactor, Cipher: cipher, Now: now,
		})
	evidenceSvc := evidence.NewEvidenceService(evidenceRepo, caseRepo, auditRepo, fileStorage, cipher, evidenceSigner, now)

	// 4. Handler (HTTP).
	h := &handlers{
		auth: auth.NewAuthHandler(authSvc, auth.HandlerConfig{
			SessionCookieName: cfg.SessionCookieName,
			CookieSecure:      cfg.CookieSecure(),
			FEBaseURL:         cfg.FEBaseURL,
			DemoAccounts:      demoAccounts,
			DemoAnyEmail:      cfg.IsDevelopment(),
		}),
		faculty:   faculty.NewFacultyHandler(facultySvc),
		counselor: counselor.NewCounselorHandler(counselorSvc),
		report:    report.NewReportHandler(reportSvc),
		cases:     cases.NewCaseHandler(caseSvc),
		chat:      chat.NewChatHandler(chatSvc),
		witness:   witness.NewWitnessHandler(witnessSvc),
		ticket:    ticket.NewTicketHandler(ticketSvc),
		schedule:  schedule.NewScheduleHandler(scheduleSvc),
		settings:  settings.NewSettingsHandler(settingsSvc),
		auditLog:  auditlog.NewAuditLogHandler(auditLogSvc),
		admin:     admin.NewAdminHandler(adminSvc),
		evidence:  evidence.NewEvidenceHandler(evidenceSvc),
		protected: middlewares.Protected(authSvc, cfg.SessionCookieName),
	}

	// 5. Aplikasi Fiber. Semua error dari handler diubah menjadi JSON oleh ErrorHandler.
	app := fiber.New(fiber.Config{
		AppName:      "SATUARA API",
		ErrorHandler: middlewares.ErrorHandler,
		BodyLimit:    BodyLimit,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
		// IP klien diambil dari X-Forwarded-For HANYA bila request datang dari proxy tepercaya
		// (proxy Next.js / reverse proxy). Selain itu header tersebut diabaikan (tidak bisa dipalsukan).
		TrustProxy:       true,
		TrustProxyConfig: fiber.TrustProxyConfig{Proxies: cfg.TrustedProxies},
		ProxyHeader:      fiber.HeaderXForwardedFor,
	})

	// 6. Middleware global: cegah server mati saat panic, request id, header keamanan, CORS, log request.
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(helmet.New(helmet.Config{
		// API hanya mengembalikan JSON; halaman login simulasi memasang CSP-nya sendiri.
		CrossOriginResourcePolicy: "same-site",
		ReferrerPolicy:            "no-referrer",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowCredentials: true,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", middlewares.APIKeyHeader},
		AllowMethods:     []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete},
		ExposeHeaders:    []string{"X-API-Version", "Deprecation", "Sunset", fiber.HeaderRetryAfter},
	}))
	app.Use(requestLogger)

	// 7. Route per versi API (lihat routes.go).
	registerRoutes(app, cfg, h)

	return &App{Fiber: app, Auth: authSvc}, nil
}

// RunSessionCleanup menghapus sesi kedaluwarsa setiap jam. Goroutine berhenti saat ctx dibatalkan
// (server dimatikan).
func (a *App) RunSessionCleanup(ctx context.Context) {
	go func() {
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := a.Auth.CleanupExpired(ctx); err != nil {
					slog.Warn("cleanup sessions", "err", err)
				}
			}
		}
	}()
}

// requestLogger mencatat method, path (tanpa query: bisa memuat token), status, dan durasi.
func requestLogger(c fiber.Ctx) error {
	start := time.Now()
	err := c.Next()
	status := c.Response().StatusCode()
	if err != nil {
		if e, ok := err.(*fiber.Error); ok {
			status = e.Code
		}
	}
	slog.Info("request",
		"id", requestid.FromContext(c),
		"method", c.Method(),
		"path", redactPath(c.Path()),
		"status", status,
		"ms", time.Since(start).Milliseconds(),
		"client", middlewares.DeviceFrom(c).Client,
	)
	return err
}

// redactPath menyembunyikan token saksi di log.
func redactPath(p string) string {
	const marker = "/witness/sign/"
	if i := strings.Index(p, marker); i >= 0 {
		return p[:i+len(marker)] + "***"
	}
	return p
}

// newFileStorage memilih tempat file bukti. CLOUDINARY_URL kosong hanya mungkin di development
// (config.LoadConfig menolaknya di production). Nilai CLOUDINARY_URL tidak pernah dicetak.
func newFileStorage(cfg *config.Config) (contracts.FileStorage, error) {
	if cfg.CloudinaryURL == "" {
		slog.Warn("penyimpanan bukti: folder lokal (CLOUDINARY_URL kosong)", "dir", cfg.UploadDir)
		return storage.NewLocalStorage(cfg.UploadDir)
	}
	slog.Info("penyimpanan bukti: Cloudinary", "folder", cfg.CloudinaryFolder)
	return storage.NewCloudinaryStorage(cfg.CloudinaryURL, cfg.CloudinaryFolder)
}

// newMailer memilih pengirim email: SMTP bila SMTP_HOST diisi, selain itu dicetak ke log.
func newMailer(cfg *config.Config) (contracts.Mailer, error) {
	if cfg.SMTPHost == "" {
		slog.Warn("email: SMTP_HOST kosong, email (termasuk link saksi) hanya dicetak ke log")
		return mailer.LogMailer{}, nil
	}
	m, err := mailer.NewSMTPMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom)
	if err != nil {
		return nil, fmt.Errorf("smtp mailer: %w", err)
	}
	return m, nil
}

// newOAuthProvider membuat login Google. Tanpa GOOGLE_CLIENT_ID (hanya mungkin di development,
// config.LoadConfig menolaknya di production) → nil: /auth/oauth/login mengarahkan ke
// /login?error=oauth_unavailable. Client secret tidak pernah dicetak.
func newOAuthProvider(cfg *config.Config) contracts.OAuthProvider {
	if !cfg.OAuthEnabled() {
		slog.Warn("login Google: GOOGLE_CLIENT_ID kosong, hanya akun demo yang bisa dipakai")
		return nil
	}
	slog.Info("login Google aktif", "redirect_url", cfg.OAuthRedirectURL, "allowed_domain", cfg.AllowedEmailDomain)
	return oauth.NewGoogleProvider(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.OAuthRedirectURL)
}
