package services

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/services/security"
)

/**
 * AuthService coordinates user registration, credential verification,
 * profile retrieval, and JWT revocation.
 */
type AuthService struct {
	users  repositories.UserRepository
	hasher security.PasswordHasher
	tokens security.TokenService
}

/**
 * NewAuthService constructs an AuthService with injected repository and crypto services.
 */
func NewAuthService(
	users repositories.UserRepository,
	hasher security.PasswordHasher,
	tokens security.TokenService,
) *AuthService {
	return &AuthService{users: users, hasher: hasher, tokens: tokens}
}

/**
 * Register validates user input, hashes the password, creates the account,
 * and returns a newly minted JWT.
 */
func (svc *AuthService) Register(req models.RegisterRequest) (models.AuthResponse, error) {
	name, err := ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.AuthResponse{}, err
	}
	email, err := ValidateEmail(req.Email)
	if err != nil {
		return models.AuthResponse{}, err
	}
	if err := ValidatePassword(req.Password); err != nil {
		return models.AuthResponse{}, err
	}
	hash, err := svc.hasher.Hash(req.Password)
	if err != nil {
		return models.AuthResponse{}, err
	}
	user, err := svc.users.CreateUser(models.User{
		Name: name, Email: email, PasswordHash: hash,
	})
	if err != nil {
		if errors.Is(err, repositories.ErrConflict) {
			return models.AuthResponse{}, ErrConflict
		}
		return models.AuthResponse{}, err
	}
	token, err := svc.tokens.Generate(user.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: token, User: user}, nil
}

/**
 * Login verifies email and password credentials and returns a Bearer JWT.
 */
func (svc *AuthService) Login(req models.LoginRequest) (models.AuthResponse, error) {
	email, err := ValidateEmail(req.Email)
	if err != nil {
		return models.AuthResponse{}, ErrUnauthorized
	}
	if req.Password == "" {
		return models.AuthResponse{}, ErrUnauthorized
	}
	user, err := svc.users.FindUserByEmail(email)
	if err != nil || !svc.hasher.Verify(req.Password, user.PasswordHash) {
		return models.AuthResponse{}, ErrUnauthorized
	}
	token, err := svc.tokens.Generate(user.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: token, User: user}, nil
}

/**
 * Logout revokes the caller's active JWT so subsequent requests are rejected.
 */
func (svc *AuthService) Logout(token string) {
	if token != "" {
		svc.tokens.Revoke(token)
	}
}

/**
 * Me loads the authenticated user's profile by userID.
 */
func (svc *AuthService) Me(userID int64) (models.User, error) {
	user, err := svc.users.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.User{}, ErrNotFound
		}
		return models.User{}, err
	}
	return user, nil
}
