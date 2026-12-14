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
	"strings"
	"time"
)

const defaultTimeout = 120 * time.Second

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

// Send text to the AI service to extract transaction fields
func (c *Client) ExtractTransaction(
	ctx context.Context,
	text string,
) (*ExtractResponse, error) {
	jsonBody, err := json.Marshal(ExtractRequest{Text: text})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var result ExtractResponse
	if err := c.doPost(
		ctx,
		"/api/v1/transaction",
		"application/json",
		bytes.NewReader(jsonBody),
		&result,
	); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) postMultipart(
	ctx context.Context,
	path, filename, contentType string,
	file io.Reader,
	dst any,
) error {
	if file == nil {
		return fmt.Errorf("file reader is required")
	}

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
	if strings.TrimSpace(contentType) != "" {
		header.Set("Content-Type", contentType)
	}

	part, err := writer.CreatePart(header)
	if err != nil {
		return fmt.Errorf("create multipart file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("write multipart file: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("close multipart writer: %w", err)
	}

	return c.doPost(ctx, path, writer.FormDataContentType(), &body, dst)
}

func (c *Client) doPost(
	ctx context.Context,
	path, contentType string,
	body io.Reader,
	dst any,
) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+path,
		body,
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request to AI service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

		return fmt.Errorf(
			"AI service returned status %d: %s",
			resp.StatusCode,
			string(errorBody),
		)
	}

	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()

	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("decode AI response: %w", err)
	}

	return nil
}
