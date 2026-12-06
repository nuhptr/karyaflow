package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/shared"
)

const (
	forgotPasswordMessage   = "If an account with that email exists, a password reset token has been generated."
	passwordResetExpiryMins = 15
)

/**
 * ForgotPassword validates the submitted email and, when a matching user exists,
 * issues a single-use password reset token while always returning a uniform response.
 */
func (service *Service) ForgotPassword(
	requestContext context.Context,
	request models.ForgotPasswordRequest,
) (models.ForgotPasswordResponse, error) {
	email, emailError := shared.ValidateEmail(request.Email)
	if emailError != nil {
		return models.ForgotPasswordResponse{}, emailError
	}

	response := models.ForgotPasswordResponse{
		Message:          forgotPasswordMessage,
		ExpiresInMinutes: passwordResetExpiryMins,
	}

	user, queryError := service.users.FindUserByEmail(email)
	if queryError != nil {
		if errors.Is(queryError, repositories.ErrNotFound) {
			return response, nil
		}

		return models.ForgotPasswordResponse{}, queryError
	}

	resetToken, issueError := service.passwordResets.Issue(requestContext, user.ID)
	if issueError != nil {
		return models.ForgotPasswordResponse{}, issueError
	}

	response.ResetToken = resetToken

	return response, nil
}

/**
 * ResetPassword validates the new password, consumes the single-use reset token,
 * hashes the replacement password with PBKDF2, and persists the updated credential.
 */
func (service *Service) ResetPassword(requestContext context.Context, request models.ResetPasswordRequest) error {
	trimmedToken := strings.TrimSpace(request.Token)
	if trimmedToken == "" {
		return shared.NewValidationError("reset token is required")
	}

	if passwordError := shared.ValidatePassword(request.Password); passwordError != nil {
		return passwordError
	}

	userID, consumeError := service.passwordResets.Consume(requestContext, trimmedToken)
	if consumeError != nil {
		return shared.ErrUnauthorized
	}

	passwordHash, hashError := service.hasher.Hash(request.Password)
	if hashError != nil {
		return hashError
	}

	if updateError := service.users.UpdateUserPassword(userID, passwordHash); updateError != nil {
		return shared.MapRepositoryError(updateError)
	}

	return nil
}
