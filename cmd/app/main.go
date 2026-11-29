package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	// Dipakai healthcheck container (wget http://127.0.0.1:${PORT}/).
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("SATUARA API")
	})

	app.Get("/api/v1/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "4010"
	}

	log.Fatal(app.Listen(":" + port))
}
