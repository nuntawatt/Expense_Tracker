package httpx

import (
	"errors"

	appvalidator "expense-tracker/pkg/validator"

	valid "github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

const (
	msgInvalidRequestBody = "invalid request body"
	msgValidationFailed   = "validation failed"
)

// FieldError describes a single field
type FieldError struct {
	Field string `json:"field"`
	Rule  string `json:"rule"`
	Param string `json:"param,omitempty"`
}

func BindAndValidate(c fiber.Ctx, v *appvalidator.Validator, req any) (bool, error) {
	if err := c.Bind().Body(req); err != nil {
		return false, c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": msgInvalidRequestBody,
		})
	}

	if err := v.Struct(req); err != nil {
		var validationErrs valid.ValidationErrors
		if !errors.As(err, &validationErrs) {
			return false, c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": msgInvalidRequestBody,
			})
		}

		return false, c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error":   msgValidationFailed,
			"details": toFieldErrors(validationErrs),
		})
	}

	return true, nil
}

func toFieldErrors(errs valid.ValidationErrors) []FieldError {
	details := make([]FieldError, 0, len(errs))
	for _, fe := range errs {
		details = append(details, FieldError{
			Field: fe.Field(),
			Rule:  fe.Tag(),
			Param: fe.Param(),
		})
	}
	return details
}
