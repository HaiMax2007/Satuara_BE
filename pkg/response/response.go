// Package response membuat respons sukses berbentuk {"data": ...} sesuai kontrak FE.
// Respons error dibuat oleh middlewares.ErrorHandler.
package response

import "github.com/gofiber/fiber/v3"

// Envelope adalah bentuk respons sukses.
type Envelope struct {
	Data any `json:"data"`
}

// OK membalas 200 {"data": data}. data nil menghasilkan {"data": null}.
func OK(c fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(Envelope{Data: data})
}

// Created membalas 201 {"data": data}.
func Created(c fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(Envelope{Data: data})
}

// NoContent membalas 204 tanpa body.
func NoContent(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}
