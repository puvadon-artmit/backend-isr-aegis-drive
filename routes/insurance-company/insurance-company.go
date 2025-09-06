package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InsuranceCompany(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	insuranceCompanyRepository := repositories.NewInsuranceCompanyRepositoryDB(db)
	insuranceCompanyService := services.NewInsuranceCompanyService(insuranceCompanyRepository)
	insuranceCompanyHandler := handlers.NewInsuranceCompanyHandler(insuranceCompanyService)

	app.Get("/get-insurance-company", insuranceCompanyHandler.GetAllInsuranceCompanies)
	app.Get("/dropdaw-insurance-company", insuranceCompanyHandler.GetAllInsuranceCompanieAdmin)
	app.Post("/create-insurance-company", insuranceCompanyHandler.CreateInsuranceCompany)

	return app
}
