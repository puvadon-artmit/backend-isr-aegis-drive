package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"
	middleware "go-hexagonal-architecture/middlewares"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func ServiceCenter(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	ServiceCenterInsuranceRepository := repositories.NewServiceCenterRepositoryDB(db)
	ServiceCenterInsuranceService := services.NewServiceCenterService(ServiceCenterInsuranceRepository)
	ServiceCenterInsuranceHandler := handlers.NewServiceCenterHandler(ServiceCenterInsuranceService)

	app.Post("/create-service-center", middleware.AuthMiddleware(), ServiceCenterInsuranceHandler.CreateServiceCenterHandler)
	app.Get("/get-all", ServiceCenterInsuranceHandler.GetAllServiceCenterHandler)
	app.Get("/get-all-admin", ServiceCenterInsuranceHandler.GetAllAdminHandler)
	app.Patch("/update-service-center/:service_center_id", middleware.AuthMiddleware(), ServiceCenterInsuranceHandler.UpdateServiceCenterHandler)
	return app
}
