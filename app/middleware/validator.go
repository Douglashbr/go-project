package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/gofiber/fiber/v3"
)

var validate *validator.Validate

func Validate[T any](c fiber.Ctx) error {
	var body *T
	json.Unmarshal(c.BodyRaw(), &body)
	en := en.New()
	uni := ut.New(en, en)

	trans, _ := uni.GetTranslator("en")

	validate = validator.New(validator.WithRequiredStructEnabled())
	en_translations.RegisterDefaultTranslations(validate, trans)

	err := validate.Struct(body)
	if err != nil {
		if verr, ok := errors.AsType[validator.ValidationErrors](err); ok {
			responseErr := verr.Translate(trans)
			fmt.Printf("Validation Error => %v", responseErr)
			c.Status(http.StatusBadRequest)
			return c.JSON(responseErr)
		}

		c.Status(http.StatusBadGateway)
		return c.SendString(err.Error())
	}

	return c.Next()
}
