package evidence

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL unduh bukti. Butuh login sebagai konselor + signed URL yang masih berlaku.
func RegisterRoutes(router fiber.Router, handler *EvidenceHandler, protected fiber.Handler) {
	router.Get("/files/evidence/:id", protected, middlewares.CounselorOnly, handler.Download)
}
