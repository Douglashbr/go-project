package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"
	"main.go/app/adapter"
	"main.go/app/helper"
)

type keyType string

var UserKey keyType

func AuthenticateUser(roles ...string) func(fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		authorizationHeader := c.Get("Authorization")
		hash := extractTokenFromHeader(authorizationHeader)

		token, err := adapter.IsValidToken(hash)
		if err != nil {
			return c.Status(http.StatusUnauthorized).JSON(map[string]string{"message": err.Error()})
		}

		claim := adapter.GetClaimFromToken(token)

		if slices.Contains(roles, claim.Role) {
			c.Locals(UserKey, claim.UserID)
			return c.Next()
		}

		return c.Status(http.StatusForbidden).JSON(helper.ResponseError("Not Allowed!"))
	}
}

func extractTokenFromHeader(header string) string {
	return strings.Split(header, " ")[1]
}
