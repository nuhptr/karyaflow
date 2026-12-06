package shared

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

/**
 * ValidateRequired trims whitespace and enforces non-empty and max length
 * constraints on required text inputs.
 */
func ValidateRequired(value, field string, maxLength int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", NewValidationErrorf("%s is required", field)
	}

	if utf8.RuneCountInString(trimmed) > maxLength {
		return "", NewValidationErrorf("%s must be at most %d characters", field, maxLength)
	}

	return trimmed, nil
}

/**
 * ValidateOptional trims whitespace and enforces max length on optional text inputs.
 */
func ValidateOptional(value, field string, maxLength int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if utf8.RuneCountInString(trimmed) > maxLength {
		return "", NewValidationErrorf("%s must be at most %d characters", field, maxLength)
	}

	return trimmed, nil
}

/**
 * ValidateEmail normalizes and verifies that raw is a valid email address.
 */
func ValidateEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > 254 {
		return "", NewValidationError("valid email is required")
	}

	parsedAddress, parseError := mail.ParseAddress(email)
	if parseError != nil || parsedAddress.Address != email || !strings.Contains(email, ".") {
		return "", NewValidationError("invalid email format")
	}

	return email, nil
}

/**
 * ValidatePassword enforces minimum and maximum password length bounds.
 */
func ValidatePassword(password string) error {
	runeCount := utf8.RuneCountInString(password)
	if runeCount < 8 {
		return NewValidationError("password must be at least 8 characters")
	}

	if runeCount > 128 {
		return NewValidationError("password must be at most 128 characters")
	}

	return nil
}

/**
 * ValidatePositiveID verifies that a foreign-key identifier is strictly positive.
 */
func ValidatePositiveID(entityID int64, field string) error {
	if entityID <= 0 {
		return NewValidationErrorf("%s must be a positive integer", field)
	}

	return nil
}

/**
 * ValidateGender normalizes and validates optional employee gender values.
 */
func ValidateGender(raw string) (string, error) {
	gender := strings.ToUpper(strings.TrimSpace(raw))
	if gender == "" {
		return "", nil
	}

	if gender != "MALE" && gender != "FEMALE" && gender != "OTHER" {
		return "", NewValidationError("gender must be MALE, FEMALE, or OTHER")
	}

	return gender, nil
}

/**
 * ValidateAge checks that age is either zero (unset) or within 0..120.
 */
func ValidateAge(age int) error {
	if age < 0 || age > 120 {
		return NewValidationError("age must be between 0 and 120")
	}

	return nil
}
