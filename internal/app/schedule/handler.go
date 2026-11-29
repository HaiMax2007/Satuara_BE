package schedule

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// ScheduleHandler menerima request HTTP jadwal konselor, memanggil service, lalu membalas JSON.
type ScheduleHandler struct {
	svc contracts.ScheduleService
}

func NewScheduleHandler(svc contracts.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{svc: svc}
}

// GetWeek: GET /api/v1/counselor/schedule?weekStart=YYYY-MM-DD (kosong = minggu aktif)
func (h *ScheduleHandler) GetWeek(c fiber.Ctx) error {
	res, err := h.svc.GetWeek(c.Context(), middlewares.MustActor(c), c.Query("weekStart"))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// UpdateSlot: PUT /api/v1/counselor/schedule/slots/:id {status, caseCode, mode, note}
func (h *ScheduleHandler) UpdateSlot(c fiber.Ctx) error {
	var req dto.SlotUpdate
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.UpdateSlot(c.Context(), middlewares.MustActor(c), c.Params("id"), req)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
