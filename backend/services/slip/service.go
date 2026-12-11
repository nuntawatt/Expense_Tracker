package slip

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"expense-tracker/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Service struct {
	db       *gorm.DB
	provider Provider
}

func NewService(db *gorm.DB, provider Provider) *Service {
	return &Service{
		db:       db,
		provider: provider,
	}
}

func (s *Service) ParseSlip(
	ctx context.Context,
	req ParseSlipRequest,
	file io.Reader,
) (*HybridSlipResponse, error) {

	// Validate request
	if req.UserID == uuid.Nil {
		return nil, errors.New("invalid user ID")
	}

	if strings.TrimSpace(req.FileURL) == "" {
		return nil, errors.New("file URL is required")
	}

	if strings.TrimSpace(req.Filename) == "" {
		return nil, errors.New("filename is required")
	}

	if file == nil {
		return nil, errors.New("file is required")
	}

	// Create Slip record
	slipRecord := models.Slip{
		UserID:       req.UserID,
		FileURL:      req.FileURL,
		DocumentType: "bank_slip",
		MimeType:     req.ContentType,
		Status:       models.Pending,
		OCRStatus:    models.OCRPending,
	}

	if err := s.db.WithContext(ctx).Create(&slipRecord).Error; err != nil {
		return nil, fmt.Errorf("create slip: %w", err)
	}

	// 3. Update OCR status
	if err := s.db.WithContext(ctx).
		Model(&slipRecord).
		Update("ocr_status", models.OCRProcessing).Error; err != nil {
		return nil, fmt.Errorf("update OCR status: %w", err)
	}

	// Call AI Provider
	result, err := s.provider.ParseSlip(
		ctx,
		req.Filename,
		req.ContentType,
		file,
	)

	if err != nil {
		updateErr := s.db.WithContext(ctx).
			Model(&slipRecord).
			Updates(map[string]interface{}{
				"ocr_status": models.OCRFailed,
				"status":     models.Failed,
				"ocr_error":  err.Error(),
			}).Error

		if updateErr != nil {
			return nil, fmt.Errorf(
				"parse slip: %v; update slip status: %w",
				err,
				updateErr,
			)
		}

		return nil, fmt.Errorf("parse slip: %w", err)
	}

	// Mark OCR as completed
	processedAt := time.Now()

	if err := s.db.WithContext(ctx).
		Model(&slipRecord).
		Updates(map[string]interface{}{
			"ocr_status":       models.OCRCompleted,
			"ocr_processed_at": processedAt,
			"ocr_error":        nil,
		}).Error; err != nil {
		return nil, fmt.Errorf("update OCR result: %w", err)
	}

	// Validate extracted amount
	amount, amountErr := parseAmount(result.Amount)

	amountValid := amountErr == nil &&
		amount.GreaterThan(decimal.Zero)

	dateValid := result.TransactionDatetime != nil &&
		!result.TransactionDatetime.IsZero()

	// Validate transaction input
	transactionTypeValid := req.Type != nil &&
		(*req.Type == string(models.Income) ||
			*req.Type == string(models.Expense))

	categoryValid := false

	if req.CategoryID != nil &&
		*req.CategoryID != uuid.Nil &&
		transactionTypeValid {

		var exists bool

		err := s.db.WithContext(ctx).Raw(`
			SELECT EXISTS (
				SELECT 1
				FROM categories
				WHERE id = ?
				  AND user_id = ?
				  AND type = ?
			)
		`,
			*req.CategoryID,
			req.UserID,
			*req.Type,
		).Scan(&exists).Error

		if err != nil {
			return nil, fmt.Errorf("validate category: %w", err)
		}

		categoryValid = exists
	}

	// Decide whether to auto save
	if !amountValid ||
		!dateValid ||
		!transactionTypeValid ||
		!categoryValid {

		return &HybridSlipResponse{
			SlipID:              slipRecord.ID,
			Status:              string(models.Pending),
			OCRStatus:           string(models.OCRCompleted),
			ReviewRequired:      true,
			Message:             "Slip requires user review",
			Amount:              amountPointer(amount, amountErr),
			TransactionDatetime: result.TransactionDatetime,
			Merchant:            result.Merchant,
		}, nil
	}

	transaction := models.Transaction{
		UserID:          req.UserID,
		CategoryID:      *req.CategoryID,
		Type:            models.TransactionType(*req.Type),
		Amount:          amount,
		Description:     result.Merchant,
		TransactionDate: *result.TransactionDatetime,
	}

	// Save Transaction and update Slip atomically
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		if err := tx.Create(&transaction).Error; err != nil {
			return fmt.Errorf("create transaction: %w", err)
		}

		if err := tx.Model(&slipRecord).Updates(map[string]interface{}{
			"transaction_id": transaction.ID,
			"status":         models.Verified,
		}).Error; err != nil {
			return fmt.Errorf("update slip: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("auto save transaction: %w", err)
	}

	return &HybridSlipResponse{
		SlipID:              slipRecord.ID,
		TransactionID:       &transaction.ID,
		Status:              string(models.Verified),
		OCRStatus:           string(models.OCRCompleted),
		ReviewRequired:      false,
		Message:             "Slip parsed and transaction saved successfully",
		Amount:              &amount,
		TransactionDatetime: result.TransactionDatetime,
		Merchant:            result.Merchant,
	}, nil
}

func parseAmount(value *json.Number) (decimal.Decimal, error) {
	if value == nil {
		return decimal.Zero, errors.New("amount is missing")
	}

	amount, err := decimal.NewFromString(value.String())
	if err != nil {
		return decimal.Zero, fmt.Errorf("invalid amount: %w", err)
	}

	return amount, nil
}

func amountPointer(
	amount decimal.Decimal,
	err error,
) *decimal.Decimal {
	if err != nil {
		return nil
	}

	return &amount
}
