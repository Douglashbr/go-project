package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"main.go/app/adapter"
)

type keyType string

var UserKey keyType

func AuthenticateUser(c fiber.Ctx) error {
	authorizationHeader := c.Get("Authorization")
	hash := extractTokenFromHeader(authorizationHeader)

	token, err := adapter.IsValidToken(hash)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"message": err.Error()})
	}

	userId := adapter.GetUserIdFromToken(token)

	fmt.Println(userId)
	c.Locals(UserKey, userId)
	return c.Next()
}

func extractTokenFromHeader(header string) string {
	return strings.Split(header, " ")[1]
}
