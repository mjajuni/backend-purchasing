package services

import (
	"backend/config"
	"backend/models"
	"backend/utils"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

func Register(db *gorm.DB, user *models.User) error {
	user.Password = utils.HashPassword(user.Password)
	return db.Create(user).Error
}

func Login(db *gorm.DB, username, password string) (string, error) {
	var user models.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return "", err
	}

	if !utils.ComparePassword(user.Password, password) {
		return "", errors.New("invalid password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	return token.SignedString(config.JWTSecret)
}
