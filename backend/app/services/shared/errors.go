package shared

import (
	"errors"
	"fmt"

	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

var (
	ErrValidation   = errors.New("validation error")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
)

/**
 * ValidationError wraps a user-facing input validation failure message.
 */
type ValidationError struct {
	Message string
}

/**
 * Error returns the human-readable validation error message.
 */
func (validationError ValidationError) Error() string { return validationError.Message }

/**
 * Unwrap exposes ErrValidation so callers can match via errors.Is.
 */
func (validationError ValidationError) Unwrap() error { return ErrValidation }

/**
 * NewValidationError constructs a ValidationError from a static message string.
 */
func NewValidationError(message string) error {
	return ValidationError{Message: message}
}

/**
 * NewValidationErrorf constructs a formatted ValidationError message.
 */
func NewValidationErrorf(format string, arguments ...any) error {
	return ValidationError{Message: fmt.Sprintf(format, arguments...)}
}

/**
 * MapRepositoryError translates repository sentinel errors into service-layer errors.
 */
func MapRepositoryError(queryError error) error {
	if errors.Is(queryError, repositories.ErrNotFound) {
		return ErrNotFound
	}

	if errors.Is(queryError, repositories.ErrConflict) {
		return ErrConflict
	}

	return queryError
}
