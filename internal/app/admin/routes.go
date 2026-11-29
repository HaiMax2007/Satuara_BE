package admin

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL admin unit. Semua butuh login sebagai admin.
func RegisterRoutes(router fiber.Router, handler *AdminHandler, protected fiber.Handler) {
	counselors := router.Group("/admin/counselors")
	counselors.Get("/", protected, middlewares.AdminOnly, handler.GetAll)
	counselors.Post("/", protected, middlewares.AdminOnly, handler.Create)
	counselors.Patch("/:id", protected, middlewares.AdminOnly, handler.SetStatus)
}
