package user

import (
	"context"
	"errors"
	"fmt"

	models "expense-tracker/models/entities"
	"expense-tracker/models/enum"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const whereID = "id = ?"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrForbidden    = errors.New("forbidden")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) GetProfile(
	ctx context.Context,
	userID string,
) (*ProfileResponse, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	var user models.User

	// Find user by ID
	err = s.db.WithContext(ctx).
		First(&user, whereID, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}

		return nil, fmt.Errorf("get user profile: %w", err)
	}

	return &ProfileResponse{
		ID:         user.ID.String(),
		Name:       user.Name,
		Email:      user.Email,
		ProfileURL: user.ProfileURL,
	}, nil
}

func (s *Service) UpdateProfile(
	ctx context.Context,
	userID string,
	req UpdateProfileRequest,
) (*ProfileResponse, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Update profile
	result := s.db.WithContext(ctx).
		Model(&models.User{}).
		Where(whereID, id).
		Updates(map[string]any{
			"name":        req.Name,
			"profile_url": req.ProfileURL,
		})

	if result.Error != nil {
		return nil, fmt.Errorf("update user profile: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return nil, ErrUserNotFound
	}

	return s.GetProfile(ctx, userID)
}

func (s *Service) DeleteUser(
	ctx context.Context,
	requesterID, targetID string,
) error {
	adminID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	userID, err := uuid.Parse(targetID)
	if err != nil {
		return ErrUserNotFound
	}

	var admin models.User

	// Check admin role
	err = s.db.WithContext(ctx).
		First(&admin, whereID, adminID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrForbidden
		}

		return fmt.Errorf("check admin: %w", err)
	}

	if admin.Role != enum.RoleAdmin {
		return ErrForbidden
	}

	// Delete user
	result := s.db.WithContext(ctx).
		Delete(&models.User{}, whereID, userID)

	if result.Error != nil {
		return fmt.Errorf("delete user: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}
