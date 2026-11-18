package utils

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

type CustomValidator struct {
	Validator *validator.Validate
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Errors  []FieldError `json:"errors"`
}

func (cv *CustomValidator) Validate(i any) error {
	if err := cv.Validator.Struct(i); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			errors := make([]FieldError, 0, len(validationErrors))
			for _, e := range validationErrors {
				field := toJSONFieldName(e.Field())
				message := getFriendlyErrorMessage(e)

				errors = append(errors, FieldError{
					Field:   field,
					Message: message,
				})
			}
			return &ValidationError{Errors: errors}
		}
		return echo.ErrBadRequest.Wrap(err)
	}
	return nil
}

type ValidationError struct {
	Errors []FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

func toJSONFieldName(field string) string {
	if len(field) == 0 {
		return ""
	}
	return strings.ToLower(field[:1]) + field[1:]
}

func getFriendlyErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return fmt.Sprintf("Must be at least %s characters long", e.Param())
	case "max":
		return fmt.Sprintf("Must not exceed %s characters", e.Param())
	default:
		return fmt.Sprintf("Failed on validator rule: %s", e.Tag())
	}
}
