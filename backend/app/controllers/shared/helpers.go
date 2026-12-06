package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	serviceshared "github.com/nuhptr/karyaflow/backend/app/services/shared"
)

const maxJSONBodyBytes = 1 << 20

/**
 * DecodeJSON strictly decodes a single JSON object from the Fiber request body,
 * bounding payload size and rejecting unknown fields or trailing tokens.
 */
func DecodeJSON(fiberContext fiber.Ctx, target any) error {
	limitedReader := io.LimitReader(bytes.NewReader(fiberContext.Body()), maxJSONBodyBytes)
	decoder := json.NewDecoder(limitedReader)
	decoder.DisallowUnknownFields()

	if decodeError := decoder.Decode(target); decodeError != nil {
		return errors.New("invalid JSON payload")
	}

	if trailingError := decoder.Decode(&struct{}{}); trailingError != io.EOF {
		return errors.New("invalid JSON payload")
	}

	return nil
}

/**
 * ParsePathID parses a positive int64 route parameter from the Fiber context.
 */
func ParsePathID(fiberContext fiber.Ctx, parameterName string) (int64, bool) {
	parsedID, parseError := strconv.ParseInt(fiberContext.Params(parameterName), 10, 64)

	return parsedID, parseError == nil && parsedID > 0
}

/**
 * ParseQueryID parses a positive int64 query string parameter from the Fiber request.
 */
func ParseQueryID(fiberContext fiber.Ctx, parameterName string) (int64, bool) {
	rawValue := fiberContext.Query(parameterName)
	if rawValue == "" {
		return 0, false
	}

	parsedID, parseError := strconv.ParseInt(rawValue, 10, 64)

	return parsedID, parseError == nil && parsedID > 0
}

/**
 * RequireUserID extracts the authenticated user ID from the Fiber request context.
 */
func RequireUserID(fiberContext fiber.Ctx) (int64, bool) {
	return middleware.UserIDFromContext(fiberContext)
}

/**
 * HandleServiceError translates domain service errors into safe HTTP JSON responses.
 */
func HandleServiceError(fiberContext fiber.Ctx, serviceError error) error {
	var validationError serviceshared.ValidationError

	switch {
	case errors.As(serviceError, &validationError):
		return responses.Error(fiberContext, http.StatusBadRequest, validationError.Message)
	case errors.Is(serviceError, serviceshared.ErrValidation):
		return responses.Error(fiberContext, http.StatusBadRequest, "invalid input")
	case errors.Is(serviceError, serviceshared.ErrUnauthorized):
		return responses.Error(fiberContext, http.StatusUnauthorized, "invalid credentials or unauthorized")
	case errors.Is(serviceError, serviceshared.ErrForbidden):
		return responses.Error(fiberContext, http.StatusForbidden, "access denied")
	case errors.Is(serviceError, serviceshared.ErrNotFound):
		return responses.Error(fiberContext, http.StatusNotFound, "resource not found")
	case errors.Is(serviceError, serviceshared.ErrConflict):
		return responses.Error(fiberContext, http.StatusConflict, "resource already exists")
	default:
		return responses.Error(fiberContext, http.StatusInternalServerError, "internal server error")
	}
}
