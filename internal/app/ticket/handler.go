package ticket

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// TicketHandler menerima request HTTP tiket konselor, memanggil service, lalu membalas JSON.
type TicketHandler struct {
	svc contracts.TicketService
}

func NewTicketHandler(svc contracts.TicketService) *TicketHandler {
	return &TicketHandler{svc: svc}
}

// Summary: GET /api/v1/counselor/tickets/summary
func (h *TicketHandler) Summary(c fiber.Ctx) error {
	res, err := h.svc.GetSummary(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// GetAll: GET /api/v1/counselor/tickets?stage=divalidasi
func (h *TicketHandler) GetAll(c fiber.Ctx) error {
	res, err := h.svc.GetTickets(c.Context(), middlewares.MustActor(c), c.Query("stage"))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// GetByCode: GET /api/v1/counselor/tickets/:code
func (h *TicketHandler) GetByCode(c fiber.Ctx) error {
	res, err := h.svc.GetTicket(c.Context(), middlewares.MustActor(c), c.Params("code"), middlewares.VersionFrom(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// UpdateStage: PATCH /api/v1/counselor/tickets/:code/stage {stage}
func (h *TicketHandler) UpdateStage(c fiber.Ctx) error {
	var req dto.StageUpdate
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.UpdateStage(c.Context(), middlewares.MustActor(c), c.Params("code"), req.Stage, middlewares.VersionFrom(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
