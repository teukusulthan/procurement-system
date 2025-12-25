package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"procurement-fiber/internal/config"
	"procurement-fiber/internal/database"
)

func main() {
	config.LoadEnv()
	database.Connect()

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	log.Fatal(app.Listen(":8080"))
}
