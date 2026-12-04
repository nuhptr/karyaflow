package services

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

// ValidateRequired trims and validates a required text field's length.
func ValidateRequired(value, field string, maxLen int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", validationErrorf("%s is required", field)
	}
	if utf8.RuneCountInString(trimmed) > maxLen {
		return "", validationErrorf("%s must be at most %d characters", field, maxLen)
	}
	return trimmed, nil
}

// ValidateOptional trims and validates an optional text field's max length.
func ValidateOptional(value, field string, maxLen int) (string, error) {
	trimmed := strings.TrimSpace(value)
	if utf8.RuneCountInString(trimmed) > maxLen {
		return "", validationErrorf("%s must be at most %d characters", field, maxLen)
	}
	return trimmed, nil
}

// ValidateEmail normalizes and validates an email address.
func ValidateEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > 254 {
		return "", validationErr("valid email is required")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, ".") {
		return "", validationErr("invalid email format")
	}
	return email, nil
}

// ValidatePassword checks minimum and maximum password length constraints.
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < 8 {
		return validationErr("password must be at least 8 characters")
	}
	if n > 128 {
		return validationErr("password must be at most 128 characters")
	}
	return nil
}

// ValidatePositiveID ensures a foreign-key ID is positive.
func ValidatePositiveID(id int64, field string) error {
	if id <= 0 {
		return validationErrorf("%s must be a positive integer", field)
	}
	return nil
}

// ValidateGender validates optional gender values.
func ValidateGender(raw string) (string, error) {
	g := strings.ToUpper(strings.TrimSpace(raw))
	if g == "" {
		return "", nil
	}
	if g != "MALE" && g != "FEMALE" && g != "OTHER" {
		return "", validationErr("gender must be MALE, FEMALE, or OTHER")
	}
	return g, nil
}

// ValidateAge ensures age is zero (unset) or within working bounds.
func ValidateAge(age int) error {
	if age < 0 || age > 120 {
		return validationErr("age must be between 0 and 120")
	}
	return nil
}
