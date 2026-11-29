package middlewares

import (
	"github.com/gofiber/fiber/v3"
)

// Version menandai respons dengan versi API (X-API-Version) dan, bila versi ini dijadwalkan pensiun,
// header Deprecation (+ Sunset) supaya FE tahu harus pindah versi.
func Version(version string, deprecated bool, sunset string) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Locals(versionKey{}, version)
		c.Set("X-API-Version", version)
		if deprecated {
			c.Set("Deprecation", "true")
			if sunset != "" {
				c.Set("Sunset", sunset)
			}
		}
		return c.Next()
	}
}

// NoStore mencegah respons API disimpan di cache browser/proxy (data sensitif).
func NoStore(c fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("Pragma", "no-cache")
	return c.Next()
}
