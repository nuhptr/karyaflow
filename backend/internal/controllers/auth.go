package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/**
 * AuthController handles HTTP authentication endpoints for user accounts.
 */
type AuthController struct {
	auth *services.AuthService
}

/**
 * NewAuthController constructs an AuthController backed by AuthService.
 */
func NewAuthController(auth *services.AuthService) *AuthController {
	return &AuthController{auth: auth}
}

/**
 * Register handles POST /api/v1/auth/register to create a new HRIS account.
 */
func (ctrl *AuthController) Register(ginCtx *gin.Context) {
	var req models.RegisterRequest
	if err := decodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	authResp, err := ctrl.auth.Register(req)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, authResp)
}

/**
 * Login handles POST /api/v1/auth/login to authenticate credentials and issue a JWT.
 */
func (ctrl *AuthController) Login(ginCtx *gin.Context) {
	var req models.LoginRequest
	if err := decodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	authResp, err := ctrl.auth.Login(req)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, authResp)
}

/**
 * Logout handles POST /api/v1/auth/logout by revoking the caller's Bearer token.
 */
func (ctrl *AuthController) Logout(ginCtx *gin.Context) {
	ctrl.auth.Logout(middleware.TokenFromContext(ginCtx))
	views.Message(ginCtx, http.StatusOK, "logged out successfully")
}

/**
 * Me handles GET /api/v1/auth/me and returns the authenticated user's profile.
 */
func (ctrl *AuthController) Me(ginCtx *gin.Context) {
	userID, valid := requireUserID(ginCtx)
	if !valid {
		return
	}
	user, err := ctrl.auth.Me(userID)
	if err != nil {
		handleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, user)
}
