package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InsuranceCar(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	CarInsuranceRepository := repositories.NewCarRepositoryDB(db)
	CarInsuranceService := services.NewCarInsuranceService(CarInsuranceRepository)
	CarInsuranceHandler := handlers.NewCarInsuranceHandler(CarInsuranceService)

	app.Post("/create-car-insurance", CarInsuranceHandler.CreateCarInsuranceHandler)
	app.Post("/import-car-insurance", CarInsuranceHandler.ImportCarInsuranceHandler)
	app.Post("/import-van-insurance", CarInsuranceHandler.ImportVanInsuranceHandler)
	app.Post("/import-ev-car-insurance", CarInsuranceHandler.ImportEVCarInsuranceHandler)
	app.Get("/get-car-insurance", CarInsuranceHandler.GetAllCarsWithPlansHandler)
	app.Get("/get-filter-car-insurance", CarInsuranceHandler.GetCarsWithPlansByFilters)
	app.Get("/get-filter-car", CarInsuranceHandler.GetCarFiltersHandler)
	app.Get("/get-filter-car-match", CarInsuranceHandler.GetCarFiltersMatchHandler)
	app.Get("/get-count-car", CarInsuranceHandler.GetCarTypeCount)
	app.Post("/get-car-by-ids", CarInsuranceHandler.GetCarByIDsHandler)

	return app
}
