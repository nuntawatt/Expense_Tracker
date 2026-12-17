package transaction

import (
	"context"
	"errors"
	"fmt"
	"time"

	models "expense-tracker/models/entities"
	"expense-tracker/models/enum"
	"expense-tracker/pkg/ai"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	ErrInvalidTransactionType = errors.New("invalid transaction type")
	ErrInvalidAmount          = errors.New("invalid amount")
	ErrInvalidTransactionDate = errors.New("invalid transaction date")
	ErrInvalidCategory        = errors.New("invalid category")
)

type Service struct {
	aiClient *ai.Client
	db       *gorm.DB
}

func NewService(aiClient *ai.Client, db *gorm.DB) *Service {
	return &Service{aiClient: aiClient, db: db}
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

func (s *Service) CreateTransaction(
	ctx context.Context,
	userID uuid.UUID,
	req CreateTransactionRequest,
) (*models.Transaction, error) {

	// Validate transaction type
	if req.Type != "income" && req.Type != "expense" {
		return nil, ErrInvalidTransactionType
	}

	// Parse category ID
	categoryID, err := uuid.Parse(req.CategoryID)
	if err != nil {
		return nil, ErrInvalidCategory
	}

	// Parse amount
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil || !amount.IsPositive() {
		return nil, ErrInvalidAmount
	}

	// Parse transaction date
	transactionDate, err := time.Parse(
		time.RFC3339,
		req.TransactionDate,
	)
	if err != nil {
		return nil, ErrInvalidTransactionDate
	}

	// Check category ownership
	var category models.Category

	err = s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", categoryID, userID).
		First(&category).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCategory
	}

	if err != nil {
		return nil, fmt.Errorf("find category: %w", err)
	}

	// Check category type
	if string(category.Type) != req.Type {
		return nil, ErrInvalidCategory
	}

	// Create transaction
	transaction := models.Transaction{
		UserID:          userID,
		CategoryID:      categoryID,
		Type:            enum.TransactionType(req.Type),
		Amount:          amount,
		Description:     req.Description,
		TransactionDate: transactionDate,
	}

	if err := s.db.WithContext(ctx).Create(&transaction).Error; err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	return &transaction, nil
}
