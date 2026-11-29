package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
	"satuara_be/pkg/validator"
)

// DemoAccount adalah satu tombol di halaman akun demo (data SIMULASI, email fiktif).
type DemoAccount struct {
	Key   string // nilai form "preset", mis. "konselor"
	Label string // teks tombol
	Email string
	Name  string // hanya untuk inisial
	Admin bool   // berperan admin (hanya lewat jalur demo)
}

// Config adalah pengaturan auth dari env (dioper dari server).
type Config struct {
	EmailHMACKey       []byte
	AdminEmails        []string
	AllowedEmailDomain string // email boleh login: domain ini atau subdomainnya
	SessionTTL         time.Duration
	FEBaseURL          string // tujuan redirect setelah login

	DemoLogin    bool          // AUTH_DEMO_LOGIN: halaman akun demo aktif
	DemoAnyEmail bool          // development: halaman demo menerima email bebas (E2E & integration test)
	DemoAccounts []DemoAccount // akun demo yang boleh dipakai saat DemoAnyEmail=false
}

// Deps mengumpulkan dependency service auth.
type Deps struct {
	UserRepo      contracts.UserRepository
	SessionRepo   contracts.SessionRepository
	CounselorRepo contracts.CounselorRepository
	AuditRepo     contracts.AuditLogRepository
	Directory     contracts.CounselorDirectory // data konselor untuk /auth/me
	OAuth         contracts.OAuthProvider      // nil = login Google belum dikonfigurasi (development)
	Tx            contracts.Transactor
	Cipher        *crypto.Cipher // mengenkripsi cookie flow OAuth
	Now           func() time.Time
}

// authService dibagi dua file: service.go (sesi, peran, akun demo) dan oauth.go (login Google).
type authService struct {
	cfg Config
	Deps
}

// NewAuthService membuat service login. Dependency dioper dari server (dependency injection).
func NewAuthService(cfg Config, deps Deps) contracts.AuthService {
	return &authService{cfg: cfg, Deps: deps}
}

func (s *authService) DemoEnabled() bool {
	return s.cfg.DemoLogin
}

// DemoLogin: di production hanya akun demo (preset) yang diterima, jadi tidak ada yang bisa mengetik
// email admin sungguhan di halaman ini.
func (s *authService) DemoLogin(ctx context.Context, req dto.LoginRequest) (*dto.LoginResult, error) {
	if !s.cfg.DemoLogin {
		return nil, errx.ErrDemoLoginDisabled
	}
	email := validator.NormalizeEmail(req.Email)
	i := slices.IndexFunc(s.cfg.DemoAccounts, func(d DemoAccount) bool { return d.Email == email })
	if i < 0 && !s.cfg.DemoAnyEmail {
		return nil, errx.Field("email", "Pilih salah satu akun demo.")
	}
	demoAdmin := i >= 0 && s.cfg.DemoAccounts[i].Admin
	return s.createSession(ctx, loginInput{
		email: email, name: req.Name, next: req.Next, device: req.Device,
		demoAdmin: demoAdmin, audit: "Masuk lewat akun demo (simulasi)",
	})
}

// loginInput adalah identitas yang sudah dipercaya (dari ID token Google, atau akun demo).
type loginInput struct {
	email, name, next string
	device            dto.Device
	demoAdmin         bool // akun admin demo (hanya jalur demo)
	audit             string
}

// createSession menentukan peran, membuat/memperbarui akun, lalu membuat sesi BARU untuk perangkat ini.
// Sesi lama di perangkat yang sama dihapus, jadi satu perangkat hanya punya satu sesi aktif.
func (s *authService) createSession(ctx context.Context, in loginInput) (*dto.LoginResult, error) {
	if !validator.IsEmail(in.email) {
		return nil, errx.ErrInvalidLoginEmail
	}
	if in.device.ID == "" {
		return nil, errx.ErrUnauthorized
	}
	emailHMAC := crypto.HMACHex(s.cfg.EmailHMACKey, in.email)
	now := s.Now()
	token, err := crypto.RandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("session token: %w", err)
	}
	res := &dto.LoginResult{Token: token, ExpiresAt: now.Add(s.cfg.SessionTTL)}

	err = s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		role, counselorID, initials, err := s.resolveRole(ctx, in, emailHMAC)
		if err != nil {
			return err
		}
		res.Role = role

		user, err := s.UserRepo.FindByEmailHMAC(ctx, emailHMAC)
		if errors.Is(err, errx.ErrNotFound) {
			user = entity.NewUser(emailHMAC, now) // login pertama
		} else if err != nil {
			return err
		}
		user.ApplyLogin(role, counselorID, initials, now)
		if err := s.UserRepo.Save(ctx, user); err != nil {
			return err
		}

		if err := s.SessionRepo.DeleteByDevice(ctx, in.device.ID); err != nil {
			return err
		}
		session := entity.NewSession(crypto.SHA256Hex(token), user.ID, in.device.ID, in.device.Label, res.ExpiresAt, now)
		if err := s.SessionRepo.Create(ctx, session); err != nil {
			return err
		}
		actor := dto.Actor{UserID: user.ID, Role: role, Device: in.device}
		return s.AuditRepo.Create(ctx, actor.NewAuditLog(in.audit, "", now))
	})
	if err != nil {
		return nil, err
	}
	res.RedirectURL = s.cfg.FEBaseURL + landingPath(res.Role, in.next)
	return res, nil
}

// resolveRole: email harus ub.ac.id / subdomainnya, lalu admin (ADMIN_EMAILS) → akun konselor
// (diundang → aktif saat login pertama, nonaktif ditolak) → selain itu mahasiswa (pelapor).
func (s *authService) resolveRole(ctx context.Context, in loginInput, emailHMAC string) (role, counselorID, initials string, err error) {
	if !validator.HasEmailDomain(in.email, s.cfg.AllowedEmailDomain) {
		return "", "", "", errx.ErrDomainNotAllowed
	}
	if in.demoAdmin || slices.Contains(s.cfg.AdminEmails, in.email) {
		return enums.RoleAdmin, "", entity.Initials(in.name, in.email), nil
	}

	c, err := s.CounselorRepo.FindByEmailHMAC(ctx, emailHMAC)
	switch {
	case err == nil:
		switch c.Status {
		case enums.CounselorNonaktif:
			return "", "", "", errx.ErrCounselorDeactivated
		case enums.CounselorDiundang:
			c.Status = enums.CounselorAktif
			c.UpdatedAt = s.Now()
			if err := s.CounselorRepo.Update(ctx, c); err != nil {
				return "", "", "", err
			}
		}
		return enums.RoleKonselor, c.ID, entity.Initials(c.Name, in.email), nil
	case !errors.Is(err, errx.ErrNotFound):
		return "", "", "", err
	}
	return enums.RoleMahasiswa, "", entity.Initials(in.name, in.email), nil
}

// landingPath: konselor → /konselor, admin → /admin, mahasiswa → next.
func landingPath(role, next string) string {
	switch role {
	case enums.RoleKonselor:
		return "/konselor"
	case enums.RoleAdmin:
		return "/admin"
	default:
		return SafeNextPath(next, DefaultNext)
	}
}

// Resolve: sesi hanya sah di perangkat tempat login (device key harus sama).
func (s *authService) Resolve(ctx context.Context, token string, dev dto.Device) (*dto.Actor, error) {
	hash := crypto.SHA256Hex(token)
	session, user, err := s.SessionRepo.FindValid(ctx, hash, s.Now())
	if err != nil {
		return nil, err // errx.ErrUnauthorized
	}
	if dev.ID == "" || session.DeviceID != dev.ID {
		return nil, errx.ErrUnauthorized
	}
	if user.Role == enums.RoleKonselor && !user.IsCounselor() {
		return nil, errx.ErrUnauthorized
	}
	a := &dto.Actor{UserID: user.ID, Role: user.Role, Initials: user.Initials, SessionHash: hash, Device: dev}
	if user.CounselorID != nil {
		a.CounselorID = *user.CounselorID
	}
	return a, nil
}

func (s *authService) Me(ctx context.Context, a dto.Actor) (*dto.SessionUser, error) {
	res := &dto.SessionUser{ID: a.UserID, Role: a.Role, Initials: a.Initials}
	if a.IsCounselor() {
		counselors, err := s.Directory.SummariesByID(ctx, []string{a.CounselorID})
		if err != nil {
			return nil, err
		}
		c := counselors[a.CounselorID]
		res.Counselor = &c
	}
	return res, nil
}

func (s *authService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.SessionRepo.Delete(ctx, crypto.SHA256Hex(token))
}

func (s *authService) RevokeOthers(ctx context.Context, a dto.Actor) error {
	return s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.SessionRepo.DeleteOthers(ctx, a.UserID, a.Device.ID); err != nil {
			return err
		}
		return s.AuditRepo.Create(ctx, a.NewAuditLog("Mengeluarkan sesi di perangkat lain", "", s.Now()))
	})
}

func (s *authService) CleanupExpired(ctx context.Context) error {
	return s.SessionRepo.DeleteExpired(ctx, s.Now())
}
