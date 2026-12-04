package controllers

import (
	"net/http"

	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

// AuthController exposes HTTP endpoints for authentication.
type AuthController struct {
	auth *services.AuthService
}

// NewAuthController creates an AuthController.
func NewAuthController(auth *services.AuthService) *AuthController {
	return &AuthController{auth: auth}
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := c.auth.Register(req)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.Created(w, res)
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := c.auth.Login(req)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.OK(w, res)
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	c.auth.Logout(middleware.TokenFromContext(r.Context()))
	views.Message(w, http.StatusOK, "logged out successfully")
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return
	}
	user, err := c.auth.Me(userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	views.OK(w, user)
}
