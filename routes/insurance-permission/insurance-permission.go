package routes

import (
	"go-hexagonal-architecture/adapters/handlers"
	"go-hexagonal-architecture/adapters/repositories"
	"go-hexagonal-architecture/core/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Permission(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	PermissionRepository := repositories.NewPermissionRepositoryDB(db)
	PermissionService := services.NewUserPermissionService(PermissionRepository)
	PermissionHandler := handlers.NewPermissionHandler(PermissionService)

	app.Post("/create-role", PermissionHandler.CreateRoleHandler)
	app.Post("/create-permission", PermissionHandler.CreatePermissionHandler)
	app.Post("/create-component", PermissionHandler.CreateComponentRightsHandler)
	app.Get("/get-by-secretcode", PermissionHandler.GetRolesBySecretCode)
	app.Get("/get-all-role", PermissionHandler.GetAllRoles)

	return app
}
