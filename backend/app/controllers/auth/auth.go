package auth

import (
	"bytes"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	authservice "github.com/nuhptr/karyaflow/backend/app/services/auth"
)

/** Controller handles HTTP authentication endpoints for user accounts. */
type Controller struct {
	auth *authservice.Service
}

/** NewController constructs an authentication Controller backed by auth.Service. */
func NewController(auth *authservice.Service) *Controller {
	return &Controller{auth: auth}
}

/** Register handles POST /api/v1/auth/register to create a new HRIS account. */
func (controller *Controller) Register(fiberContext fiber.Ctx) error {
	var requestPayload models.RegisterRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	authResponse, serviceError := controller.auth.Register(requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.Created(fiberContext, authResponse)
}

/** Login handles POST /api/v1/auth/login to authenticate credentials and issue a token pair. */
func (controller *Controller) Login(fiberContext fiber.Ctx) error {
	var requestPayload models.LoginRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	authResponse, serviceError := controller.auth.Login(requestPayload)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, authResponse)
}

/** Refresh handles POST /api/v1/auth/refresh to rotate a refresh token into a new token pair. */
func (controller *Controller) Refresh(fiberContext fiber.Ctx) error {
	var requestPayload models.RefreshRequest

	if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
		return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
	}

	if requestPayload.RefreshToken == "" {
		return responses.Error(fiberContext, http.StatusBadRequest, "refresh_token is required")
	}

	authResponse, serviceError := controller.auth.Refresh(fiberContext.Context(), requestPayload.RefreshToken)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, authResponse)
}

/** Logout handles POST /api/v1/auth/logout by revoking the Bearer token and optional refresh token. */
func (controller *Controller) Logout(fiberContext fiber.Ctx) error {
	var requestPayload models.RefreshRequest

	if len(bytes.TrimSpace(fiberContext.Body())) > 0 {
		if decodeError := shared.DecodeJSON(fiberContext, &requestPayload); decodeError != nil {
			return responses.Error(fiberContext, http.StatusBadRequest, decodeError.Error())
		}
	}

	bearerToken := middleware.TokenFromContext(fiberContext)

	controller.auth.Logout(bearerToken, requestPayload.RefreshToken)

	return responses.Message(fiberContext, http.StatusOK, "logged out successfully")
}

/** Me handles GET /api/v1/auth/me and returns the authenticated user's profile. */
func (controller *Controller) Me(fiberContext fiber.Ctx) error {
	userID, authenticated := shared.RequireUserID(fiberContext)
	if !authenticated {
		return responses.Error(fiberContext, http.StatusUnauthorized, "unauthorized")
	}

	user, serviceError := controller.auth.Me(userID)
	if serviceError != nil {
		return shared.HandleServiceError(fiberContext, serviceError)
	}

	return responses.OK(fiberContext, user)
}
