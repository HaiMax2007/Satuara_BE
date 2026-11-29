package middlewares

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/dto"
)

// Kunci Locals bertipe privat supaya tidak bentrok dengan middleware lain.
type (
	actorKey   struct{}
	deviceKey  struct{}
	clientKey  struct{}
	versionKey struct{}
)

// ActorFrom mengambil pengguna login (dipasang oleh Protected). ok=false bila belum login.
func ActorFrom(c fiber.Ctx) (dto.Actor, bool) {
	a, ok := c.Locals(actorKey{}).(dto.Actor)
	return a, ok
}

// MustActor mengambil pengguna login. Hanya dipanggil di handler yang dipasang setelah Protected.
func MustActor(c fiber.Ctx) dto.Actor {
	a, _ := ActorFrom(c)
	return a
}

// DeviceFrom mengambil perangkat pemanggil (dipasang oleh Device).
func DeviceFrom(c fiber.Ctx) dto.Device {
	d, _ := c.Locals(deviceKey{}).(dto.Device)
	if client, ok := c.Locals(clientKey{}).(string); ok {
		d.Client = client
	}
	return d
}

// VersionFrom mengambil versi API dari URL (dipasang oleh Version), mis. "v1".
func VersionFrom(c fiber.Ctx) string {
	v, _ := c.Locals(versionKey{}).(string)
	if v == "" {
		return "v1"
	}
	return v
}
