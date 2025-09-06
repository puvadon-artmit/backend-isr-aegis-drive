package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InsurancePlan(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	PlanInsuranceRepository := repositories.NewPlanRepositoryDB(db)
	PlanInsuranceService := services.NewPlanInsuranceService(PlanInsuranceRepository)
	planInsuranceHandler := handlers.NewPlanInsuranceHandler(PlanInsuranceService)

	app.Post("/create-plan-insurance", planInsuranceHandler.CreatePlanInsuranceHandler)
	app.Get("/get-plan-by-id", planInsuranceHandler.GetPlanByIDHandler)
	app.Get("/get-plan-and-car-by-id", planInsuranceHandler.GetPlanAndCarsByIDHandler)
	app.Get("/get-plan-insurance", planInsuranceHandler.GetAllPlansHandler)
	app.Get("/get-plan-insurance-admin", planInsuranceHandler.GetAllPlanAdminHandler)
	app.Get("/get-plan-by-ids", planInsuranceHandler.GetPlansByIDsHandler)
	app.Patch("/update-plan/:plan_id", planInsuranceHandler.UpdatePlan)
	app.Post("/match", planInsuranceHandler.MatchCarInsuranceToPlanHandler)
	app.Post("/match-bulk", planInsuranceHandler.MatchCarsAllToPlanHandler)
	app.Post("/cancel-pairing", planInsuranceHandler.UnmatchCarInsurancesHandler)

	return app
}
