package slip

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"time"

	_ "golang.org/x/image/webp"

	"expense-tracker/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const maxSlipSize = 10 * 1024 * 1024

type Service struct {
	db       *gorm.DB
	provider Provider
	storage  ObjectStorage
}

type ObjectStorage interface {
	Upload(
		ctx context.Context,
		objectKey string,
		reader io.Reader,
		size int64,
		contentType string,
	) error

	Delete(ctx context.Context, objectKey string) error
}

func NewService(
	db *gorm.DB,
	provider Provider,
	storage ObjectStorage,
) *Service {
	return &Service{
		db:       db,
		provider: provider,
		storage:  storage,
	}
}

func (s *Service) ParseSlip(
	ctx context.Context,
	req ParseSlipRequest,
	file io.Reader,
) (*HybridSlipResponse, error) {

	// Validate dependencies
	if s.db == nil {
		return nil, errors.New("database is not configured")
	}

	if s.provider == nil {
		return nil, errors.New("AI provider is not configured")
	}

	if s.storage == nil {
		return nil, errors.New("storage is not configured")
	}

	// Validate request
	if req.UserID == uuid.Nil {
		return nil, errors.New("invalid user ID")
	}

	if strings.TrimSpace(req.Filename) == "" {
		return nil, errors.New("filename is required")
	}

	if strings.TrimSpace(req.ContentType) == "" {
		return nil, errors.New("content type is required")
	}

	req.ContentType = strings.ToLower(
		strings.TrimSpace(req.ContentType),
	)

	if file == nil {
		return nil, errors.New("file is required")
	}

	// Read file with size limit
	content, err := io.ReadAll(
		io.LimitReader(file, maxSlipSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("read slip file: %w", err)
	}

	if len(content) == 0 {
		return nil, errors.New("file is empty")
	}

	if int64(len(content)) > maxSlipSize {
		return nil, errors.New("file exceeds maximum size")
	}

	detectType := http.DetectContentType(content)

	allowedType := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}

	if !allowedType[detectType] {
		return nil, errors.New("unsupported file type")
	}

	if detectType != req.ContentType {
		return nil, errors.New("file content type does not match declared content type")
	}

	// Decode Image Validation
	_, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("invalid image file: %w", err)
	}

	allowedFormats := map[string]bool{
		"jpeg": true,
		"png":  true,
		"webp": true,
	}

	if !allowedFormats[format] {
		return nil, errors.New("unsupported image format")
	}

	// Validate file extension
	extension := strings.ToLower(filepath.Ext(req.Filename))

	allowedExtension := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
	}

	if allowedExtension[extension] != detectType {
		return nil, errors.New("file extension does not match content type")
	}

	// Generate unique object key
	objectKey := path.Join(
		"slips",
		req.UserID.String(),
		uuid.NewString()+extension,
	)

	// Upload file to MinIO
	if err := s.storage.Upload(
		ctx,
		objectKey,
		bytes.NewReader(content),
		int64(len(content)),
		req.ContentType,
	); err != nil {
		return nil, fmt.Errorf("upload slip to storage: %w", err)
	}

	// Create Slip record
	slipRecord := models.Slip{
		UserID:       req.UserID,
		FileURL:      objectKey,
		DocumentType: "bank_slip",
		MimeType:     req.ContentType,
		Status:       models.Pending,
		OCRStatus:    models.OCRPending,
	}

	if err := s.db.WithContext(ctx).Create(&slipRecord).Error; err != nil {
		if deleteErr := s.storage.Delete(ctx, objectKey); deleteErr != nil {
			return nil, fmt.Errorf(
				"create slip: %v; upload file: %w",
				err,
				deleteErr,
			)
		}

		return nil, fmt.Errorf("create slip: %w", err)
	}

	// Update OCR status
	if err := s.db.WithContext(ctx).
		Model(&slipRecord).
		Update("ocr_status", models.OCRProcessing).Error; err != nil {

		updateCtx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			5*time.Second,
		)
		defer cancel()

		_ = s.db.WithContext(updateCtx).
			Model(&slipRecord).
			Update("ocr_error", err.Error()).Error

		return nil, fmt.Errorf("update OCR status: %w", err)
	}

	// Call AI Provider
	result, err := s.provider.ParseSlip(
		ctx,
		req.Filename,
		req.ContentType,
		bytes.NewReader(content),
	)

	if err != nil {
		return s.handleOCRFailure(ctx, &slipRecord, err)
	}

	if result == nil {
		return s.handleOCRFailure(
			ctx,
			&slipRecord,
			errors.New("AI provider returned empty result"),
		)
	}

	// Mark OCR as compleeted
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

	amountValid := amountErr == nil && amount.GreaterThan(decimal.Zero)

	dateValid := result.TransactionDatetime != nil && !result.TransactionDatetime.IsZero()

	transactionTypeValid := req.Type != nil &&
		(*req.Type == string(models.Income) || *req.Type == string(models.Expense))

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

	// Require user review if validation fails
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

	// Prepare transaction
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

		result := tx.Model(&slipRecord).Updates(map[string]interface{}{
			"transaction_id": transaction.ID,
			"status":         models.Verified,
		})

		if result.Error != nil {
			return fmt.Errorf("update slip: %w", result.Error)
		}

		if result.RowsAffected == 0 {
			return errors.New("slip record not found")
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

func (s *Service) handleOCRFailure(
	ctx context.Context,
	slipRecord *models.Slip,
	parseErr error,
) (*HybridSlipResponse, error) {
	updateCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer cancel()

	updateErr := s.db.WithContext(updateCtx).
		Model(slipRecord).
		Updates(map[string]interface{}{
			"ocr_status": models.OCRFailed,
			"status":     models.Pending,
			"ocr_error":  parseErr.Error(),
		}).Error

	if updateErr != nil {
		return nil, fmt.Errorf(
			"OCR failed: %v; update slip status: %w",
			parseErr,
			updateErr,
		)
	}

	return &HybridSlipResponse{
		SlipID:         slipRecord.ID,
		Status:         string(models.Pending),
		OCRStatus:      string(models.OCRFailed),
		ReviewRequired: true,
		Message:        "OCR failed. Please review or enter transaction detail manually.",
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
