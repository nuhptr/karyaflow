package models

import "time"

/**
 * RefreshToken stores only the SHA-256 digest of an opaque refresh token
 * alongside its owning user, family, expiry, and consumption state.
 */
type RefreshToken struct {
	Hash      string    `json:"-" bson:"_id"`
	UserID    int64     `json:"-" bson:"user_id"`
	FamilyID  string    `json:"-" bson:"family_id"`
	ExpiresAt time.Time `json:"-" bson:"expires_at"`
	Used      bool      `json:"-" bson:"used"`
}

/**
 * RefreshRequest holds the opaque refresh token submitted to POST /auth/refresh
 * and optionally included in POST /auth/logout.
 */
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
