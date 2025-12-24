package routes

import (
	"backend/config"
	"backend/handlers"

	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	auth := handlers.AuthHandler{DB: db}
	item := handlers.ItemHandler{DB: db}
	supplier := handlers.SupplierHandler{DB: db}
	purchase := handlers.PurchasingHandler{DB: db}

	app.Post("/auth/register", auth.Register)
	app.Post("/auth/login", auth.Login)

	api := app.Group("/api", jwtware.New(jwtware.Config{
		SigningKey: config.JWTSecret,
	}))

	api.Get("/items", item.GetAll)
	api.Post("/items", item.Create)

	api.Get("/suppliers", supplier.GetAll)
	api.Post("/suppliers", supplier.Create)

	api.Post("/purchasings", purchase.Create)
}
