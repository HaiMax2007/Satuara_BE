package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
)

// inviteTimeout membatasi waktu kirim email undangan konselor.
const inviteTimeout = 30 * time.Second

// Config adalah pengaturan admin dari env (dioper dari server).
type Config struct {
	EmailHMACKey []byte
	FEBaseURL    string // tautan login di email undangan
}

// Deps mengumpulkan dependency service admin.
type Deps struct {
	CounselorRepo contracts.CounselorRepository
	FacultyRepo   contracts.FacultyRepository
	UserRepo      contracts.UserRepository
	SessionRepo   contracts.SessionRepository // cabut sesi konselor yang dinonaktifkan
	AuditRepo     contracts.AuditLogRepository
	Mailer        contracts.Mailer
	Tx            contracts.Transactor
	Cipher        *crypto.Cipher // email konselor disimpan terenkripsi
	Now           func() time.Time
}

type adminService struct {
	cfg Config
	Deps
}

// NewAdminService membuat service admin. Dependency dioper dari server (dependency injection).
func NewAdminService(cfg Config, deps Deps) contracts.AdminService {
	return &adminService{cfg: cfg, Deps: deps}
}

func (s *adminService) GetCounselorAccounts(ctx context.Context) ([]dto.CounselorAccount, error) {
	list, err := s.CounselorRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]dto.CounselorAccount, 0, len(list))
	for i := range list {
		acc, err := s.account(&list[i])
		if err != nil {
			return nil, err
		}
		res = append(res, acc)
	}
	return res, nil
}

// CreateCounselor: validasi isian (dto.NewCounselorInput.Validate) dan cek unit penempatan di database
// digabung, supaya form admin menerima SEMUA field yang salah sekaligus. Email undangan dikirim setelah commit.
func (s *adminService) CreateCounselor(ctx context.Context, a dto.Actor, in dto.NewCounselorInput) (*dto.CounselorAccount, error) {
	if err := s.validateNewCounselor(ctx, &in); err != nil {
		return nil, err
	}

	emailEnc, err := s.Cipher.EncryptString(in.Email)
	if err != nil {
		return nil, fmt.Errorf("encrypt counselor email: %w", err)
	}
	suffix, err := crypto.RandomHex(6)
	if err != nil {
		return nil, fmt.Errorf("counselor id: %w", err)
	}
	emailHMAC := crypto.HMACHex(s.cfg.EmailHMACKey, in.Email)
	c := entity.NewCounselor("k-"+suffix, in.Name, in.FacultyID, emailEnc, emailHMAC, enums.CounselorDiundang,
		in.DailyQuota, s.Now())

	err = s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		// Cek lebih dulu supaya pesan jelas; unique index tetap menjaga bila dua admin menambah bersamaan.
		_, err := s.CounselorRepo.FindByEmailHMAC(ctx, emailHMAC)
		if err == nil {
			return errx.ErrEmailTaken
		}
		if !errors.Is(err, errx.ErrNotFound) {
			return err
		}
		if err := s.CounselorRepo.Create(ctx, c); err != nil {
			return err // errx.ErrEmailTaken bila bentrok
		}
		return s.AuditRepo.Create(ctx, a.NewAuditLog("Menambahkan akun konselor "+c.Name, c.ID, s.Now()))
	})
	if err != nil {
		return nil, err
	}
	s.sendInvite(ctx, in.Email, c.Name, c.Unit)
	res := dto.NewCounselorAccount(c, in.Email)
	return &res, nil
}

func (s *adminService) SetCounselorStatus(ctx context.Context, a dto.Actor, id, status string) (*dto.CounselorAccount, error) {
	var c *entity.Counselor
	err := s.Tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		c, err = s.CounselorRepo.FindByIDForUpdate(ctx, id)
		if errors.Is(err, errx.ErrNotFound) {
			return errx.ErrCounselorAccountNotFound
		}
		if err != nil {
			return err
		}
		next := status
		if status == enums.CounselorAktif && c.Status == enums.CounselorDiundang {
			next = enums.CounselorDiundang // aktif sendiri saat login pertama
		}
		if next == c.Status {
			return nil
		}
		c.Status = next
		c.UpdatedAt = s.Now()
		if err := s.CounselorRepo.Update(ctx, c); err != nil {
			return err
		}

		action := "Mengaktifkan akun konselor " + c.Name
		if next == enums.CounselorNonaktif {
			action = "Menonaktifkan akun konselor " + c.Name
			if err := s.revokeSessions(ctx, c.ID); err != nil {
				return err
			}
		}
		return s.AuditRepo.Create(ctx, a.NewAuditLog(action, c.ID, s.Now()))
	})
	if err != nil {
		return nil, err
	}
	acc, err := s.account(c)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

// validateNewCounselor merapikan & memeriksa isian, lalu menambahkan pesan "facultyId" bila unit
// penempatan tidak ada di database.
func (s *adminService) validateNewCounselor(ctx context.Context, in *dto.NewCounselorInput) error {
	fields := map[string]string{}
	if err := in.Validate(); err != nil {
		de, ok := errx.As(err)
		if !ok {
			return err
		}
		maps.Copy(fields, de.Fields)
	}
	if in.FacultyID != "" && in.FacultyID != enums.ULTKSPFacultyID {
		_, err := s.FacultyRepo.FindByID(ctx, in.FacultyID)
		if errors.Is(err, errx.ErrNotFound) {
			fields["facultyId"] = "Unit penempatan tidak dikenal."
		} else if err != nil {
			return err
		}
	}
	if len(fields) > 0 {
		return errx.Validation(fields)
	}
	return nil
}

// revokeSessions mencabut semua sesi login konselor (konselor yang belum pernah login tidak punya sesi).
func (s *adminService) revokeSessions(ctx context.Context, counselorID string) error {
	u, err := s.UserRepo.FindByCounselorID(ctx, counselorID)
	if errors.Is(err, errx.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.SessionRepo.DeleteByUser(ctx, u.ID)
}

// account mendekripsi email konselor lalu membentuk dto.CounselorAccount.
func (s *adminService) account(c *entity.Counselor) (dto.CounselorAccount, error) {
	email, err := s.Cipher.DecryptString(c.EmailEnc)
	if err != nil {
		return dto.CounselorAccount{}, fmt.Errorf("decrypt counselor email: %w", err)
	}
	return dto.NewCounselorAccount(c, email), nil
}

// sendInvite mengirim email undangan di goroutine (selesai setelah satu percobaan, maks. 30 detik).
func (s *adminService) sendInvite(ctx context.Context, email, name, unit string) {
	ctx = context.WithoutCancel(ctx)
	go func() {
		sendCtx, cancel := context.WithTimeout(ctx, inviteTimeout)
		defer cancel()
		err := s.Mailer.Send(sendCtx, contracts.Mail{
			To:      email,
			Subject: "Undangan sebagai konselor · SATUARA",
			Text: "Halo " + name + ",\n\nKamu diundang sebagai konselor " + unit + " di SATUARA, kanal pelaporan & " +
				"pendampingan kekerasan seksual di Universitas Brawijaya.\n\nMasuk lewat " + s.cfg.FEBaseURL +
				"/login memakai SSO UB dengan email ini. Akunmu aktif otomatis saat pertama kali masuk.\n\n" +
				"Salam,\nAdmin Unit SATUARA\n",
		})
		if err != nil {
			slog.Error("send counselor invite", "to", entity.MaskEmail(email), "err", err)
		}
	}()
}
