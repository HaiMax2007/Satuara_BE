package cases

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL tracker kasus (F11). Semua butuh login sebagai mahasiswa.
func RegisterRoutes(router fiber.Router, handler *CaseHandler, protected fiber.Handler) {
	cases := router.Group("/cases")
	cases.Get("/", protected, middlewares.StudentOnly, handler.GetMine)
	cases.Get("/:code", protected, middlewares.StudentOnly, handler.GetByCode)
}
