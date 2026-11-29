package counselor

import "github.com/gofiber/fiber/v3"

// RegisterRoutes mendaftarkan URL profil konselor (F7). Butuh login (data internal kampus), semua peran.
func RegisterRoutes(router fiber.Router, handler *CounselorHandler, protected fiber.Handler) {
	router.Get("/counselors/:id", protected, handler.GetByID)
}
