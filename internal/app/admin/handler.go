package admin

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// AdminHandler menerima request HTTP kelola akun konselor, memanggil service, lalu membalas JSON.
type AdminHandler struct {
	svc contracts.AdminService
}

func NewAdminHandler(svc contracts.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

// GetAll: GET /api/v1/admin/counselors
func (h *AdminHandler) GetAll(c fiber.Ctx) error {
	res, err := h.svc.GetCounselorAccounts(c.Context())
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// Create: POST /api/v1/admin/counselors {name, email, facultyId, dailyQuota} → 201
// Validasi dilakukan service (sebagian butuh database: unit penempatan harus ada).
func (h *AdminHandler) Create(c fiber.Ctx) error {
	var req dto.NewCounselorInput
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	res, err := h.svc.CreateCounselor(c.Context(), middlewares.MustActor(c), req)
	if err != nil {
		return err
	}
	return response.Created(c, res)
}

// SetStatus: PATCH /api/v1/admin/counselors/:id {status: aktif | nonaktif}
func (h *AdminHandler) SetStatus(c fiber.Ctx) error {
	var req dto.CounselorStatusUpdate
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.SetCounselorStatus(c.Context(), middlewares.MustActor(c), c.Params("id"), req.Status)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
