package auth

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/app/controllers/shared"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/models"
	authsvc "github.com/nuhptr/karyaflow/backend/app/services/auth"
	"github.com/nuhptr/karyaflow/backend/app/views"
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
 * Login handles POST /api/v1/auth/login to authenticate credentials and issue a token pair.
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
 * Refresh handles POST /api/v1/auth/refresh to rotate a refresh token into a new token pair.
 */
func (ctrl *Controller) Refresh(ginCtx *gin.Context) {
	var req models.RefreshRequest
	if err := shared.DecodeJSON(ginCtx, &req); err != nil {
		views.Error(ginCtx, http.StatusBadRequest, err.Error())
		return
	}
	if req.RefreshToken == "" {
		views.Error(ginCtx, http.StatusBadRequest, "refresh_token is required")
		return
	}
	authResp, err := ctrl.auth.Refresh(ginCtx.Request.Context(), req.RefreshToken)
	if err != nil {
		shared.HandleServiceError(ginCtx, err)
		return
	}
	views.OK(ginCtx, authResp)
}

/**
 * Logout handles POST /api/v1/auth/logout by revoking the Bearer token and
 * optionally the refresh token family supplied in an optional JSON body.
 */
func (ctrl *Controller) Logout(ginCtx *gin.Context) {
	var req models.RefreshRequest
	if ginCtx.Request.Body != nil {
		decoder := json.NewDecoder(ginCtx.Request.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			views.Error(ginCtx, http.StatusBadRequest, "invalid JSON payload")
			return
		}
	}
	ctrl.auth.Logout(middleware.TokenFromContext(ginCtx), req.RefreshToken)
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
