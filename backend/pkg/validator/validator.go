package validator

import (
	"reflect"
	"strings"

	valid "github.com/go-playground/validator/v10"
)

type Validator struct {
	validate *valid.Validate
}

func New() *Validator {
	v := valid.New()

	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		if name == "" {
			return f.Name
		}
		return name
	})

	return &Validator{validate: v}
}

// Register custom validation
func (v *Validator) RegisterValidation(tag string, fn valid.Func) error {
	return v.validate.RegisterValidation(tag, fn)
}

// Validate struct data
func (v *Validator) Struct(data any) error {
	return v.validate.Struct(data)
}
