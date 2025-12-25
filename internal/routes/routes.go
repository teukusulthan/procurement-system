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
	protected.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"user_id": c.Locals("user_id"),
			"role":    c.Locals("role"),
		})
	})

	supplierService := services.NewSupplierService(database.DB)
	supplierHandler := handlers.NewSupplierHandler(supplierService)

	suppliers := app.Group("/suppliers", middleware.JWTProtected())
	suppliers.Post("/", supplierHandler.Create)
	suppliers.Get("/", supplierHandler.GetAll)

	itemService := services.NewItemService(database.DB)
	itemHandler := handlers.NewItemHandler(itemService)

	items := app.Group("/items", middleware.JWTProtected())
	items.Post("/", itemHandler.Create)
	items.Get("/", itemHandler.GetAll)

	purchasingService := services.NewPurchasingService(database.DB)
	purchasingHandler := handlers.NewPurchasingHandler(purchasingService)

	purchasing := app.Group("/purchasings", middleware.JWTProtected())
	purchasing.Post("/", purchasingHandler.Create)

}
