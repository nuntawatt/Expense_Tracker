package category

import (
	"context"
	"errors"
	"fmt"
	"strings"

	models "expense-tracker/models/entities"
	"expense-tracker/models/enum"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const whereIDAndUserID = "id = ? AND user_id = ?"

var (
	ErrInvalidUserID    = errors.New("invalid user id")
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryInUse    = errors.New("category is being used")
	ErrInvalidType      = errors.New("invalid category type")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Get all categories owned by the user
func (s *Service) GetCategories(
	ctx context.Context,
	userID string,
) ([]CategoryResponse, error) {
	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	var categories []models.Category

	err = s.db.WithContext(ctx).
		Where("user_id = ?", ownerID).
		Order("name ASC").
		Find(&categories).Error

	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}

	result := make([]CategoryResponse, 0, len(categories))

	for _, category := range categories {
		result = append(result, CategoryResponse{
			ID:   category.ID.String(),
			Name: category.Name,
			Type: string(category.Type),
		})
	}

	return result, nil
}

// Create a new category
func (s *Service) CreateCategories(
	ctx context.Context,
	userID string,
	req CreateCategoryRequest,
) (*CategoryResponse, error) {
	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	name := strings.TrimSpace(req.Name)
	categoryType := strings.ToLower(strings.TrimSpace(req.Type))

	if categoryType != "income" && categoryType != "expense" {
		return nil, ErrInvalidType
	}

	category := models.Category{
		UserID: ownerID,
		Name:   name,
		Type:   enum.TransactionType(categoryType),
	}

	if err := s.db.WithContext(ctx).Create(&category).Error; err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}

	return &CategoryResponse{
		ID:   category.ID.String(),
		Name: category.Name,
		Type: string(category.Type),
	}, nil
}

// Update category name
func (s *Service) UpdateCategories(
	ctx context.Context,
	userID, categoryID string,
	req UpdateCategoryRequest,
) (*CategoryResponse, error) {
	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidUserID
	}

	id, err := uuid.Parse(categoryID)
	if err != nil {
		return nil, ErrCategoryNotFound
	}

	name := strings.TrimSpace(req.Name)

	result := s.db.WithContext(ctx).
		Model(&models.Category{}).
		Where(whereIDAndUserID, id, ownerID).
		Update("name", name)

	if result.Error != nil {
		return nil, fmt.Errorf("update category: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return nil, ErrCategoryNotFound
	}

	var category models.Category

	if err := s.db.WithContext(ctx).
		Where(whereIDAndUserID, id, ownerID).
		First(&category).Error; err != nil {
		return nil, fmt.Errorf("get updated category: %w", err)
	}

	return &CategoryResponse{
		ID:   category.ID.String(),
		Name: category.Name,
		Type: string(category.Type),
	}, nil
}

// Delete category
func (s *Service) DeleteCategories(
	ctx context.Context,
	userID, categoryID string,
) error {
	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return ErrInvalidUserID
	}

	id, err := uuid.Parse(categoryID)
	if err != nil {
		return ErrCategoryNotFound
	}

	// Check whether transactions use this category
	var count int64

	err = s.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Where("user_id = ? AND category_id = ?", ownerID, id).
		Count(&count).Error

	if err != nil {
		return fmt.Errorf("check category usage: %w", err)
	}

	if count > 0 {
		return ErrCategoryInUse
	}

	result := s.db.WithContext(ctx).
		Where(whereIDAndUserID, id, ownerID).
		Delete(&models.Category{})

	if result.Error != nil {
		return fmt.Errorf("delete category: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return ErrCategoryNotFound
	}

	return nil
}
