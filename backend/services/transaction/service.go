package transaction

import (
	"context"
	"fmt"

	"expense-tracker/pkg/ai"
)

type Service struct {
	aiClient *ai.Client
}

func NewService(aiClient *ai.Client) *Service {
	return &Service{
		aiClient: aiClient,
	}
}

func (s *Service) ExtractTransaction(
	ctx context.Context,
	req ExtractTransactionRequest,
) (*ExtractTransactionResponse, error) {

	result, err := s.aiClient.ExtractTransaction(ctx, req.Text)
	if err != nil {
		return nil, fmt.Errorf("extract transaction: %w", err)
	}

	return &ExtractTransactionResponse{
		Amount:              result.Amount,
		TransactionType:     result.TransactionType,
		TransactionDatetime: result.TransactionDatetime,
		Description:         result.Description,
	}, nil
}
