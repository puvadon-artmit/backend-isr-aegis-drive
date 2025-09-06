package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Article(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	ArticleRepository := repositories.NewArticlesRepositoryDB(db)
	ArticleService := services.NewArticleService(ArticleRepository)
	ArticleHandler := handlers.NewArticleHandler(ArticleService)

	app.Get("/get-article", ArticleHandler.GetAllInsuranceCompanies)
	app.Get("/get-by-type", ArticleHandler.GetArticlesByTypeNameHandler)
	app.Get("/get-article-by-type", ArticleHandler.GetArticlesByTypeHandler)
	app.Get("/get-article-by-name", ArticleHandler.GetArticlesByNameHandler)
	app.Post("/create-article", ArticleHandler.CreateArticle)
	app.Post("/create-content", ArticleHandler.CreateContentArticleHandler)
	app.Get("/count-articles", ArticleHandler.CountArticlesByTypeHandler)
	app.Get("/get-by-id/:id", ArticleHandler.GetArticleByIDHandler)
	app.Get("/get-content-by-article-id/:id", ArticleHandler.GetContentByIDHandler)
	app.Get("/get-article-list", ArticleHandler.GetArticleConfigNamesHandler)
	app.Get("/get-by-type-admin", ArticleHandler.GetAllArticleAdminHandler)
	app.Patch("/update-articles/:id", ArticleHandler.UpdateArticleHandler)
	app.Patch("/update-content/:id", ArticleHandler.UpdateContentByIDHandler)

	return app
}
