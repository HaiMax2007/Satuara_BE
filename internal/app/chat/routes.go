package chat

import (
	"github.com/gofiber/fiber/v3"

	"satuara_be/internal/middlewares"
)

// RegisterRoutes mendaftarkan URL chat (F5, F10). Butuh login sebagai mahasiswa atau konselor;
// "ingin didengar dulu" hanya untuk mahasiswa. "/listening" didaftarkan sebelum "/:id".
func RegisterRoutes(router fiber.Router, handler *ChatHandler, protected fiber.Handler) {
	participant := middlewares.ChatParticipant

	conversations := router.Group("/conversations")
	conversations.Get("/", protected, participant, handler.GetAll)
	conversations.Post("/listening", protected, middlewares.StudentOnly, handler.StartListening)
	conversations.Get("/:id/messages", protected, participant, handler.GetMessages)
	conversations.Post("/:id/messages", protected, participant, handler.Send)
	conversations.Post("/:id/read", protected, participant, handler.MarkRead)
}
