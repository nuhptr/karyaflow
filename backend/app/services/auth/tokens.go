package auth

import (
	"context"

	"github.com/nuhptr/karyaflow/backend/app/models"
)

/**
 * tokenPair issues a short-lived access token plus a rotating refresh token
 * for an already loaded user (SRP: response assembly stays out of Service).
 */
func (service *Service) tokenPair(requestContext context.Context, user models.User) (models.AuthResponse, error) {
	accessToken, tokenError := service.tokens.Generate(user.ID)
	if tokenError != nil {
		return models.AuthResponse{}, tokenError
	}

	refreshToken, issueError := service.refresh.Issue(requestContext, user.ID)
	if issueError != nil {
		return models.AuthResponse{}, issueError
	}

	return buildAuthResponse(user, accessToken, refreshToken), nil
}

/**
 * rotatedPair pairs a freshly rotated refresh token with a new access token
 * and reloads the owning user profile by identifier.
 */
func (service *Service) rotatedPair(userID int64, refreshToken string) (models.AuthResponse, error) {
	accessToken, tokenError := service.tokens.Generate(userID)
	if tokenError != nil {
		return models.AuthResponse{}, tokenError
	}

	user, queryError := service.Me(userID)
	if queryError != nil {
		return models.AuthResponse{}, queryError
	}

	return buildAuthResponse(user, accessToken, refreshToken), nil
}

/** buildAuthResponse normalizes the user's role and assembles the AuthResponse payload. */
func buildAuthResponse(user models.User, accessToken, refreshToken string) models.AuthResponse {
	if user.Role == "" {
		user.Role = models.RoleAdmin
	}

	return models.AuthResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         user,
		Permissions:  models.PermissionsForRole(user.Role),
	}
}
