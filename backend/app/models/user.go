package models

import "time"

/**
 * User represents an authenticated HRIS administrator account stored in the
 * database while excluding PasswordHash from JSON responses.
 */
type User struct {
	ID           int64     `json:"id" bson:"_id"`
	Name         string    `json:"name" bson:"name"`
	Email        string    `json:"email" bson:"email"`
	Role         UserRole  `json:"role" bson:"role"`
	PasswordHash string    `json:"-" bson:"password_hash"`
	CreatedAt    time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" bson:"updated_at"`
}

/**
 * RegisterRequest holds user registration input submitted to POST /auth/register.
 */
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

/**
 * LoginRequest holds user credentials submitted to POST /auth/login.
 */
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

/**
 * AuthResponse returns an authenticated user profile with a short-lived Bearer
 * JWT and its rotating opaque refresh token.
 */
type AuthResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refresh_token"`
	User         User         `json:"user"`
	Permissions  []Permission `json:"permissions"`
}
