package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Geography(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	GeographyRepository := repositories.NewGeographyRepositoryDB(db)
	GeographyService := services.NewGeographyService(GeographyRepository)
	GeographyHandler := handlers.NewGeographyHandler(GeographyService)

	app.Get("/get-geography", GeographyHandler.GetAllGeographies)
	app.Get("/get-provinces", GeographyHandler.GetProvincesByGeoID)
	app.Get("/get-districts", GeographyHandler.GetDistrictsByProvinceID)

	return app
}
