package slip

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v3"
)

const maxFileSize = 10 * 1024 * 1024

var allowedTypes = map[string]map[string]bool{
	"image/jpeg": {
		".jpg":  true,
		".jpeg": true,
	},
	"image/png": {
		".png": true,
	},
	"image/webp": {
		".webp": true,
	},
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ParseSlip(c fiber.Ctx) error {
	// 1. Validate user ID from JWT
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	// 2. Get uploaded file
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "file is required",
		})
	}

	// 3. Validate file size
	if fileHeader.Size > maxFileSize {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
			"error": "file size exceeds 10 MB",
		})
	}

	// 4. Validate file type
	filename := filepath.Base(fileHeader.Filename)
	extension := strings.ToLower(filepath.Ext(filename))
	contentType := strings.ToLower(
		strings.TrimSpace(fileHeader.Header.Get("Content-Type")),
	)

	if allowedTypes[contentType] == nil ||
		!allowedTypes[contentType][extension] {
		return c.Status(fiber.StatusUnsupportedMediaType).JSON(fiber.Map{
			"error": "unsupported image format",
		})
	}

	// 5. Read uploaded file
	src, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "unable to read uploaded file",
		})
	}
	defer src.Close()

	content, err := io.ReadAll(io.LimitReader(src, maxFileSize+1))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "unable to read uploaded file",
		})
	}

	if len(content) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "uploaded file is empty",
		})
	}

	if int64(len(content)) > maxFileSize {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
			"error": "file size exceeds 10 MB",
		})
	}

	// 6. Create request context
	ctx, cancel := context.WithTimeout(
		context.Background(),
		35*time.Second,
	)
	defer cancel()

	// 7. Build service request
	req := ParseSlipRequest{
		UserID:      parsedUserID,
		Filename:    filename,
		ContentType: contentType,
	}

	// 8. Call OCR service
	result, err := h.service.ParseSlip(
		ctx,
		req,
		bytes.NewReader(content),
	)
	if err != nil {
		return respondError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "slip parsed successfully",
		"data":    result,
	})
}

// return a slip by ID with a temporary image URL
func (h *Handler) GetSlip(c fiber.Ctx) error {
	userID, err := uuid.Parse(fmt.Sprint(c.Locals("userID")))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	slipID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid slip ID",
		})
	}

	slip, err := h.service.GetSlip(c.Context(), userID, slipID)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(fiber.Map{"data": slip})
}

// maps a service error to an HTTP response
func respondError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidRequest), errors.Is(err, ErrInvalidImage):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	case errors.Is(err, ErrSlipNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "slip not found",
		})
	default:
		slog.Error("slip request failed",
			"method", c.Method(),
			"path", c.Path(),
			"error", err,
		)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}
}
