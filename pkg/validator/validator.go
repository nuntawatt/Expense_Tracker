package validator

import (
	valid "github.com/go-playground/validator/v10"
)

type Validator struct {
	validate *valid.Validate
}

func New() *Validator {
	return &Validator{
		validate: valid.New(),
	}
}

// Register Custom Validation
func (v *Validator) RegisterValidation(tag string, fn valid.Func) error {
	return v.validate.RegisterValidation(tag, fn)
}

// Validate data Struct
func (v *Validator) Struct(data any) error {
	return v.validate.Struct(data)
}
