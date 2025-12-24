package handlers

import (
	"backend/models"
	"backend/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ItemHandler struct {
	DB *gorm.DB
}

func (h *ItemHandler) GetAll(c *fiber.Ctx) error {
	items, err := services.GetAllItems(h.DB)
	if err != nil {
		return c.Status(500).JSON(err)
	}
	return c.JSON(items)
}

func (h *ItemHandler) Create(c *fiber.Ctx) error {
	var item models.Item
	c.BodyParser(&item)

	if err := services.CreateItem(h.DB, &item); err != nil {
		return c.Status(400).JSON(err)
	}

	return c.JSON(item)
}
