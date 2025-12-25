package routes

import (
	"github.com/gofiber/fiber/v2"

	"procurement-system/internal/database"
	"procurement-system/internal/handlers"
	"procurement-system/internal/services"
)

func Setup(app *fiber.App) {
	authService := services.NewAuthService(database.DB)
	authHandler := handlers.NewAuthHandler(authService)

	app.Post("/register", authHandler.Register)
	app.Post("/login", authHandler.Login)
}
