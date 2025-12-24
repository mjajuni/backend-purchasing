package services

import (
	"backend/models"

	"gorm.io/gorm"
)

func GetAllItems(db *gorm.DB) ([]models.Item, error) {
	var items []models.Item
	return items, db.Find(&items).Error
}

func CreateItem(db *gorm.DB, item *models.Item) error {
	return db.Create(item).Error
}
