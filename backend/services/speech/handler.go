package speech

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const transcribeTimeout = 90 * time.Second

type Handler struct {
	service *Service
}

// Create a speech Handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Accept an audio file upload and returns the transcribed text
func (h *Handler) Transcribe(c fiber.Ctx) error {
	if _, err := uuid.Parse(fmt.Sprint(c.Locals("userID"))); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "file is required",
		})
	}

	if fileHeader.Size > maxAudioSize {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
			"error": ErrFileTooLarge.Error(),
		})
	}

	src, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "unable to read uploaded file",
		})
	}
	defer src.Close()

	ctx, cancel := context.WithTimeout(c.Context(), transcribeTimeout)
	defer cancel()

	req := TranscribeRequest{
		Filename:    filepath.Base(fileHeader.Filename),
		ContentType: fileHeader.Header.Get("Content-Type"),
	}

	result, err := h.service.Transcribe(ctx, req, src)
	if err != nil {
		return respondError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "speech transcribed successfully",
		"data":    result,
	})
}

func respondError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrFileTooLarge):
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
			"error": ErrFileTooLarge.Error(),
		})
	case errors.Is(err, ErrUnsupportedFormat):
		return c.Status(fiber.StatusUnsupportedMediaType).JSON(fiber.Map{
			"error": ErrUnsupportedFormat.Error(),
		})
	case errors.Is(err, ErrInvalidAudio):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	case errors.Is(err, ErrAIUnavailable):
		slog.Error("speech transcription failed",
			"method", c.Method(),
			"path", c.Path(),
			"error", err,
		)

		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": ErrAIUnavailable.Error(),
		})
	default:
		slog.Error("speech request failed",
			"method", c.Method(),
			"path", c.Path(),
			"error", err,
		)

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}
}
