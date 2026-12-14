package slip

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"path"

	// Register image decode
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	_ "golang.org/x/image/webp"

	"expense-tracker/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const (
	maxSlipSize = 10 * 1024 * 1024

	contentTypeJPEG = "image/jpeg"
	contentTypePNG  = "image/png"
	contentTypeWebP = "image/webp"
)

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

	// 1. Validate dependencies
	if s.db == nil || s.provider == nil || s.storage == nil {
		return nil, errors.New("service dependencies are not configured")
	}

	// 2. Validate request
	if req.UserID == uuid.Nil {
		return nil, errors.New("invalid user ID")
	}

	if strings.TrimSpace(req.Filename) == "" {
		return nil, errors.New("filename is required")
	}

	req.ContentType = strings.ToLower(
		strings.TrimSpace(req.ContentType),
	)

	if req.ContentType == "" {
		return nil, errors.New("content type is required")
	}

	// 3. Validate image
	content, extension, err := validateImage(
		file,
		req.Filename,
		req.ContentType,
	)
	if err != nil {
		return nil, fmt.Errorf("validate slip image: %w", err)
	}

	// 4. Generate unique object key
	objectKey := path.Join(
		"slips",
		req.UserID.String(),
		uuid.NewString()+extension,
	)

	// 5. Upload image to MinIO
	if err := s.storage.Upload(
		ctx,
		objectKey,
		bytes.NewReader(content),
		int64(len(content)),
		req.ContentType,
	); err != nil {
		return nil, fmt.Errorf("upload slip to storage: %w", err)
	}

	// 6. Create Slip record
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
				"create slip: %v; delete uploaded file: %w",
				err,
				deleteErr,
			)
		}

		return nil, fmt.Errorf("create slip: %w", err)
	}

	// 7. Update OCR status to Processing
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

	// 8. Call AI Provider
	ocrResult, err := s.provider.ParseSlip(
		ctx,
		req.Filename,
		req.ContentType,
		bytes.NewReader(content),
	)
	if err != nil {
		return s.handleOCRFailure(ctx, &slipRecord, err)
	}

	if ocrResult == nil {
		return s.handleOCRFailure(
			ctx,
			&slipRecord,
			errors.New("AI provider returned empty result"),
		)
	}

	// 9. Update OCR status to Completed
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

	// 10. Validate extracted data
	amount, amountErr := parseAmount(ocrResult.Amount)

	amountValid := amountErr == nil &&
		amount.GreaterThan(decimal.Zero)

	dateValid := ocrResult.TransactionDatetime != nil &&
		!ocrResult.TransactionDatetime.IsZero()

	transactionTypeValid := req.Type != nil &&
		(*req.Type == string(models.Income) ||
			*req.Type == string(models.Expense))

	// 11. Validate category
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

	// 12. Require user review if validation fails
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
			TransactionDatetime: ocrResult.TransactionDatetime,
			Merchant:            ocrResult.Merchant,
		}, nil
	}

	// 13. Prepare transaction
	transaction := models.Transaction{
		UserID:          req.UserID,
		CategoryID:      *req.CategoryID,
		Type:            models.TransactionType(*req.Type),
		Amount:          amount,
		Description:     ocrResult.Merchant,
		TransactionDate: *ocrResult.TransactionDatetime,
	}

	// 14. Save transaction and update slip atomically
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

	// 15. Return success response
	return &HybridSlipResponse{
		SlipID:              slipRecord.ID,
		TransactionID:       &transaction.ID,
		Status:              string(models.Verified),
		OCRStatus:           string(models.OCRCompleted),
		ReviewRequired:      false,
		Message:             "Slip parsed and transaction saved successfully",
		Amount:              &amount,
		TransactionDatetime: ocrResult.TransactionDatetime,
		Merchant:            ocrResult.Merchant,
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

func validateImage(
	file io.Reader,
	filename string,
	contentType string,
) ([]byte, string, error) {
	if file == nil {
		return nil, "", errors.New("file is required")
	}

	content, err := io.ReadAll(
		io.LimitReader(file, maxSlipSize+1),
	)
	if err != nil {
		return nil, "", fmt.Errorf("read slip file: %w", err)
	}

	if len(content) == 0 {
		return nil, "", errors.New("file is empty")
	}

	if int64(len(content)) > maxSlipSize {
		return nil, "", errors.New("file exceeds maximum size")
	}

	detectType := http.DetectContentType(content)

	allowedTypes := map[string]bool{
		contentTypeJPEG: true,
		contentTypePNG:  true,
		contentTypeWebP: true,
	}

	if !allowedTypes[detectType] {
		return nil, "", errors.New("unsupported file type")
	}

	if detectType != contentType {
		return nil, "", errors.New(
			"file content type does not match declared content type",
		)
	}

	_, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, "", fmt.Errorf("invalid image file: %w", err)
	}

	allowedFormats := map[string]bool{
		"jpeg": true,
		"png":  true,
		"webp": true,
	}

	if !allowedFormats[format] {
		return nil, "", errors.New("unsupported image format")
	}

	extension := strings.ToLower(filepath.Ext(filename))

	allowedExtensions := map[string]string{
		".jpg":  contentTypeJPEG,
		".jpeg": contentTypeJPEG,
		".png":  contentTypePNG,
		".webp": contentTypeWebP,
	}

	if allowedExtensions[extension] != detectType {
		return nil, "", errors.New(
			"file extension does not match content type",
		)
	}

	return content, extension, nil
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
