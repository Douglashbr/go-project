package routing

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"main.go/app/handler"
	"main.go/app/middleware"
	"main.go/app/model"
	"main.go/app/repository"
	"main.go/app/service"
)

type UserRoutes struct {
	db *gorm.DB
}

func NewUserRoutes(db *gorm.DB) *UserRoutes {
	return &UserRoutes{
		db,
	}
}

func (ur *UserRoutes) Routes(api fiber.Router) {
	userRepository := repository.NewUserRepository(ur.db)
	userService := service.NewUserService(userRepository)

	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(userService)

	api.Get("/", middleware.AuthenticateUser, userHandler.GetUser)
	api.Post("/", middleware.Validate[model.CreateUserDTO], userHandler.CreateUser)
	api.Post("/signin", middleware.Validate[model.AuthUserDTO], authHandler.SignIn)
	api.Put("/", middleware.Validate[model.UpdateUserDTO], middleware.AuthenticateUser, userHandler.UpdateUser)
}
