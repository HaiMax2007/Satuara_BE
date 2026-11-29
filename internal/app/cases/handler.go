package cases

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// CaseHandler menerima request HTTP tracker kasus, memanggil service, lalu membalas JSON.
type CaseHandler struct {
	svc contracts.CaseService
}

func NewCaseHandler(svc contracts.CaseService) *CaseHandler {
	return &CaseHandler{svc: svc}
}

// GetMine: GET /api/v1/cases
func (h *CaseHandler) GetMine(c fiber.Ctx) error {
	res, err := h.svc.GetMyCases(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// GetByCode: GET /api/v1/cases/:code
func (h *CaseHandler) GetByCode(c fiber.Ctx) error {
	res, err := h.svc.GetMyCase(c.Context(), middlewares.MustActor(c), c.Params("code"))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
