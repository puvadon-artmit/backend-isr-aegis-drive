package routes

import (
	Insurance_car_plan "go-hexagonal-architecture/routes/Insurance-car-plan"
	article "go-hexagonal-architecture/routes/insurance-article"
	Brand_Car "go-hexagonal-architecture/routes/insurance-brand-car"
	insurance_company "go-hexagonal-architecture/routes/insurance-company"
	Geography "go-hexagonal-architecture/routes/insurance-filter-geography"
	Insurance_Media_Content "go-hexagonal-architecture/routes/insurance-media-content"
	Permission "go-hexagonal-architecture/routes/insurance-permission"
	insurance_plan "go-hexagonal-architecture/routes/insurance-plan"
	InsuranceQuestion "go-hexagonal-architecture/routes/insurance-question"
	Review "go-hexagonal-architecture/routes/insurance-review"
	ServiceCenter "go-hexagonal-architecture/routes/insurance-service-center"
	Insurance_User "go-hexagonal-architecture/routes/insurance-user"
	Insurance_User_Question "go-hexagonal-architecture/routes/insurance-user-question"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	if db == nil {
		panic("Database connection is nil")
	}

	api := app.Group("/api", logger.New())
	api.Mount("/insurance-company", insurance_company.InsuranceCompany(db))
	api.Mount("/article", article.Article(db))
	api.Mount("/insurance-plan", insurance_plan.InsurancePlan(db))
	api.Mount("/car-insurance", Insurance_car_plan.InsuranceCar(db))
	api.Mount("/user", Insurance_User.InsuranceUser(db))
	api.Mount("/brand-car", Brand_Car.Brand_Car(db))
	api.Mount("/review", Review.Review(db))
	api.Mount("/user-question", Insurance_User_Question.InsuranceUserQuestion(db))
	api.Mount("/media-content", Insurance_Media_Content.MediaContent(db))
	api.Mount("/question", InsuranceQuestion.InsuranceQuestion(db))
	api.Mount("/permission", Permission.Permission(db))
	api.Mount("/service-center", ServiceCenter.ServiceCenter(db))
	api.Mount("/geography", Geography.Geography(db))
}
