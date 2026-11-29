package auditlog

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// AuditLogHandler menerima request HTTP log akses, memanggil service, lalu membalas JSON.
type AuditLogHandler struct {
	svc contracts.AuditLogService
}

func NewAuditLogHandler(svc contracts.AuditLogService) *AuditLogHandler {
	return &AuditLogHandler{svc: svc}
}

// GetMine: GET /api/v1/counselor/audit-log
func (h *AuditLogHandler) GetMine(c fiber.Ctx) error {
	res, err := h.svc.GetMyAuditLog(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
