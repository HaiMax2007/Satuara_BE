package auth

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL auth (F3). Login Google & akun demo tanpa sesi; /me & revoke-others
// butuh login. Halaman akun demo hanya didaftarkan bila AUTH_DEMO_LOGIN aktif.
func RegisterRoutes(router fiber.Router, handler *AuthHandler, protected fiber.Handler) {
	// Mulai/selesai login dibatasi 10x per menit per PERANGKAT (bukan per IP) untuk menahan percobaan beruntun.
	loginLimit := middlewares.DeviceLimit(10, time.Minute)

	auth := router.Group("/auth")
	auth.Get("/oauth/login", loginLimit, handler.OAuthLogin)
	auth.Get("/oauth/callback", loginLimit, handler.OAuthCallback)
	if handler.DemoEnabled() {
		auth.Get("/demo", handler.DemoPage)
		auth.Post("/demo", loginLimit, handler.DemoSubmit)
	}
	auth.Get("/me", protected, handler.Me)
	auth.Post("/logout", handler.Logout)
	auth.Post("/sessions/revoke-others", protected, handler.RevokeOthers)
}
