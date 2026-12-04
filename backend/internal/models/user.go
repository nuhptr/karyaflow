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
 * AuthResponse returns an authenticated user profile paired with a Bearer JWT.
 */
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
