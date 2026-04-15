package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/joho/godotenv"
	"main.go/app/routing"
	"main.go/database"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	app := fiber.New()
	app.Use(session.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"*"},
	}))

	db := database.DatabaseConnection()

	migration := database.NewMigration(db)

	migration.Run()

	api := app.Group("/api")

	// USER INIT
	userApi := api.Group("/user")
	userRoute := routing.NewUserRoutes(db)
	userRoute.Routes(userApi)

	app.Listen("0.0.0.0:3000")
	fmt.Println("Server listening on port :3000")
}
