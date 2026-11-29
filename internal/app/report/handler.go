package report

import (
	"io"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// ReportHandler menerima request HTTP draf & laporan, memanggil service, lalu membalas JSON.
type ReportHandler struct {
	svc contracts.ReportService
}

func NewReportHandler(svc contracts.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

// GetDraft: GET /api/v1/reports/draft → ReportDraft, atau {"data": null} bila belum ada.
func (h *ReportHandler) GetDraft(c fiber.Ctx) error {
	res, err := h.svc.GetDraft(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	if res == nil {
		return response.OK(c, nil)
	}
	return response.OK(c, res)
}

// SaveDraft: PUT /api/v1/reports/draft (parsial; field yang tidak dikirim tidak berubah)
func (h *ReportHandler) SaveDraft(c fiber.Ctx) error {
	var req dto.DraftUpdate
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.SaveDraft(c.Context(), middlewares.MustActor(c), req)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// DiscardDraft: DELETE /api/v1/reports/draft
func (h *ReportHandler) DiscardDraft(c fiber.Ctx) error {
	if err := h.svc.DiscardDraft(c.Context(), middlewares.MustActor(c)); err != nil {
		return err
	}
	return response.NoContent(c)
}

// UploadEvidence: POST /api/v1/reports/draft/evidence (multipart: slot, file)
func (h *ReportHandler) UploadEvidence(c fiber.Ctx) error {
	slot, err := strconv.Atoi(c.FormValue("slot"))
	if err != nil {
		return errx.ErrEvidenceSlot
	}
	fh, err := c.FormFile("file")
	if err != nil {
		return errx.ErrEvidenceMissing
	}
	if fh.Size > enums.MaxEvidenceBytes {
		return errx.ErrEvidenceTooLarge
	}
	f, err := fh.Open()
	if err != nil {
		return errx.ErrInvalidForm
	}
	defer f.Close()
	// +1 byte: file yang ukurannya dipalsukan di header tetap ketahuan terlalu besar oleh service.
	data, err := io.ReadAll(io.LimitReader(f, enums.MaxEvidenceBytes+1))
	if err != nil {
		return errx.ErrInvalidForm
	}

	res, err := h.svc.UploadEvidence(c.Context(), middlewares.MustActor(c),
		dto.EvidenceUpload{Slot: slot, FileName: fh.Filename, Data: data})
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// DeleteEvidence: DELETE /api/v1/reports/draft/evidence/:id
func (h *ReportHandler) DeleteEvidence(c fiber.Ctx) error {
	if err := h.svc.DeleteEvidence(c.Context(), middlewares.MustActor(c), c.Params("id")); err != nil {
		return err
	}
	return response.NoContent(c)
}

// Submit: POST /api/v1/reports/draft/submit {honestyStatement}
func (h *ReportHandler) Submit(c fiber.Ctx) error {
	var req dto.SubmitReportRequest
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	res, err := h.svc.Submit(c.Context(), middlewares.MustActor(c), req)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}
