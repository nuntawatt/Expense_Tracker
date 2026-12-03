package auth

import (
	"regexp"
	"unicode"

	valid "github.com/go-playground/validator/v10"
)

var usernameRegex = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// กำหนด Object ที่จะนำมาใช้ต้องมี Method ชื่อ RegisterValidation และรับ Parameter ตามทที่กำหนด
type ValidationRegister interface {
	RegisterValidation(tag string, fn valid.Func) error
}

// Register Custom Validation
func RegisterValidations(validate ValidationRegister) error {
	if err := validate.RegisterValidation("username", validateUsername); err != nil {
		return err
	}
	if err := validate.RegisterValidation("password", validatePassword); err != nil {
		return err
	}

	return nil
}

func validateUsername(fl valid.FieldLevel) bool {
	return usernameRegex.MatchString(fl.Field().String())
}

func validatePassword(fl valid.FieldLevel) bool {
	password := fl.Field().String()

	var hasUpper, hasLower, hasNumber bool

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		}
	}

	return hasUpper && hasLower && hasNumber
}
