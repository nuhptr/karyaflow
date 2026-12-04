package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

/**
 * decodeJSON strictly decodes a single JSON object from the request body,
 * rejecting unknown fields and trailing tokens to prevent mass assignment.
 */
func decodeJSON(ginCtx *gin.Context, target any) error {
	decoder := json.NewDecoder(ginCtx.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("invalid JSON payload")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

/**
 * parsePathID parses a positive int64 route parameter from the Gin context.
 */
func parsePathID(ginCtx *gin.Context, param string) (int64, bool) {
	parsedID, err := strconv.ParseInt(ginCtx.Param(param), 10, 64)
	return parsedID, err == nil && parsedID > 0
}

/**
 * parseQueryID parses a positive int64 query string parameter from the request.
 */
func parseQueryID(ginCtx *gin.Context, key string) (int64, bool) {
	rawValue := ginCtx.Query(key)
	if rawValue == "" {
		return 0, false
	}
	parsedID, err := strconv.ParseInt(rawValue, 10, 64)
	return parsedID, err == nil && parsedID > 0
}

/**
 * requireUserID extracts the authenticated user ID or responds with HTTP 401.
 */
func requireUserID(ginCtx *gin.Context) (int64, bool) {
	userID, valid := middleware.UserIDFromContext(ginCtx)
	if !valid {
		views.Error(ginCtx, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}
	return userID, true
}

/**
 * handleServiceError translates domain service errors into safe HTTP responses.
 */
func handleServiceError(ginCtx *gin.Context, err error) {
	var valErr services.ValidationError
	switch {
	case errors.As(err, &valErr):
		views.Error(ginCtx, http.StatusBadRequest, valErr.Message)
	case errors.Is(err, services.ErrValidation):
		views.Error(ginCtx, http.StatusBadRequest, "invalid input")
	case errors.Is(err, services.ErrUnauthorized):
		views.Error(ginCtx, http.StatusUnauthorized, "invalid credentials or unauthorized")
	case errors.Is(err, services.ErrForbidden):
		views.Error(ginCtx, http.StatusForbidden, "access denied")
	case errors.Is(err, services.ErrNotFound):
		views.Error(ginCtx, http.StatusNotFound, "resource not found")
	case errors.Is(err, services.ErrConflict):
		views.Error(ginCtx, http.StatusConflict, "resource already exists")
	default:
		views.Error(ginCtx, http.StatusInternalServerError, "internal server error")
	}
}
