package middlewares

import (
	"crypto/sha256"
	"crypto/subtle"
	"sort"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/errx"
)

// APIKeyHeader adalah header yang wajib dikirim klien (disisipkan server Next.js, bukan browser).
const APIKeyHeader = "X-API-Key"

type apiKeyEntry struct {
	name string
	hash [sha256.Size]byte
}

// APIKey memastikan setiap request membawa X-API-Key yang terdaftar di API_KEYS.
//
//   - Key disimpan di memori sebagai SHA-256 dan dibandingkan dalam waktu konstan ke SEMUA entri,
//     jadi waktu respons tidak membocorkan key mana yang hampir benar.
//   - Beberapa key boleh aktif sekaligus (rotasi tanpa downtime).
//   - Gagal → 403 invalid_api_key (bukan 401: FE mengarahkan 401 ke halaman login).
//   - required=false (hanya development) → request tanpa key tetap diloloskan sebagai klien "dev".
func APIKey(keys map[string]string, required bool) fiber.Handler {
	entries := make([]apiKeyEntry, 0, len(keys))
	for name, key := range keys {
		entries = append(entries, apiKeyEntry{name: name, hash: sha256.Sum256([]byte(key))})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })

	return func(c fiber.Ctx) error {
		provided := c.Get(APIKeyHeader)
		if provided != "" {
			if name, ok := matchAPIKey(entries, provided); ok {
				c.Locals(clientKey{}, name)
				return c.Next()
			}
			return errx.ErrInvalidAPIKey
		}
		if !required {
			c.Locals(clientKey{}, "dev")
			return c.Next()
		}
		return errx.ErrInvalidAPIKey
	}
}

func matchAPIKey(entries []apiKeyEntry, provided string) (string, bool) {
	sum := sha256.Sum256([]byte(provided))
	found := ""
	for _, e := range entries {
		if subtle.ConstantTimeCompare(sum[:], e.hash[:]) == 1 {
			found = e.name // tidak break: tetap membandingkan semua entri
		}
	}
	return found, found != ""
}
