package routes

import (
	"github.com/gofiber/fiber/v2"

	"procurement-system/internal/database"
	"procurement-system/internal/handlers"
	"procurement-system/internal/middleware"
	"procurement-system/internal/services"
)

func Setup(app *fiber.App) {

	authService := services.NewAuthService(database.DB)
	authHandler := handlers.NewAuthHandler(authService)

	app.Post("/register", authHandler.Register)
	app.Post("/login", authHandler.Login)

	protected := app.Group("/protected", middleware.JWTProtected())

	protected.Get("", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"user_id": c.Locals("user_id"),
			"role":    c.Locals("role"),
		})
	})
}
