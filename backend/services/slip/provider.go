package slip

import (
	"context"
	"io"
	"time"

	"expense-tracker/pkg/ai"
)

type Provider interface {
	ParseSlip(
		ctx context.Context,
		filename string,
		contentType string,
		file io.Reader,
	) (*ParseSlipResponse, error)
}

type AIProvider struct {
	client *ai.Client
}

func NewAIProvider(client *ai.Client) *AIProvider {
	return &AIProvider{
		client: client,
	}
}

func parseThaiDatetime(value *string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}

	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return nil, err
	}

	parsedTime, err := time.ParseInLocation(
		"2006-01-02T15:04:05",
		*value,
		loc,
	)
	if err != nil {
		return nil, err
	}

	return &parsedTime, nil
}

func (p *AIProvider) ParseSlip(
	ctx context.Context,
	filename string,
	contentType string,
	file io.Reader,
) (*ParseSlipResponse, error) {
	result, err := p.client.ParseSlip(
		ctx,
		filename,
		contentType,
		file,
	)
	if err != nil {
		return nil, err
	}

	transactionDatetime, err := parseThaiDatetime(
		result.TransactionDatetime,
	)
	if err != nil {
		return nil, err
	}

	return &ParseSlipResponse{
		Provider:            result.Provider,
		Bank:                result.Bank,
		TransactionType:     result.TransactionType,
		Status:              result.Status,
		Sender:              result.Sender,
		Receiver:            result.Reciver,
		Merchant:            result.Merchant,
		PaymentChannel:      result.PaymentChanel,
		Amount:              result.Amount,
		Fee:                 result.Fee,
		TransactionDatetime: transactionDatetime,
		FieldConfidence:     result.FieldConfidence,
	}, nil
}