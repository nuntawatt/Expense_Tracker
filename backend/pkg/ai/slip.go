package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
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

func (c *Client) ParseSlip(
	ctx context.Context,
	filename string,
	contentType string,
	file io.Reader,
) (*SlipParseResponse, error) {
	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	header := make(textproto.MIMEHeader)
	header.Set(
		"Content-Disposition",
		mime.FormatMediaType("form-data", map[string]string{
			"name":     "file",
			"filename": filename,
		}),
	)
	header.Set("Content-Type", contentType)

	part, err := writer.CreatePart(header)
	if err != nil {
		return nil, fmt.Errorf("create multipart file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("write multipart file: %w", &err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	endpoint := c.baseURL + "/api/v1/slips/parse"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		&body,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send slip to AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

		return nil, fmt.Errorf(
			"AI service returned status %d: %s",
			resp.StatusCode,
			string(errorBody),
		)
	}

	var result SlipParseResponse

	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()

	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("decode slip response: %w", err)
	}

	return &result, nil
}
