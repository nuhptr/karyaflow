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
	users          repositories.UserRepository
	hasher         security.PasswordHasher
	tokens         security.TokenService
	refresh        *security.RefreshService
	passwordResets *security.PasswordResetService
}

/** NewService constructs an authentication Service with injected repositories and crypto services. */
func NewService(
	users repositories.UserRepository,
	hasher security.PasswordHasher,
	tokens security.TokenService,
	refresh *security.RefreshService,
	passwordResets *security.PasswordResetService,
) *Service {
	return &Service{users: users, hasher: hasher, tokens: tokens, refresh: refresh, passwordResets: passwordResets}
}

/** Register validates input, hashes the password, creates the account, and returns a token pair. */
func (service *Service) Register(request models.RegisterRequest) (models.AuthResponse, error) {
	name, nameError := shared.ValidateRequired(request.Name, "name", 100)
	if nameError != nil {
		return models.AuthResponse{}, nameError
	}

	email, emailError := shared.ValidateEmail(request.Email)
	if emailError != nil {
		return models.AuthResponse{}, emailError
	}

	if passwordError := shared.ValidatePassword(request.Password); passwordError != nil {
		return models.AuthResponse{}, passwordError
	}

	hash, hashError := service.hasher.Hash(request.Password)
	if hashError != nil {
		return models.AuthResponse{}, hashError
	}

	user, createError := service.users.CreateUser(models.User{
		Name:         name,
		Email:        email,
		Role:         models.RoleAdmin,
		PasswordHash: hash,
	})
	if createError != nil {
		if errors.Is(createError, repositories.ErrConflict) {
			return models.AuthResponse{}, shared.ErrConflict
		}

		return models.AuthResponse{}, createError
	}

	return service.tokenPair(context.Background(), user)
}

/** Login verifies email and password credentials and returns a token pair. */
func (service *Service) Login(request models.LoginRequest) (models.AuthResponse, error) {
	email, emailError := shared.ValidateEmail(request.Email)
	if emailError != nil || request.Password == "" {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}

	user, queryError := service.users.FindUserByEmail(email)
	if queryError != nil || !service.hasher.Verify(request.Password, user.PasswordHash) {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}

	return service.tokenPair(context.Background(), user)
}

/** Refresh rotates a refresh token and returns a fresh access and refresh token pair. */
func (service *Service) Refresh(requestContext context.Context, presented string) (models.AuthResponse, error) {
	userID, refreshToken, rotateError := service.refresh.Rotate(requestContext, presented)
	if rotateError != nil {
		return models.AuthResponse{}, shared.ErrUnauthorized
	}

	return service.rotatedPair(userID, refreshToken)
}

/** Logout revokes the access token and, when supplied, the refresh token's whole family. */
func (service *Service) Logout(accessToken, refreshToken string) {
	if accessToken != "" {
		service.tokens.Revoke(accessToken)
	}

	if refreshToken != "" {
		service.refresh.RevokeFamily(context.Background(), refreshToken)
	}
}

/** Me loads the authenticated user's profile by userID. */
func (service *Service) Me(userID int64) (models.User, error) {
	user, queryError := service.users.FindUserByID(userID)
	if queryError != nil {
		if errors.Is(queryError, repositories.ErrNotFound) {
			return models.User{}, shared.ErrNotFound
		}

		return models.User{}, queryError
	}

	return user, nil
}
