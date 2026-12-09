package category

import (
	"context"
	"errors"
	"time"

	appvalidator "expense-tracker/pkg/validator"

	"github.com/gofiber/fiber/v3"
)

const msgInternalServerError = "internal server error"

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

// Get user ID from JWT middleware
func getUserID(c fiber.Ctx) (string, bool) {
	userID, ok := c.Locals("userID").(string)
	return userID, ok && userID != ""
}

// Get all categories
func (h *Handler) GetCategories(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.GetCategories(ctx, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"data": result,
	})
}

// Create category
func (h *Handler) CreateCategory(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req CreateCategoryRequest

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

	result, err := h.service.CreateCategory(ctx, userID, req)
	if err != nil {
		if errors.Is(err, ErrInvalidType) {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid category type",
			})
		}

		return c.Status(500).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "create category success",
		"data":    result,
	})
}

// Update category
func (h *Handler) UpdateCategory(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req UpdateCategoryRequest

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

	result, err := h.service.UpdateCategory(
		ctx,
		userID,
		c.Params("id"),
		req,
	)

	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return c.Status(404).JSON(fiber.Map{
				"error": "category not found",
			})
		}

		return c.Status(500).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "update category success",
		"data":    result,
	})
}

// Delete category
func (h *Handler) DeleteCategory(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := h.service.DeleteCategory(
		ctx,
		userID,
		c.Params("id"),
	)

	if err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			return c.Status(404).JSON(fiber.Map{
				"error": "category not found",
			})

		case errors.Is(err, ErrCategoryInUse):
			return c.Status(409).JSON(fiber.Map{
				"error": "category is being used",
			})

		default:
			return c.Status(500).JSON(fiber.Map{
				"error": msgInternalServerError,
			})
		}
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "delete category success",
	})
}
