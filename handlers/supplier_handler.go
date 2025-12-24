package handlers

import (
	"backend/models"
	"backend/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type SupplierHandler struct {
	DB *gorm.DB
}

func (h *SupplierHandler) GetAll(c *fiber.Ctx) error {
	data, err := services.GetAllSuppliers(h.DB)
	if err != nil {
		return c.Status(500).JSON(err)
	}
	return c.JSON(data)
}

func (h *SupplierHandler) Create(c *fiber.Ctx) error {
	var s models.Supplier
	c.BodyParser(&s)

	if err := services.CreateSupplier(h.DB, &s); err != nil {
		return c.Status(400).JSON(err)
	}

	return c.JSON(s)
}
