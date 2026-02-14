package common

import (
	"fmt"
	"strings"
)

// Field length limits based on Transbank API documentation.
const (
	BuyOrderMaxLength          = 26
	SessionIDMaxLength         = 61
	ReturnURLMaxLength         = 256
	TokenMaxLength             = 64
	AuthorizationCodeMaxLength = 6
)

// ValidationError represents a validation error for a specific field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// HasTextWithMaxLength validates that a string is not empty and does not exceed the maximum length.
func HasTextWithMaxLength(value string, maxLength int, fieldName string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return &ValidationError{
			Field:   fieldName,
			Message: "cannot be empty",
		}
	}
	if len(trimmed) > maxLength {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("exceeds maximum length of %d characters (got %d)", maxLength, len(trimmed)),
		}
	}
	return nil
}

// HasPositiveAmount validates that an amount is greater than zero.
func HasPositiveAmount(amount float64, fieldName string) error {
	if amount <= 0 {
		return &ValidationError{
			Field:   fieldName,
			Message: "must be greater than zero",
		}
	}
	return nil
}
