package settings

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// SettingsHandler menerima request HTTP pengaturan konselor, memanggil service, lalu membalas JSON.
type SettingsHandler struct {
	svc contracts.SettingsService
}

func NewSettingsHandler(svc contracts.SettingsService) *SettingsHandler {
	return &SettingsHandler{svc: svc}
}

// Get: GET /api/v1/counselor/settings
func (h *SettingsHandler) Get(c fiber.Ctx) error {
	res, err := h.svc.GetSettings(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// Update: PUT /api/v1/counselor/settings (data lengkap, bukan parsial)
func (h *SettingsHandler) Update(c fiber.Ctx) error {
	var req dto.CounselorSettings
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.UpdateSettings(c.Context(), middlewares.MustActor(c), req)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
