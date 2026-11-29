package auditlog

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL log akses. Butuh login sebagai konselor (halaman Pengaturan FE).
func RegisterRoutes(router fiber.Router, handler *AuditLogHandler, protected fiber.Handler) {
	router.Get("/counselor/audit-log", protected, middlewares.CounselorOnly, handler.GetMine)
}
