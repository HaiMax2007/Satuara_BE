package evidence

import (
	"mime"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/internal/middlewares"
)

// EvidenceHandler melayani file bukti (didekripsi di server) untuk konselor.
type EvidenceHandler struct {
	svc contracts.EvidenceService
}

func NewEvidenceHandler(svc contracts.EvidenceService) *EvidenceHandler {
	return &EvidenceHandler{svc: svc}
}

// Download: GET /api/v1/files/evidence/:id?exp=<unix>&sig=<hmac> (URL dari detail tiket)
func (h *EvidenceHandler) Download(c fiber.Ctx) error {
	f, err := h.svc.Download(c.Context(), middlewares.MustActor(c), c.Params("id"), c.Query("exp"), c.Query("sig"))
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, f.MimeType)
	c.Set(fiber.HeaderContentDisposition, mime.FormatMediaType("inline", map[string]string{"filename": f.FileName}))
	c.Set(fiber.HeaderCacheControl, "no-store")
	// Jenis file sudah diverifikasi dari isinya saat unggah (JPG/PNG/PDF); nosniff mencegah browser menebak lain.
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	return c.Status(fiber.StatusOK).Send(f.Data)
}
