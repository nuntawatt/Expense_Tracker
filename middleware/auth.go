package middleware

import (
	"strings"

	appjwt "expense-tracker/pkg/jwt"

	"github.com/gofiber/fiber/v3"
)

const UserIDKey = "userID"

func Auth(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Get authorization header
		authHeader := c.Get("Authorization")

		parts := strings.SplitN(authHeader, " ", 2)

		// Check bearer token format
		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "unauthorized",
			})
		}

		// Validate JWT token
		claims, err := appjwt.ValidateToken(
			strings.TrimSpace(parts[1]),
			secret,
		)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "unauthorized",
			})
		}

		// Store user ID for next handler
		c.Locals(UserIDKey, claims.Subject)

		return c.Next()
	}
}
