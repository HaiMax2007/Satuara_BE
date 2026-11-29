// Package middlewares berisi middleware HTTP: error handler, API key, device key, rate limit,
// sesi login, peran, dan versi API.
package middlewares

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"satuara_be/domain/errx"
)

// errorBody adalah bentuk error sesuai kontrak FE.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// ErrorHandler adalah satu-satunya tempat error diubah menjadi JSON. Handler & service cukup `return err`.
//
//   - errx.DomainError → status sesuai Kind
//   - *fiber.Error (404 route, 413 body terlalu besar, dll.) → kode & pesan Bahasa Indonesia
//   - error lain → dicatat di log (dengan request id), klien hanya menerima 500 internal_error
func ErrorHandler(c fiber.Ctx, err error) error {
	if de, ok := errx.As(err); ok {
		return c.Status(statusFromKind(de.Kind)).JSON(errorBody{Error: errorDetail{
			Code: de.Code, Message: de.Message, Fields: de.Fields,
		}})
	}

	var fe *fiber.Error
	if errors.As(err, &fe) {
		code, msg := fiberError(fe)
		return c.Status(fe.Code).JSON(errorBody{Error: errorDetail{Code: code, Message: msg}})
	}

	slog.Error("server error",
		"request_id", requestid.FromContext(c),
		"method", c.Method(),
		"path", c.Path(),
		"err", err,
	)
	return c.Status(fiber.StatusInternalServerError).JSON(errorBody{Error: errorDetail{
		Code: "internal_error", Message: "Terjadi kesalahan pada server. Coba lagi sebentar lagi.",
	}})
}

func fiberError(e *fiber.Error) (code, msg string) {
	switch e.Code {
	case fiber.StatusNotFound:
		return "not_found", "Endpoint tidak ditemukan."
	case fiber.StatusMethodNotAllowed:
		return "method_not_allowed", "Metode tidak diizinkan."
	case fiber.StatusRequestEntityTooLarge:
		return "payload_too_large", "Ukuran data terlalu besar. File bukti maksimal 10 MB."
	case fiber.StatusTooManyRequests:
		return errx.ErrRateLimited.Code, errx.ErrRateLimited.Message
	case fiber.StatusBadRequest:
		return "bad_request", "Permintaan tidak valid."
	default:
		return "http_error", e.Message
	}
}

func statusFromKind(kind errx.Kind) int {
	switch kind {
	case errx.KindInvalid:
		return fiber.StatusBadRequest
	case errx.KindUnauthorized:
		return fiber.StatusUnauthorized
	case errx.KindForbidden:
		return fiber.StatusForbidden
	case errx.KindNotFound:
		return fiber.StatusNotFound
	case errx.KindConflict:
		return fiber.StatusConflict
	case errx.KindGone:
		return fiber.StatusGone
	case errx.KindValidation:
		return fiber.StatusUnprocessableEntity
	case errx.KindTooMany:
		return fiber.StatusTooManyRequests
	default:
		return fiber.StatusInternalServerError
	}
}
