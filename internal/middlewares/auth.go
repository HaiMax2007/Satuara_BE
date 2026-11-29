package middlewares

import (
	"slices"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
)

// Protected membuat middleware yang mewajibkan cookie sesi yang valid DAN berasal dari perangkat yang
// sama dengan saat login. Cookie sesi yang disalin ke perangkat lain ditolak (401).
// Jika valid, pengguna login disimpan di Locals dan bisa dibaca handler lewat MustActor(c).
func Protected(resolver contracts.SessionResolver, cookieName string) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := c.Cookies(cookieName)
		if token == "" {
			return errx.ErrUnauthorized
		}
		a, err := resolver.Resolve(c.Context(), token, DeviceFrom(c))
		if err != nil {
			return err
		}
		c.Locals(actorKey{}, *a)
		return c.Next()
	}
}

// StudentOnly hanya meloloskan mahasiswa (pelapor). Pasang setelah Protected.
var StudentOnly = RequireRole(enums.RoleMahasiswa)

// CounselorOnly hanya meloloskan konselor. Pasang setelah Protected.
var CounselorOnly = RequireRole(enums.RoleKonselor)

// AdminOnly hanya meloloskan admin unit. Pasang setelah Protected.
var AdminOnly = RequireRole(enums.RoleAdmin)

// ChatParticipant meloloskan mahasiswa & konselor (pihak yang bisa punya percakapan). Pasang setelah Protected.
var ChatParticipant = RequireRole(enums.RoleMahasiswa, enums.RoleKonselor)

// RequireRole hanya meloloskan peran tertentu (403 bila peran lain). Pasang setelah Protected.
func RequireRole(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		a, ok := ActorFrom(c)
		if !ok {
			return errx.ErrUnauthorized
		}
		if !slices.Contains(roles, a.Role) {
			return errx.ErrForbidden
		}
		return c.Next()
	}
}
