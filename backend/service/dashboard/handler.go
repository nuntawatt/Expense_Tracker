package dashboard

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	msgInternalServerError = "internal server error"
	requestTimeout         = 5 * time.Second
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func getUserID(c fiber.Ctx) (uuid.UUID, bool) {
	value, ok := c.Locals("userID").(string)
	if !ok || value == "" {
		return uuid.Nil, false
	}

	userID, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, false
	}

	return userID, true
}

func (h *Handler) GetSummary(c fiber.Ctx) error {
	userID, ok := getUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	from, to, err := parseDateRange(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid date range",
		})
	}

	ctx, cancel := context.WithTimeout(c.Context(), requestTimeout)
	defer cancel()

	result, err := h.service.GetSummary(ctx, userID, from, to)
	if err != nil {
		if errors.Is(err, ErrInvalidDateRange) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid date range",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": msgInternalServerError,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "get dashboard summary success",
		"data":    result,
	})
}

func parseDateRange(c fiber.Ctx) (*time.Time, *time.Time, error) {
	fromValue := c.Query("from")
	toValue := c.Query("to")

	if fromValue == "" && toValue == "" {
		return nil, nil, nil
	}

	if fromValue == "" || toValue == "" {
		return nil, nil, ErrInvalidDateRange
	}

	location, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return nil, nil, err
	}

	from, err := time.ParseInLocation("2006-01-02", fromValue, location)
	if err != nil {
		return nil, nil, ErrInvalidDateRange
	}

	to, err := time.ParseInLocation("2006-01-02", toValue, location)
	if err != nil {
		return nil, nil, ErrInvalidDateRange
	}

	if to.Before(from) {
		return nil, nil, ErrInvalidDateRange
	}

	// Include the entire end date
	endDate := to.AddDate(0, 0, 1)

	return &from, &endDate, nil
}
