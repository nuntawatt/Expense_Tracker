package models

import (
	valid "github.com/go-playground/validator/v10"
)

var validate = valid.New()

func Validate(data any) error {
	return validate.Struct(data)
}
