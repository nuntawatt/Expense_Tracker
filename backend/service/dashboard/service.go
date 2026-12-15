package dashboard

import (
	"context"
	"errors"
	"fmt"
	"time"

	models "expense-tracker/models/entities"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const (
	incomeType  = "income"
	expenseType = "expense"
)

var (
	ErrInvalidDateRange = errors.New("invalid date range")
	ErrInvalidGroupBy   = errors.New("group_by must be day or month")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

// Summary

func (s *Service) GetSummary(
	ctx context.Context,
	userID uuid.UUID,
	from, to *time.Time,
) (*SummaryResponse, error) {
	if err := validateDateRange(from, to); err != nil {
		return nil, err
	}

	income, err := s.sumTransactions(
		ctx,
		userID,
		incomeType,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("get total income: %w", err)
	}

	expense, err := s.sumTransactions(
		ctx,
		userID,
		expenseType,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("get total expense: %w", err)
	}

	return &SummaryResponse{
		TotalIncome:  income,
		TotalExpense: expense,
		Balance:      income.Sub(expense),
	}, nil
}

func (s *Service) sumTransactions(
	ctx context.Context,
	userID uuid.UUID,
	txType string,
	from, to *time.Time,
) (decimal.Decimal, error) {
	var total decimal.Decimal

	query := s.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("user_id = ?", userID).
		Where("type = ?", txType)

	if from != nil {
		query = query.Where("transaction_date >= ?", *from)
	}

	if to != nil {
		query = query.Where("transaction_date < ?", *to)
	}

	if err := query.Scan(&total).Error; err != nil {
		return decimal.Zero, err
	}

	return total, nil
}

func validateDateRange(from, to *time.Time) error {
	if (from == nil) != (to == nil) {
		return ErrInvalidDateRange
	}

	if from != nil && !from.Before(*to) {
		return ErrInvalidDateRange
	}

	return nil
}
