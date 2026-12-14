package ai

import (
	"context"
	"encoding/json"
	"io"
)

type SlipParseResponse struct {
	Provider            *string            `json:"provider"`
	Bank                *string            `json:"bank"`
	TransactionType     *string            `json:"transaction_type"`
	Status              *string            `json:"status"`
	Sender              *string            `json:"sender"`
	Reciver             *string            `json:"reciver"`
	Merchant            *string            `json:"merchant"`
	PaymentChanel       *string            `json:"payment_channel"`
	Amount              *json.Number       `json:"amount"`
	Fee                 *json.Number       `json:"fee"`
	TransactionDatetime *string            `json:"transaction_datetime"`
	FieldConfidence     map[string]float64 `json:"field_confidence"`
}

// Send a slip image to the AI service for OCR parsing
func (c *Client) ParseSlip(
	ctx context.Context,
	filename, contentType string,
	file io.Reader,
) (*SlipParseResponse, error) {
	var result SlipParseResponse
	if err := c.postMultipart(
		ctx,
		"/api/v1/slip",
		filename,
		contentType,
		file,
		&result,
	); err != nil {
		return nil, err
	}

	return &result, nil
}
