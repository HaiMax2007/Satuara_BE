package chat

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/errx"
	"satuara_be/internal/middlewares"
	"satuara_be/pkg/response"
)

// ChatHandler menerima request HTTP chat, memanggil service, lalu membalas JSON.
type ChatHandler struct {
	svc contracts.ChatService
}

func NewChatHandler(svc contracts.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

// GetAll: GET /api/v1/conversations
func (h *ChatHandler) GetAll(c fiber.Ctx) error {
	res, err := h.svc.GetConversations(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// StartListening: POST /api/v1/conversations/listening
func (h *ChatHandler) StartListening(c fiber.Ctx) error {
	res, err := h.svc.StartListening(c.Context(), middlewares.MustActor(c))
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// GetMessages: GET /api/v1/conversations/:id/messages?after=<ISO 8601> (after dipakai polling FE)
func (h *ChatHandler) GetMessages(c fiber.Ctx) error {
	var after *time.Time
	if raw := c.Query("after"); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return errx.ErrInvalidAfter
		}
		after = &t
	}
	res, err := h.svc.GetMessages(c.Context(), middlewares.MustActor(c), c.Params("id"), after)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// Send: POST /api/v1/conversations/:id/messages {body}
func (h *ChatHandler) Send(c fiber.Ctx) error {
	var req dto.SendMessageRequest
	if err := c.Bind().Body(&req); err != nil {
		return errx.InvalidBody(err)
	}
	if err := req.Validate(); err != nil {
		return err
	}
	res, err := h.svc.SendMessage(c.Context(), middlewares.MustActor(c), c.Params("id"), req)
	if err != nil {
		return err
	}
	return response.OK(c, res)
}

// MarkRead: POST /api/v1/conversations/:id/read
func (h *ChatHandler) MarkRead(c fiber.Ctx) error {
	if err := h.svc.MarkRead(c.Context(), middlewares.MustActor(c), c.Params("id")); err != nil {
		return err
	}
	return response.NoContent(c)
}
