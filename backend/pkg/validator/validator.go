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

// Register custom validation
func (v *Validator) RegisterValidation(tag string, fn valid.Func) error {
	return v.validate.RegisterValidation(tag, fn)
}

// Validate struct data
func (v *Validator) Struct(data any) error {
	return v.validate.Struct(data)
}