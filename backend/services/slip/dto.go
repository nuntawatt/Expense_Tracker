package slip

import (
	"encoding/json"
	"time"
)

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
