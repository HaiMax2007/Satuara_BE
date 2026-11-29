package counselor

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/pkg/response"
)

// CounselorHandler menerima request HTTP profil konselor, memanggil service, lalu membalas JSON.
type CounselorHandler struct {
	svc contracts.CounselorService
}

func NewCounselorHandler(svc contracts.CounselorService) *CounselorHandler {
	return &CounselorHandler{svc: svc}
}

// GetByID: GET /api/v1/counselors/:id
func (h *CounselorHandler) GetByID(c fiber.Ctx) error {
	res, err := h.svc.GetCounselor(c.Context(), c.Params("id"))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
