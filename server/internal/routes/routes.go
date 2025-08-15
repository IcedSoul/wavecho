package routes

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"wavecho-server/internal/config"
	"wavecho-server/internal/handlers"
	"wavecho-server/internal/middleware"
)

func SetupRoutes(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	api := app.Group("/api/v1")

	authHandler := handlers.NewAuthHandler(db, cfg)

	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/profile", middleware.AuthRequired(cfg), authHandler.GetProfile)

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"message": "WaveEcho API is running",
		})
	})
}