package services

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
 * validationErr constructs a ValidationError from a static message string.
 */
func validationErr(msg string) error {
	return ValidationError{Message: msg}
}

/**
 * validationErrorf constructs a formatted ValidationError message.
 */
func validationErrorf(format string, args ...any) error {
	return ValidationError{Message: fmt.Sprintf(format, args...)}
}
