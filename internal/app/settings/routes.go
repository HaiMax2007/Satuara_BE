package settings

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL pengaturan konselor. Semua butuh login sebagai konselor.
func RegisterRoutes(router fiber.Router, handler *SettingsHandler, protected fiber.Handler) {
	settings := router.Group("/counselor/settings")
	settings.Get("/", protected, middlewares.CounselorOnly, handler.Get)
	settings.Put("/", protected, middlewares.CounselorOnly, handler.Update)
}
