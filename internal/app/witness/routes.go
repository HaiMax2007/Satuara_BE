package witness

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL halaman saksi (F9). TANPA login: saksi hanya punya tautan dari email.
func RegisterRoutes(router fiber.Router, handler *WitnessHandler) {
	// Kirim tanda tangan dibatasi 10x per 15 menit per perangkat (menahan tebak-tebakan token).
	signLimit := middlewares.DeviceLimit(10, 15*time.Minute)

	witness := router.Group("/witness/sign")
	witness.Get("/:token", handler.Check)
	witness.Post("/:token", signLimit, handler.Sign)
}
