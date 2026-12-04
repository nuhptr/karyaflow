package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid JSON payload")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func parsePathID(r *http.Request, param string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	return id, err == nil && id > 0
}

func parseQueryID(r *http.Request, key string) (int64, bool) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0
}

func requireUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		views.Error(w, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}
	return id, true
}

func handleServiceError(w http.ResponseWriter, err error) {
	var valErr services.ValidationError
	switch {
	case errors.As(err, &valErr):
		views.Error(w, http.StatusBadRequest, valErr.Message)
	case errors.Is(err, services.ErrValidation):
		views.Error(w, http.StatusBadRequest, "invalid input")
	case errors.Is(err, services.ErrUnauthorized):
		views.Error(w, http.StatusUnauthorized, "invalid credentials or unauthorized")
	case errors.Is(err, services.ErrForbidden):
		views.Error(w, http.StatusForbidden, "access denied")
	case errors.Is(err, services.ErrNotFound):
		views.Error(w, http.StatusNotFound, "resource not found")
	case errors.Is(err, services.ErrConflict):
		views.Error(w, http.StatusConflict, "resource already exists")
	default:
		views.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
