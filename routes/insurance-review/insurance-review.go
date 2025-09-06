package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Review(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	ReviewRepository := repositories.NewReviewRepositoryDB(db)
	ReviewService := services.NewReviewService(ReviewRepository)
	ReviewHandler := handlers.NewReviewHandler(ReviewService)

	app.Get("/get-review", ReviewHandler.GetAllInsuranceCompanies)
	app.Get("/get-review-admin", ReviewHandler.GetAllGetAllReviewAdminSevice)
	app.Post("/create-review", ReviewHandler.CreateReview)
	app.Patch("/update-review/:id", ReviewHandler.UpdateReviewHandler)
	app.Get("/get-by-id/:id", ReviewHandler.GetReviewByIDHandler)

	return app
}
