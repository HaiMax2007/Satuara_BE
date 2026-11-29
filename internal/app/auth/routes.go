package auth

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL auth (F3). Login & logout tanpa sesi; /me & revoke-others butuh login.
func RegisterRoutes(router fiber.Router, handler *AuthHandler, protected fiber.Handler) {
	// Kirim form login dibatasi 10x per menit per PERANGKAT (bukan per IP) untuk menahan percobaan beruntun.
	loginLimit := middlewares.DeviceLimit(10, time.Minute)

	auth := router.Group("/auth")
	auth.Get("/sso/login", handler.SSOLogin)
	auth.Get("/sso/simulasi", handler.SimulasiPage)
	auth.Post("/sso/simulasi", loginLimit, handler.SimulasiSubmit)
	auth.Get("/me", protected, handler.Me)
	auth.Post("/logout", handler.Logout)
	auth.Post("/sessions/revoke-others", protected, handler.RevokeOthers)
}
