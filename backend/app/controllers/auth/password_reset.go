package auth

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	serviceshared "github.com/nuhptr/karyaflow/backend/app/services/shared"
)

/**
 * ForgotPassword handles POST /api/v1/auth/forgot-password to issue a single-use
 * password reset token without enumerating whether the email exists.
 */
func (controller *Controller) ForgotPassword(fiberContext fiber.Ctx) error {
	var requestPayload models.ForgotPasswordRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	resetResponse, serviceError := controller.auth.ForgotPassword(fiberContext.Context(), requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, resetResponse)
}

/**
 * ResetPassword handles POST /api/v1/auth/reset-password to consume a reset token
 * and replace the owning user's password hash.
 */
func (controller *Controller) ResetPassword(fiberContext fiber.Ctx) error {
	var requestPayload models.ResetPasswordRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	if serviceError := controller.auth.ResetPassword(fiberContext.Context(), requestPayload); serviceError != nil {
		if errors.Is(serviceError, serviceshared.ErrUnauthorized) {
			return responses.Error(fiberContext, http.StatusUnauthorized, "invalid or expired reset token")
		}

		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Message(fiberContext, http.StatusOK, "password reset successfully")
}
