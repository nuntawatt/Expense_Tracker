package slip

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	models "expense-tracker/models/entities"
	"expense-tracker/models/enum"
	"fmt"
	"image"
	"path"

	// Register image decoder for image.DecodeConfig
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	// Register WebP decoder for image.DecodeConfig
	_ "golang.org/x/image/webp"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

const (
	maxSlipSize = 10 * 1024 * 1024

	contentTypeJPEG = "image/jpeg"
	contentTypePNG  = "image/png"
	contentTypeWebP = "image/webp"

	imageURLTTL = time.Hour
)

var (
	ErrSlipNotFound   = errors.New("slip not found")
	ErrInvalidRequest = errors.New("invalid request")
	ErrInvalidImage   = errors.New("invalid image")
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

	URL(ctx context.Context, objectKey string, ttl time.Duration) (string, error)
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
	if s.db == nil || s.provider == nil || s.storage == nil {
		return nil, errors.New("service dependencies are not configured")
	}

	if err := validateRequest(&req); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}

	content, extension, err := validateImage(
		file,
		req.Filename,
		req.ContentType,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidImage, err)
	}

	slipRecord, err := s.saveSlip(ctx, req, content, extension)
	if err != nil {
		return nil, err
	}

	if err := s.setProcessing(ctx, slipRecord); err != nil {
		return nil, err
	}

	ocrResult, err := s.provider.ParseSlip(
		ctx,
		req.Filename,
		req.ContentType,
		bytes.NewReader(content),
	)
	if err != nil {
		return s.handleOCRFailure(ctx, slipRecord, err)
	}

	if ocrResult == nil {
		return s.handleOCRFailure(
			ctx,
			slipRecord,
			errors.New("AI provider returned empty result"),
		)
	}

	if err := s.setCompleted(ctx, slipRecord); err != nil {
		return nil, err
	}

	amount, amountErr := parseAmount(ocrResult.Amount)
	amountValid := amountErr == nil && amount.GreaterThan(decimal.Zero)
	dateValid := ocrResult.TransactionDatetime != nil &&
		!ocrResult.TransactionDatetime.IsZero()
	typeValid := validType(req.Type)

	categoryValid := false
	if typeValid {
		categoryValid, err = s.categoryOK(ctx, req)
		if err != nil {
			return nil, err
		}
	}

	if !amountValid || !dateValid || !typeValid || !categoryValid {
		return &HybridSlipResponse{
			SlipID:              slipRecord.ID,
			Status:              string(enum.Pending),
			OCRStatus:           string(enum.OCRCompleted),
			ReviewRequired:      true,
			Message:             "Slip requires user review",
			Amount:              amountPointer(amount, amountErr),
			TransactionDatetime: ocrResult.TransactionDatetime,
			Merchant:            ocrResult.Merchant,
		}, nil
	}

	transaction := models.Transaction{
		UserID:          req.UserID,
		CategoryID:      *req.CategoryID,
		Type:            enum.TransactionType(*req.Type),
		Amount:          amount,
		Description:     ocrResult.Merchant,
		TransactionDate: *ocrResult.TransactionDatetime,
	}

	if err := s.saveTx(
		ctx,
		slipRecord,
		&transaction,
	); err != nil {
		return nil, fmt.Errorf("auto save transaction: %w", err)
	}

	return &HybridSlipResponse{
		SlipID:              slipRecord.ID,
		TransactionID:       &transaction.ID,
		Status:              string(enum.Verified),
		OCRStatus:           string(enum.OCRCompleted),
		ReviewRequired:      false,
		Message:             "Slip parsed and transaction saved successfully",
		Amount:              &amount,
		TransactionDatetime: ocrResult.TransactionDatetime,
		Merchant:            ocrResult.Merchant,
	}, nil
}

// checks and normalizes the request
func validateRequest(req *ParseSlipRequest) error {
	if req.UserID == uuid.Nil {
		return errors.New("invalid user ID")
	}

	if strings.TrimSpace(req.Filename) == "" {
		return errors.New("filename is required")
	}

	req.ContentType = strings.ToLower(strings.TrimSpace(req.ContentType))
	if req.ContentType == "" {
		return errors.New("content type is required")
	}

	return nil
}

// uploads the image and creates the slip record
func (s *Service) saveSlip(
	ctx context.Context,
	req ParseSlipRequest,
	content []byte,
	extension string,
) (*models.Slip, error) {
	objectKey := path.Join(
		"slips",
		req.UserID.String(),
		uuid.NewString()+extension,
	)

	if err := s.storage.Upload(
		ctx,
		objectKey,
		bytes.NewReader(content),
		int64(len(content)),
		req.ContentType,
	); err != nil {
		return nil, fmt.Errorf("upload slip to storage: %w", err)
	}

	slipRecord := models.Slip{
		UserID:       req.UserID,
		FileURL:      objectKey,
		DocumentType: "bank_slip",
		MimeType:     req.ContentType,
		Status:       enum.Pending,
		OCRStatus:    enum.OCRPending,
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

	return &slipRecord, nil
}

// marks OCR as processing
func (s *Service) setProcessing(
	ctx context.Context,
	slipRecord *models.Slip,
) error {
	err := s.db.WithContext(ctx).
		Model(slipRecord).
		Update("ocr_status", enum.OCRProcessing).Error
	if err == nil {
		return nil
	}

	updateCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer cancel()

	_ = s.db.WithContext(updateCtx).
		Model(slipRecord).
		Update("ocr_error", err.Error()).Error

	return fmt.Errorf("update OCR status: %w", err)
}

// marks OCR as completed
func (s *Service) setCompleted(
	ctx context.Context,
	slipRecord *models.Slip,
) error {
	if err := s.db.WithContext(ctx).
		Model(slipRecord).
		Updates(map[string]interface{}{
			"ocr_status":       enum.OCRCompleted,
			"ocr_processed_at": time.Now(),
			"ocr_error":        nil,
		}).Error; err != nil {
		return fmt.Errorf("update OCR result: %w", err)
	}

	return nil
}

// reports whether the type is income or expense
func validType(t *string) bool {
	return t != nil &&
		(*t == string(enum.Income) || *t == string(enum.Expense))
}

// reports whether the category belongs to the user and matches the type
func (s *Service) categoryOK(
	ctx context.Context,
	req ParseSlipRequest,
) (bool, error) {
	if req.CategoryID == nil || *req.CategoryID == uuid.Nil {
		return false, nil
	}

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
		return false, fmt.Errorf("validate category: %w", err)
	}

	return exists, nil
}

// creates the transaction and verifies the slip atomically
func (s *Service) saveTx(
	ctx context.Context,
	slipRecord *models.Slip,
	transaction *models.Transaction,
) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(transaction).Error; err != nil {
			return fmt.Errorf("create transaction: %w", err)
		}

		result := tx.Model(slipRecord).Updates(map[string]interface{}{
			"transaction_id": transaction.ID,
			"status":         enum.Verified,
		})
		if result.Error != nil {
			return fmt.Errorf("update slip: %w", result.Error)
		}

		if result.RowsAffected == 0 {
			return errors.New("slip record not found")
		}

		return nil
	})
}

// marks OCR as failed and returns a review response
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
			"ocr_status": enum.OCRFailed,
			"status":     enum.Pending,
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
		Status:         string(enum.Pending),
		OCRStatus:      string(enum.OCRFailed),
		ReviewRequired: true,
		Message:        "OCR failed. Please review or enter transaction detail manually.",
	}, nil
}

// validates size, type, format and extension.
func validateImage(
	file io.Reader,
	filename, contentType string,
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

// converts the OCR amount to a decimal.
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

// returns nil if the amount is invalid.
func amountPointer(
	amount decimal.Decimal,
	err error,
) *decimal.Decimal {
	if err != nil {
		return nil
	}

	return &amount
}

// GetSlip returns the user's slip with a temporary image URL.
func (s *Service) GetSlip(
	ctx context.Context,
	userID, slipID uuid.UUID,
) (*SlipResponse, error) {
	var slip models.Slip

	err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", slipID, userID).
		First(&slip).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSlipNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get slip: %w", err)
	}

	imageURL, err := s.storage.URL(ctx, slip.FileURL, imageURLTTL)
	if err != nil {
		return nil, fmt.Errorf("create image url: %w", err)
	}

	return &SlipResponse{
		ID:            slip.ID,
		TransactionID: slip.TransactionID,
		Status:        string(slip.Status),
		OCRStatus:     string(slip.OCRStatus),
		ImageURL:      imageURL,
		CreatedAt:     slip.CreatedAt,
	}, nil
}
