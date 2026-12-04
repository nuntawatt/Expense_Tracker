package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"expense-tracker/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

const (
	defaultProfileURL = "https://i.pinimg.com/1200x/81/8b/7e/818b7e92210d0afdbbb2f1f84247e1c4.jpg"
	tokenDuration     = 1 * time.Hour
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Signup(
	ctx context.Context,
	req SignupRequest,
) (*SignupResponse, error) {

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is not configured")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.TrimSpace(req.Username)

	var existingUser models.User

	err := s.db.WithContext(ctx).
		Where("email = ?", email).
		First(&existingUser).Error

	if err == nil {
		return nil, ErrEmailAlreadyExists
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// set default profile URL
	profileURL := defaultProfileURL

	user := &models.User{
		Name:         username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		ProfileURL:   &profileURL,
	}

	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	// generate jwt
	token, err := generateToken(user.ID.String(), jwtSecret)
	if err != nil {
		return nil, err
	}

	return &SignupResponse{
		User: SignupUserResponse{
			ID:         user.ID.String(),
			Name:       user.Name,
			Email:      user.Email,
			ProfileURL: user.ProfileURL,
		},
		Token: token,
	}, nil
}

func (s *Service) Signin(
	ctx context.Context,
	req SigninRequest,
) (*SigninResponse, error) {

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is not configured")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User

	err := s.db.WithContext(ctx).
		Where("email = ?", email).
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	// verify password
	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := generateToken(user.ID.String(), jwtSecret)
	if err != nil {
		return nil, err
	}

	return &SigninResponse{
		User: SignupUserResponse{
			ID:         user.ID.String(),
			Name:       user.Name,
			Email:      user.Email,
			ProfileURL: user.ProfileURL,
		},
		Token: token,
	}, nil
}

func generateToken(userID string, secret string) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenDuration)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("generate JWT: %w", err)
	}

	return tokenString, nil
}
