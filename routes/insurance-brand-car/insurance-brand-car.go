package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Brand_Car(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	Brand_CarRepository := repositories.NewBrand_CarRepositoryDB(db)
	Brand_CarService := services.NewBrand_CarService(Brand_CarRepository)
	Brand_CarHandler := handlers.NewBrand_CarHandler(Brand_CarService)

	app.Get("/get-brand-car", Brand_CarHandler.GetAllBrand_Car)
	app.Post("/create-brand-car", Brand_CarHandler.CreateBrand_Car)
	app.Get("/get-type-car", Brand_CarHandler.GetBrand_CarByType)

	return app
}
