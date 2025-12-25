package handlers

import (
	"github.com/gofiber/fiber/v2"

	"procurement-system/internal/services"
)

type PurchasingHandler struct {
	service *services.PurchasingService
}

func NewPurchasingHandler(service *services.PurchasingService) *PurchasingHandler {
	return &PurchasingHandler{service: service}
}

func (h *PurchasingHandler) Create(c *fiber.Ctx) error {

	var body struct {
		SupplierID uint                         `json:"supplier_id"`
		Items      []services.PurchaseItemInput `json:"items"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	userID := uint(c.Locals("user_id").(float64))

	if err := h.service.Create(userID, body.SupplierID, body.Items); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "purchase created"})
}
