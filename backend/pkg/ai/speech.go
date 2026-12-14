package ai

import (
	"context"
	"io"
)

type SpeechTranscribeResponse struct {
	Text                string   `json:"text"`
	Language            *string  `json:"language"`
	LanguageProbability *float64 `json:"language_probability"`
}

// Send an audio file to the AI service for speech-to-text
func (c *Client) TranscribeSpeech(
	ctx context.Context,
	filename, contentType string,
	file io.Reader,
) (*SpeechTranscribeResponse, error) {
	var result SpeechTranscribeResponse
	if err := c.postMultipart(
		ctx,
		"/api/v1/speech-to-text",
		filename,
		contentType,
		file,
		&result,
	); err != nil {
		return nil, err
	}

	return &result, nil
}
