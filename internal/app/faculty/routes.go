package faculty

import "github.com/gofiber/fiber/v3"

// RegisterRoutes mendaftarkan URL fakultas (F6). Butuh login (data internal kampus), semua peran.
func RegisterRoutes(router fiber.Router, handler *FacultyHandler, protected fiber.Handler) {
	faculties := router.Group("/faculties")
	faculties.Get("/", protected, handler.GetAll)
	faculties.Get("/:id/counselors", protected, handler.GetCounselors)
}
