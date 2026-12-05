package shared

import (
	"errors"
	"fmt"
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
func (valErr ValidationError) Error() string { return valErr.Message }

/**
 * Unwrap exposes ErrValidation so callers can match via errors.Is.
 */
func (valErr ValidationError) Unwrap() error { return ErrValidation }

/**
 * NewValidationError constructs a ValidationError from a static message string.
 */
func NewValidationError(msg string) error {
	return ValidationError{Message: msg}
}

/**
 * NewValidationErrorf constructs a formatted ValidationError message.
 */
func NewValidationErrorf(format string, args ...any) error {
	return ValidationError{Message: fmt.Sprintf(format, args...)}
}
