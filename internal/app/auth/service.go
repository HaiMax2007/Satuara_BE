package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
	"satuara_be/pkg/validator"
)

// StudentEmailDomain adalah domain email mahasiswa UB.
const StudentEmailDomain = "@student.ub.ac.id"

// Config adalah pengaturan auth dari env (dioper dari server).
type Config struct {
	EmailHMACKey []byte
	AdminEmails  []string
	SessionTTL   time.Duration
}

type authService struct {
	cfg           Config
	userRepo      contracts.UserRepository
	sessionRepo   contracts.SessionRepository
	counselorRepo contracts.CounselorRepository
	auditRepo     contracts.AuditLogRepository
	directory     contracts.CounselorDirectory // data konselor untuk /auth/me
	tx            contracts.Transactor
	now           func() time.Time
}

// NewAuthService membuat service login. Dependency dioper dari server (dependency injection).
func NewAuthService(
	cfg Config,
	userRepo contracts.UserRepository,
	sessionRepo contracts.SessionRepository,
	counselorRepo contracts.CounselorRepository,
	auditRepo contracts.AuditLogRepository,
	directory contracts.CounselorDirectory,
	tx contracts.Transactor,
	now func() time.Time,
) contracts.AuthService {
	return &authService{cfg: cfg, userRepo: userRepo, sessionRepo: sessionRepo, counselorRepo: counselorRepo,
		auditRepo: auditRepo, directory: directory, tx: tx, now: now}
}

// Login: urutan peran ADMIN_EMAILS → akun konselor (diundang/aktif) → email mahasiswa UB → ditolak.
func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResult, error) {
	email := validator.NormalizeEmail(req.Email)
	if !validator.IsEmail(email) {
		return nil, errx.ErrInvalidLoginEmail
	}
	if req.Device.ID == "" {
		return nil, errx.ErrUnauthorized
	}
	emailHMAC := crypto.HMACHex(s.cfg.EmailHMACKey, email)
	now := s.now()

	token, err := crypto.RandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("session token: %w", err)
	}
	res := &dto.LoginResult{Token: token, ExpiresAt: now.Add(s.cfg.SessionTTL)}

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		role, counselorID, initials, err := s.resolveRole(ctx, email, emailHMAC, req.Name)
		if err != nil {
			return err
		}
		res.Role = role

		user, err := s.userRepo.FindByEmailHMAC(ctx, emailHMAC)
		if errors.Is(err, errx.ErrNotFound) {
			user = entity.NewUser(emailHMAC, now) // login pertama
		} else if err != nil {
			return err
		}
		user.ApplyLogin(role, counselorID, initials, now)
		if err := s.userRepo.Save(ctx, user); err != nil {
			return err
		}

		// Satu perangkat = satu sesi aktif: sesi lama di perangkat ini dihapus dulu.
		if err := s.sessionRepo.DeleteByDevice(ctx, req.Device.ID); err != nil {
			return err
		}
		session := entity.NewSession(crypto.SHA256Hex(token), user.ID, req.Device.ID, req.Device.Label, res.ExpiresAt, now)
		if err := s.sessionRepo.Create(ctx, session); err != nil {
			return err
		}
		actor := dto.Actor{UserID: user.ID, Role: role, Device: req.Device}
		return s.auditRepo.Create(ctx, actor.NewAuditLog("Masuk lewat SSO UB (simulasi)", "", now))
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// resolveRole menentukan peran dari email. Login SSO pertama mengaktifkan akun konselor "diundang".
func (s *authService) resolveRole(ctx context.Context, email, emailHMAC, name string) (role, counselorID, initials string, err error) {
	if slices.Contains(s.cfg.AdminEmails, email) {
		return enums.RoleAdmin, "", entity.Initials(name, email), nil
	}

	c, err := s.counselorRepo.FindByEmailHMAC(ctx, emailHMAC)
	switch {
	case err == nil:
		switch c.Status {
		case enums.CounselorNonaktif:
			return "", "", "", errx.ErrCounselorDeactivated
		case enums.CounselorDiundang:
			c.Status = enums.CounselorAktif
			c.UpdatedAt = s.now()
			if err := s.counselorRepo.Update(ctx, c); err != nil {
				return "", "", "", err
			}
		}
		return enums.RoleKonselor, c.ID, entity.Initials(c.Name, email), nil
	case !errors.Is(err, errx.ErrNotFound):
		return "", "", "", err
	}

	if strings.HasSuffix(email, StudentEmailDomain) {
		return enums.RoleMahasiswa, "", entity.Initials(name, email), nil
	}
	return "", "", "", errx.ErrLoginRejected
}

// Resolve: sesi hanya sah di perangkat tempat login (device key harus sama).
func (s *authService) Resolve(ctx context.Context, token string, dev dto.Device) (*dto.Actor, error) {
	hash := crypto.SHA256Hex(token)
	session, user, err := s.sessionRepo.FindValid(ctx, hash, s.now())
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
		counselors, err := s.directory.SummariesByID(ctx, []string{a.CounselorID})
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
	return s.sessionRepo.Delete(ctx, crypto.SHA256Hex(token))
}

func (s *authService) RevokeOthers(ctx context.Context, a dto.Actor) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.sessionRepo.DeleteOthers(ctx, a.UserID, a.Device.ID); err != nil {
			return err
		}
		return s.auditRepo.Create(ctx, a.NewAuditLog("Mengeluarkan sesi di perangkat lain", "", s.now()))
	})
}

func (s *authService) CleanupExpired(ctx context.Context) error {
	return s.sessionRepo.DeleteExpired(ctx, s.now())
}
