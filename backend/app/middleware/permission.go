package middleware

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/responses"
)

/**
 * RequirePermission enforces granular PBAC authorization by verifying that the
 * authenticated user's role grants the required permission before proceeding.
 */
func RequirePermission(requiredPermission models.Permission) fiber.Handler {
	return func(fiberContext fiber.Ctx) error {
		userRole, exists := UserRoleFromContext(fiberContext)
		if !exists || !models.HasPermission(userRole, requiredPermission) {
			return responses.Error(fiberContext, http.StatusForbidden, "insufficient permissions")
		}

		return fiberContext.Next()
	}
}
