package auth

import (
	"context"
	"errors"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/**
 * tokenPair issues a short-lived access token plus a rotating refresh token
 * for an already loaded user (SRP: response assembly stays out of Service).
 */
func (svc *Service) tokenPair(ctx context.Context, user models.User) (models.AuthResponse, error) {
	accessToken, err := svc.tokens.Generate(user.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	refreshToken, err := svc.refresh.Issue(ctx, user.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: accessToken, RefreshToken: refreshToken, User: user}, nil
}

/**
 * rotatedPair pairs a freshly rotated refresh token with a new access token
 * and reloads the owning user profile by identifier.
 */
func (svc *Service) rotatedPair(userID int64, refreshToken string) (models.AuthResponse, error) {
	accessToken, err := svc.tokens.Generate(userID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	user, err := svc.users.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.AuthResponse{}, shared.ErrNotFound
		}
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: accessToken, RefreshToken: refreshToken, User: user}, nil
}
