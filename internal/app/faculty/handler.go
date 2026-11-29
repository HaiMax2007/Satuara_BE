package faculty

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/pkg/response"
)

// FacultyHandler menerima request HTTP fakultas, memanggil service, lalu membalas JSON.
type FacultyHandler struct {
	svc contracts.FacultyService
}

func NewFacultyHandler(svc contracts.FacultyService) *FacultyHandler {
	return &FacultyHandler{svc: svc}
}

// GetAll: GET /api/v1/faculties
func (h *FacultyHandler) GetAll(c fiber.Ctx) error {
	res, err := h.svc.GetFaculties(c.Context())
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// GetCounselors: GET /api/v1/faculties/:id/counselors
func (h *FacultyHandler) GetCounselors(c fiber.Ctx) error {
	res, err := h.svc.GetFacultyCounselors(c.Context(), c.Params("id"))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
