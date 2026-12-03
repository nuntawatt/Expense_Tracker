package auth

import (
	"errors"
	appvalidator "expense-tracker/pkg/validator"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service  *Service
	validate *appvalidator.Validator
}

func NewHandler(service *Service, validate *appvalidator.Validator) *Handler {
	return &Handler{
		service:  service,
		validate: validate,
	}
}

func (h *Handler) Register(c fiber.Ctx) error {
	var req RegisterRequest

	// 400 Invalid request body
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// 400 validation failed
	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "validation failed",
		})
	}

	// 409 conflict
	if err := h.service.Register(c, req); err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "email already exists",
			})
		}

		// 500 internal server
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	// 201 crated success
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"massage": "register success",
	})
}
