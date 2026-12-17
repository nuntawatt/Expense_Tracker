package category

import (
	"context"
	"errors"
	"time"

	http "expense-tracker/pkg/http"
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
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.GetCategories(ctx, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": result,
	})
}

// Create category
func (h *Handler) CreateCategories(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req CreateCategoryRequest

	if ok, err := http.BindAndValidate(c, h.validate, &req); !ok {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.CreateCategories(ctx, userID, req)
	if err != nil {
		if errors.Is(err, ErrInvalidType) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid category type",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "create category success",
		"data":    result,
	})
}

// Update category
func (h *Handler) UpdateCategories(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	var req UpdateCategoryRequest

	if ok, err := http.BindAndValidate(c, h.validate, &req); !ok {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.service.UpdateCategories(
		ctx,
		userID,
		c.Params("id"),
		req,
	)

	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "category not found",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "update category success",
		"data":    result,
	})
}

// Delete category
func (h *Handler) DeleteCategories(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := h.service.DeleteCategories(
		ctx,
		userID,
		c.Params("id"),
	)

	if err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "category not found",
			})

		case errors.Is(err, ErrCategoryInUse):
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "category is being used",
			})

		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": msgInternalServerError,
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "delete category success",
	})
}
