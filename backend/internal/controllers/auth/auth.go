package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	authsvc "github.com/nuhptr/karyaflow/backend/internal/services/auth"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/**
 * Controller handles HTTP authentication endpoints for user accounts.
 */
type Controller struct {
	auth *authsvc.Service
}

/**
 * NewController constructs an authentication Controller backed by auth.Service.
 */
func NewController(auth *authsvc.Service) *Controller {
	return &Controller{auth: auth}
}

/**
 * Register handles POST /api/v1/auth/register to create a new HRIS account.
 */
func (ctrl *Controller) Register(ginCtx *gin.Context) {
	var req models.RegisterRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	authResp, err := ctrl.auth.Register(req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.Created(ginCtx, authResp)
}

/**
 * Login handles POST /api/v1/auth/login to authenticate credentials and issue a JWT.
 */
func (ctrl *Controller) Login(ginCtx *gin.Context) {
	var req models.LoginRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	authResp, err := ctrl.auth.Login(req)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, authResp)
}

/**
 * Logout handles POST /api/v1/auth/logout by revoking the caller's Bearer token.
 */
func (ctrl *Controller) Logout(ginCtx *gin.Context) {
	ctrl.auth.Logout(middleware.TokenFromContext(ginCtx))
	views.Message(ginCtx, http.StatusOK, "logged out successfully")
}

/**
 * Me handles GET /api/v1/auth/me and returns the authenticated user's profile.
 */
func (ctrl *Controller) Me(ginCtx *gin.Context) {
	userID, valid := shared.RequireUserID(ginCtx)
	if !valid {
		return
	}
	user, err := ctrl.auth.Me(userID)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, user)
}
