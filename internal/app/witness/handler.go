package witness

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/pkg/response"
)

// maxTokenLen membatasi panjang token di URL (token asli 43 karakter base64url).
const maxTokenLen = 128

// WitnessHandler menerima request HTTP halaman saksi, memanggil service, lalu membalas JSON.
type WitnessHandler struct {
	svc contracts.WitnessService
}

func NewWitnessHandler(svc contracts.WitnessService) *WitnessHandler {
	return &WitnessHandler{svc: svc}
}

// Check: GET /api/v1/witness/sign/:token
func (h *WitnessHandler) Check(c fiber.Ctx) error {
	token, err := parseToken(c)
	if err != nil {
		return err
	}
	res, err := h.svc.CheckLink(c.Context(), token)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// Sign: POST /api/v1/witness/sign/:token {fullName, signature, consentToContact}
func (h *WitnessHandler) Sign(c fiber.Ctx) error {
	token, err := parseToken(c)
	if err != nil {
		return err
	}
	var req dto.WitnessSignPayload
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	if err := h.svc.Sign(c.Context(), token, req); err != nil {
		return err
	}
	return response.NoContent(c)
}

// parseToken mengambil :token di URL; kosong/terlalu panjang dianggap tidak dikenal.
func parseToken(c fiber.Ctx) (string, error) {
	token := c.Params("token")
	if token == "" || len(token) > maxTokenLen {
		return "", errx.ErrWitnessLinkNotFound
	}
	return token, nil
}
