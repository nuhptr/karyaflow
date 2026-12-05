package auth

import (
	"context"
	"errors"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/** Service coordinates registration, credential verification, profile retrieval, and token rotation. */
type Service struct {
	users   repositories.UserRepository
	hasher  security.PasswordHasher
	tokens  security.TokenService
	refresh *security.RefreshService
}

/** NewService constructs an authentication Service with injected repositories and crypto services. */
func NewService(users repositories.UserRepository, hasher security.PasswordHasher, tokens security.TokenService, refresh *security.RefreshService) *Service {
	return &Service{users: users, hasher: hasher, tokens: tokens, refresh: refresh}
}

/** Register validates input, hashes the password, creates the account, and returns a token pair. */
func (svc *Service) Register(req models.RegisterRequest) (models.AuthResponse, error) {
	name, err := shared.ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.AuthResponse{}, err
	}
	email, err := shared.ValidateEmail(req.Email)
	if err != nil {
		return models.AuthResponse{}, err
	}
	if err := shared.ValidatePassword(req.Password); err != nil {
		return models.AuthResponse{}, err
	}
	hash, err := svc.hasher.Hash(req.Password)
	if err != nil {
		return models.AuthResponse{}, err
	}
	user, err := svc.users.CreateUser(models.User{Name: name, Email: email, PasswordHash: hash})
	if err != nil {
		if errors.Is(err, repositories.ErrConflict) {
			return models.AuthResponse{}, shared.ErrConflict
		}
		return models.AuthResponse{}, err
	}
	return svc.tokenPair(context.Background(), user)
}

/** Login verifies email and password credentials and returns a token pair. */
func (svc *Service) Login(req models.LoginRequest) (models.AuthResponse, error) {
	email, err := shared.ValidateEmail(req.Email)
	if err != nil {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}
	if req.Password == "" {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}
	user, err := svc.users.FindUserByEmail(email)
	if err != nil || !svc.hasher.Verify(req.Password, user.PasswordHash) {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}
	return svc.tokenPair(context.Background(), user)
}

/** Refresh rotates a refresh token and returns a fresh access and refresh token pair. */
func (svc *Service) Refresh(ctx context.Context, presented string) (models.AuthResponse, error) {
	userID, refreshToken, err := svc.refresh.Rotate(ctx, presented)
	if err != nil {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}
	return svc.rotatedPair(userID, refreshToken)
}

/** Logout revokes the access token and, when supplied, the refresh token's whole family. */
func (svc *Service) Logout(accessToken, refreshToken string) {
	if accessToken != "" {
		svc.tokens.Revoke(accessToken)
	}
	if refreshToken != "" {
		svc.refresh.RevokeFamily(context.Background(), refreshToken)
	}
}

/** Me loads the authenticated user's profile by userID. */
func (svc *Service) Me(userID int64) (models.User, error) {
	user, err := svc.users.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.User{}, shared.ErrNotFound
		}
		return models.User{}, err
	}
	return user, nil
}
