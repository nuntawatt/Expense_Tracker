package jwt

import (
	"errors"
	"fmt"
	"strings"
	"time"

	golangjwt "github.com/golang-jwt/jwt/v5"
)

const tokenDuration = time.Hour

var (
	ErrToken  = errors.New("invalid token")
	ErrMethod = errors.New("invalid signing method")
)

type Claims struct {
	golangjwt.RegisteredClaims
}

func GenerateToken(userID string, secret string) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return "", errors.New("JWT secret is empty")
	}

	now := time.Now()

	claims := Claims{
		RegisteredClaims: golangjwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  golangjwt.NewNumericDate(now),
			ExpiresAt: golangjwt.NewNumericDate(now.Add(tokenDuration)),
		},
	}

	token := golangjwt.NewWithClaims(
		golangjwt.SigningMethodHS256,
		claims,
	)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}

	return tokenString, nil
}

func ValidateToken(tokenString string, secret string) (*Claims, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("JWT secret is empty")
	}

	claims := &Claims{}

	token, err := golangjwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *golangjwt.Token) (any, error) {
			if token.Method != golangjwt.SigningMethodHS256 {
				return nil, ErrMethod
			}

			return []byte(secret), nil
		},
		golangjwt.WithValidMethods([]string{
			golangjwt.SigningMethodHS256.Alg(),
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrToken, err)
	}

	if !token.Valid ||
		claims.Subject == "" ||
		claims.ExpiresAt == nil ||
		claims.IssuedAt == nil {
		return nil, ErrToken
	}

	return claims, nil
}
