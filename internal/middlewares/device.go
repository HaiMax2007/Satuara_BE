package middlewares

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/dto"
	"satuara_be/pkg/device"
	"satuara_be/pkg/useragent"
)

// DeviceCookieMaxAge: device key bertahan 1 tahun dan tidak dihapus saat logout.
const DeviceCookieMaxAge = 365 * 24 * time.Hour

// DeviceConfig mengatur middleware Device.
type DeviceConfig struct {
	Secret     []byte
	CookieName string
	Secure     bool
	// NewDevices membatasi penerbitan device key baru per IP, supaya menghapus cookie berulang kali
	// tidak bisa dipakai untuk lolos dari rate limit per perangkat.
	NewDevices *WindowCounter
}

// Device membaca device key dari cookie, memverifikasi tanda tangannya, dan menerbitkan yang baru bila
// belum ada atau tidak valid. Hasilnya tersedia lewat DeviceFrom(c).
func Device(cfg DeviceConfig) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, ok := device.Verify(cfg.Secret, c.Cookies(cfg.CookieName))
		if !ok {
			if cfg.NewDevices != nil {
				if allowed, retry := cfg.NewDevices.Allow(c.IP()); !allowed {
					return tooManyRequests(c, retry)
				}
			}
			value, newID, err := device.Issue(cfg.Secret)
			if err != nil {
				return err
			}
			id = newID
			c.Cookie(&fiber.Cookie{
				Name:     cfg.CookieName,
				Value:    value,
				Path:     "/",
				MaxAge:   int(DeviceCookieMaxAge.Seconds()),
				Expires:  time.Now().Add(DeviceCookieMaxAge),
				HTTPOnly: true,
				Secure:   cfg.Secure,
				SameSite: fiber.CookieSameSiteLaxMode,
			})
		}
		c.Locals(deviceKey{}, dto.Device{
			ID:    id,
			Label: useragent.Label(c.Get(fiber.HeaderUserAgent)) + " · " + device.Short(id),
			IP:    c.IP(),
		})
		return c.Next()
	}
}
