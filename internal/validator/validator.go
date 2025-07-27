package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/teelyjc/classlab-students-platform/pkgs/domains/errs"
)

type Validator struct {
	validator *validator.Validate
}

func New() *Validator {
	return &Validator{
		validator: validator.New(),
	}
}

func (v *Validator) Validate(data any) error {
	validationErrors := []errs.ValidationErr{}

	verrs := v.validator.Struct(data)
	if verrs != nil {
		for _, err := range verrs.(validator.ValidationErrors) {
			var e errs.ValidationErr
			e.Field = strings.ToLower(err.Field())
			e.Tag = err.Tag()

			validationErrors = append(validationErrors, e)
		}
	}

	if len(validationErrors) > 0 {
		return errs.NewValidation(&validationErrors)
	}

	return nil
}
