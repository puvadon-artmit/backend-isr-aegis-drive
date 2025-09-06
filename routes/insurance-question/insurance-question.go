package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"
	middleware "go-hexagonal-architecture/middlewares"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InsuranceQuestion(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	QuestionInsuranceRepository := repositories.NewQuestionRepositoryDB(db)
	QuestionInsuranceService := services.NewQuestionService(QuestionInsuranceRepository)
	QuestionInsuranceHandler := handlers.NewQuestionHandler(QuestionInsuranceService)

	app.Post("/create-question", middleware.AuthMiddleware(), QuestionInsuranceHandler.CreateQuestionHandler)
	app.Get("/get-question-by-type", QuestionInsuranceHandler.GetQuestionByTypeNameHandler)
	app.Get("/get-all", QuestionInsuranceHandler.GetAllPlansHandler)
	app.Get("/get-all-admin", middleware.AuthMiddleware(), QuestionInsuranceHandler.GetAllPlansAdminHandler)
	app.Patch("/update-question/:question_id", middleware.AuthMiddleware(), QuestionInsuranceHandler.UpdatePlanHandler)

	return app
}
