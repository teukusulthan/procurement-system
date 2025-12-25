package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"procurement-system/internal/config"
	"procurement-system/internal/database"
	"procurement-system/internal/routes"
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

	routes.Setup(app)

	log.Fatal(app.Listen(":8080"))
}
