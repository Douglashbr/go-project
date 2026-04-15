package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"main.go/app/helper"
	"main.go/app/model"
	"main.go/app/service"
)

type AuthHandler struct {
	userService *service.UserService
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		userService,
	}
}

func (au *AuthHandler) SignIn(c fiber.Ctx) error {
	var authUser model.AuthUserDTO
	json.Unmarshal(c.BodyRaw(), &authUser)

	result, err := au.userService.SignIn(authUser)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(helper.ResponseError(err.Error()))
	}

	return c.Status(http.StatusOK).JSON(result)
}
