package speech

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"expense-tracker/pkg/ai"
)

const maxAudioSize = 25 * 1024 * 1024

var (
	ErrInvalidAudio      = errors.New("invalid audio")
	ErrFileTooLarge      = errors.New("audio file exceeds 25 MB")
	ErrUnsupportedFormat = errors.New("unsupported audio format")
	ErrAIUnavailable     = errors.New("AI service unavailable")
)

var allowedExtensions = map[string]bool{
	".mp3":  true,
	".wav":  true,
	".m4a":  true,
	".mp4":  true,
	".mpeg": true,
	".mpga": true,
	".webm": true,
	".ogg":  true,
	".flac": true,
}

type Transcriber interface {
	TranscribeSpeech(
		ctx context.Context,
		filename, contentType string,
		file io.Reader,
	) (*ai.SpeechTranscribeResponse, error)
}

type Service struct {
	transcriber Transcriber
}

// Create a speech Service
func NewService(transcriber Transcriber) *Service {
	return &Service{
		transcriber: transcriber,
	}
}

// Validate the audio upload and returns the transcribed text
func (s *Service) Transcribe(
	ctx context.Context,
	req TranscribeRequest,
	file io.Reader,
) (*TranscribeResponse, error) {
	if s.transcriber == nil {
		return nil, errors.New("speech transcriber is not configured")
	}

	content, mediaType, err := validateAudio(
		file,
		req.Filename,
		req.ContentType,
	)
	if err != nil {
		return nil, err
	}

	result, err := s.transcriber.TranscribeSpeech(
		ctx,
		filepath.Base(req.Filename),
		mediaType,
		bytes.NewReader(content),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAIUnavailable, err)
	}

	if result == nil {
		return nil, fmt.Errorf(
			"%w: empty response",
			ErrAIUnavailable,
		)
	}

	return &TranscribeResponse{
		Text:                result.Text,
		Language:            result.Language,
		LanguageProbability: result.LanguageProbability,
	}, nil
}

func validateAudio(
	file io.Reader,
	filename, contentType string,
) ([]byte, string, error) {
	if file == nil {
		return nil, "", fmt.Errorf("%w: file is required", ErrInvalidAudio)
	}

	baseName := strings.TrimSpace(filepath.Base(filename))
	if baseName == "" || baseName == "." {
		return nil, "", fmt.Errorf(
			"%w: filename is required",
			ErrInvalidAudio,
		)
	}

	ext := strings.ToLower(filepath.Ext(baseName))
	if !allowedExtensions[ext] {
		return nil, "", ErrUnsupportedFormat
	}

	mediaType, err := normalizeContentType(contentType)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrUnsupportedFormat, err)
	}

	content, err := io.ReadAll(io.LimitReader(file, maxAudioSize+1))
	if err != nil {
		return nil, "", fmt.Errorf(
			"%w: read audio file: %w",
			ErrInvalidAudio,
			err,
		)
	}

	if len(content) == 0 {
		return nil, "", fmt.Errorf("%w: file is empty", ErrInvalidAudio)
	}

	if int64(len(content)) > maxAudioSize {
		return nil, "", ErrFileTooLarge
	}

	detected := http.DetectContentType(content)
	if isRejectedDetectedType(detected) {
		return nil, "", ErrUnsupportedFormat
	}

	return content, mediaType, nil
}

func normalizeContentType(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}

	mediaType, _, err := mime.ParseMediaType(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid content type: %w", err)
	}

	mediaType = strings.ToLower(mediaType)
	if isAllowedMediaType(mediaType) {
		return mediaType, nil
	}

	return "", fmt.Errorf("disallowed content type %q", mediaType)
}

func isAllowedMediaType(mediaType string) bool {
	if strings.HasPrefix(mediaType, "audio/") {
		return true
	}

	switch mediaType {
	case "application/octet-stream",
		"application/ogg",
		"video/mp4",
		"video/webm":
		return true
	default:
		return false
	}
}

func isRejectedDetectedType(detected string) bool {
	return strings.HasPrefix(detected, "image/") ||
		strings.HasPrefix(detected, "text/") ||
		detected == "application/pdf" ||
		detected == "application/zip"
}
