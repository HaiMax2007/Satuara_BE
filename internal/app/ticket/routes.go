package ticket

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL tiket konselor. Semua butuh login sebagai konselor.
// "/summary" didaftarkan sebelum "/:code", kalau tidak akan dianggap sebagai :code.
func RegisterRoutes(router fiber.Router, handler *TicketHandler, protected fiber.Handler) {
	counselor := middlewares.CounselorOnly

	tickets := router.Group("/counselor/tickets")
	tickets.Get("/summary", protected, counselor, handler.Summary)
	tickets.Get("/", protected, counselor, handler.GetAll)
	tickets.Get("/:code", protected, counselor, handler.GetByCode)
	tickets.Patch("/:code/stage", protected, counselor, handler.UpdateStage)
}
