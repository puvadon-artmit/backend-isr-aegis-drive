package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func InsuranceUser(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	UserInsuranceRepository := repositories.NewUserRepositoryDB(db)
	UserInsuranceService := services.NewUserInsuranceService(UserInsuranceRepository)
	UserInsuranceHandler := handlers.NewUserInsuranceHandler(UserInsuranceService)

	app.Post("/create-user", UserInsuranceHandler.CreateUserHandler)
	app.Post("/sign-in", UserInsuranceHandler.LoginDBHandler)
	app.Post("/sign-out", UserInsuranceHandler.LogoutDBHandler)
	app.Get("/get-by-profile/", UserInsuranceHandler.GetProfileCookie)
	app.Get("/get-all-user", UserInsuranceHandler.GetAllUserHandler)
	app.Patch("/update-user/:user_id", UserInsuranceHandler.UpdateUserHandler)

	return app
}
