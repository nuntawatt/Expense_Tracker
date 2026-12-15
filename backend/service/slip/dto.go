package slip

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ParseSlipRequest struct {
	UserID      uuid.UUID
	FileURL     string
	Filename    string
	ContentType string

	CategoryID *uuid.UUID
	Type       *string
}

type ParseSlipResponse struct {
	Provider            *string            `json:"provider"`
	Bank                *string            `json:"bank"`
	TransactionType     *string            `json:"transaction_type"`
	Status              *string            `json:"status"`
	Sender              *string            `json:"sender"`
	Receiver            *string            `json:"receiver"`
	Merchant            *string            `json:"merchant"`
	PaymentChannel      *string            `json:"payment_channel"`
	Amount              *json.Number       `json:"amount"`
	Fee                 *json.Number       `json:"fee"`
	TransactionDatetime *time.Time         `json:"transaction_datetime"`
	FieldConfidence     map[string]float64 `json:"field_confidence"`
}

type SlipResponse struct {
	ID            uuid.UUID  `json:"id"`
	TransactionID *uuid.UUID `json:"transaction_id,omitempty"`
	Status        string     `json:"status"`
	OCRStatus     string     `json:"ocr_status"`
	ImageURL      string     `json:"image_url"`
	CreatedAt     time.Time  `json:"created_at"`
}

type HybridSlipResponse struct {
	SlipID              uuid.UUID        `json:"slip_id"`
	TransactionID       *uuid.UUID       `json:"transaction_id,omitempty"`
	Status              string           `json:"status"`
	OCRStatus           string           `json:"ocr_status"`
	ReviewRequired      bool             `json:"review_required"`
	Message             string           `json:"message"`
	Amount              *decimal.Decimal `json:"amount,omitempty"`
	TransactionDatetime *time.Time       `json:"transaction_datetime,omitempty"`
	Merchant            *string          `json:"merchant,omitempty"`
}
