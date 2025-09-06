package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func MediaContent(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	MediaContentRepository := repositories.NewMediaContentRepositoryDB(db)
	MediaContentService := services.NewMediaContentService(MediaContentRepository)
	MediaContentHandler := handlers.NewMediaContentHandler(MediaContentService)

	app.Get("/get-all-media-content", MediaContentHandler.GetAllMediaContent)
	app.Post("/create-media-content", MediaContentHandler.CreateMediaContent)

	return app
}
