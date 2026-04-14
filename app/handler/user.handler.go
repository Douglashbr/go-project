package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"main.go/app/middleware"
	"main.go/app/model"
	"main.go/app/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService,
	}
}

func (uh *UserHandler) GetUser(c fiber.Ctx) error {
	users, err := uh.userService.GetAllUsers()
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"message": err.Error()})
	}

	userId, ok := c.Locals(middleware.UserKey).(string)
	if ok {
		fmt.Println("veio", userId)
	}
	return c.JSON(users)
}

func (uh *UserHandler) CreateUser(c fiber.Ctx) error {
	var createUser model.CreateUserDTO
	json.Unmarshal(c.Body(), &createUser)

	user, err := uh.userService.CreateUser(&createUser)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return c.JSON(map[string]string{"message": err.Error()})
	}

	c.Status(http.StatusCreated)
	return c.JSON(user)
}

func (uh *UserHandler) UpdateUser(c fiber.Ctx) error {
	var updateUser model.UpdateUserDTO
	json.Unmarshal(c.BodyRaw(), &updateUser)

	user, err := uh.userService.UpdateUser(updateUser)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return c.JSON(map[string]string{"message": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(user)
}
