package report

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL draf & laporan (F8). Semua butuh login sebagai mahasiswa.
func RegisterRoutes(router fiber.Router, handler *ReportHandler, protected fiber.Handler) {
	// Unggah bukti dibatasi 30x per menit per perangkat (file besar, dienkripsi & dikirim ke Cloudinary).
	uploadLimit := middlewares.DeviceLimit(30, time.Minute)
	student := middlewares.StudentOnly

	draft := router.Group("/reports/draft")
	draft.Get("/", protected, student, handler.GetDraft)
	draft.Put("/", protected, student, handler.SaveDraft)
	draft.Delete("/", protected, student, handler.DiscardDraft)
	draft.Post("/evidence", protected, student, uploadLimit, handler.UploadEvidence)
	draft.Delete("/evidence/:id", protected, student, handler.DeleteEvidence)
	draft.Post("/submit", protected, student, handler.Submit)
}
