package handlers

import (
	"backend/middlewares"
	"backend/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type PurchasingHandler struct {
	DB *gorm.DB
}

func (h *PurchasingHandler) Create(c *fiber.Ctx) error {
	type Req struct {
		SupplierID uint                         `json:"supplier_id"`
		Details    []services.PurchaseDetailReq `json:"details"`
	}

	var req Req
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}

	// ================= VALIDATION =================

	if req.SupplierID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "supplier_id is required",
		})
	}

	if len(req.Details) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "details cannot be empty",
		})
	}

	for _, d := range req.Details {
		if d.ItemID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "item_id is required",
			})
		}
		if d.Qty <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "qty must be greater than 0",
			})
		}
	}

	// =================================================

	userID := middlewares.GetUserID(c)

	p, err := services.CreatePurchasing(h.DB, req.SupplierID, userID, req.Details)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(p)
}
