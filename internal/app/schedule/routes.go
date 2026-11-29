package schedule

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL jadwal konselor. Semua butuh login sebagai konselor.
func RegisterRoutes(router fiber.Router, handler *ScheduleHandler, protected fiber.Handler) {
	schedule := router.Group("/counselor/schedule")
	schedule.Get("/", protected, middlewares.CounselorOnly, handler.GetWeek)
	schedule.Put("/slots/:id", protected, middlewares.CounselorOnly, handler.UpdateSlot)
}
