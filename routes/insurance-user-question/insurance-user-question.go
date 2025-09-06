package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InsuranceUserQuestion(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	UserQuestionInsuranceRepository := repositories.NewUserQuestionRepositoryDB(db)
	UserQuestionInsuranceService := services.NewUserUserQuestionService(UserQuestionInsuranceRepository)
	UserQuestionInsuranceHandler := handlers.NewUserQuestionHandler(UserQuestionInsuranceService)

	app.Post("/create-user-question", UserQuestionInsuranceHandler.CreateUserQuestionHandler)
	app.Get("/get-user-question", UserQuestionInsuranceHandler.GetAllUserQuestionHandler)
	app.Get("/get-count-user-question", UserQuestionInsuranceHandler.GetTotalUserQuestions)

	return app
}
