package auth

import (
	"context"
	"errors"
	"time"

	appvalidator "expense-tracker/pkg/validator"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service  *Service
	validate *appvalidator.Validator
}

func NewHandler(
	service *Service,
	validate *appvalidator.Validator,
) *Handler {
	return &Handler{
		service:  service,
		validate: validate,
	}
}

func (h *Handler) Signup(c fiber.Ctx) error {
	var req SignupRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "validation failed",
		})
	}

	// ถ้า database ใช้เวลานานเกิน 5 วินาที gorm จะรับ timeout ผ่าน context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.Signup(ctx, req)
	if err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "email already exists",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "register success",
		"data":    result,
	})
}

func (h *Handler) Signin(c fiber.Ctx) error {
	var req SigninRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "validation failed",
		})
	}

	// ถ้า database ใช้เวลานานเกิน 5 วินาที gorm จะรับ timeout ผ่าน context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.Signin(ctx, req)
	if err != nil {
		if errors.Is(err, ErrInvalid) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid email or password",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "signin success",
		"data":    result,
	})
}
