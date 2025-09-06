package main

import (
	"fmt"
	"go-hexagonal-architecture/config"
	"go-hexagonal-architecture/database"
	"go-hexagonal-architecture/middlewares"
	"go-hexagonal-architecture/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var db *gorm.DB

func init() {
	config.Init()
	db = database.InitDataBase()
}

func main() {

	app := fiber.New(fiber.Config{
		Prefork: false,
	})

	app.Use(middlewares.NewCorsOriginMiddleWare())
	app.Use(middlewares.NewLoggerMiddleWare())

	routes.SetupRoutes(app, db)

	app.Listen(fmt.Sprintf(":%v", viper.GetInt("app.port")))

}
