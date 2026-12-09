
package user

import (
	"context"
	"errors"
	"time"

	appvalidator "expense-tracker/pkg/validator"

	"github.com/gofiber/fiber/v3"
)

const (
	msgInternalServerError = "internal server error"
	msgUserNotFound        = "user not found"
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

func (h *Handler) GetProfile(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.GetProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"error": msgUserNotFound,
			})
		}

		return c.Status(500).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"data": result,
	})
}

func (h *Handler) UpdateProfile(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req UpdateProfileRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "validation failed",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.UpdateProfile(ctx, userID, req)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"error": msgUserNotFound,
			})
		}

		return c.Status(500).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "update profile success",
		"data":    result,
	})
}

func (h *Handler) DeleteUser(c fiber.Ctx) error {
	requesterID, ok := c.Locals("userID").(string)
	if !ok || requesterID == "" {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	targetID := c.Params("id")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := h.service.DeleteUser(ctx, requesterID, targetID)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			return c.Status(403).JSON(fiber.Map{
				"error": "forbidden",
			})
		}

		if errors.Is(err, ErrUserNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"error": msgUserNotFound,
			})
		}

		return c.Status(500).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "delete user success",
	})
}
