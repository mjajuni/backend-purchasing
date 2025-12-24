package services

import (
	"backend/models"

	"gorm.io/gorm"
)

func GetAllSuppliers(db *gorm.DB) ([]models.Supplier, error) {
	var data []models.Supplier
	return data, db.Find(&data).Error
}

func CreateSupplier(db *gorm.DB, s *models.Supplier) error {
	return db.Create(s).Error
}
