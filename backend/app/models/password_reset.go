package models

import "time"

/**
 * PasswordResetToken stores only the SHA-256 digest of a single-use password
 * reset token alongside its owning user, expiry timestamp, and used flag.
 */
type PasswordResetToken struct {
	Hash      string    `json:"-" bson:"_id"`
	UserID    int64     `json:"-" bson:"user_id"`
	ExpiresAt time.Time `json:"-" bson:"expires_at"`
	Used      bool      `json:"-" bson:"used"`
}

/**
 * ForgotPasswordRequest holds the email address submitted to request a password reset.
 */
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

/**
 * ForgotPasswordResponse returns a non-enumerating confirmation message and,
 * when the account exists, a single-use reset token with its expiry window.
 */
type ForgotPasswordResponse struct {
	Message          string `json:"message"`
	ResetToken       string `json:"reset_token,omitempty"`
	ExpiresInMinutes int    `json:"expires_in_minutes"`
}

/**
 * ResetPasswordRequest holds the single-use reset token and new password
 * submitted to complete a password reset.
 */
type ResetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}
