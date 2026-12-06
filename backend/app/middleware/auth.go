package middleware

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/responses"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

const (
	userIDKey   = "auth_user_id"
	userRoleKey = "auth_user_role"
	tokenKey    = "auth_token"
)

/**
 * Auth verifies the Bearer JWT in the Authorization header, resolves the
 * user's role for PBAC, and stores identity locals in the Fiber context.
 */
func Auth(tokens security.TokenService, users repositories.UserRepository) fiber.Handler {
	return func(fiberContext fiber.Ctx) error {
		rawHeader := fiberContext.Get("Authorization")
		if !strings.HasPrefix(rawHeader, "Bearer ") {
			return responses.Error(fiberContext, http.StatusUnauthorized, "missing or invalid authorization header")
		}

		token := strings.TrimSpace(strings.TrimPrefix(rawHeader, "Bearer "))
		userID, verifyError := tokens.Verify(token)
		if verifyError != nil {
			return responses.Error(fiberContext, http.StatusUnauthorized, "invalid or expired token")
		}

		if users == nil {
			return responses.Error(fiberContext, http.StatusUnauthorized, "user lookup unavailable")
		}

		user, findError := users.FindUserByID(userID)
		if findError != nil {
			return responses.Error(fiberContext, http.StatusUnauthorized, "user not found")
		}

		userRole := user.Role
		if userRole == "" {
			userRole = models.RoleAdmin
		}

		fiberContext.Locals(userIDKey, userID)
		fiberContext.Locals(userRoleKey, userRole)
		fiberContext.Locals(tokenKey, token)

		return fiberContext.Next()
	}
}

/**
 * UserIDFromContext retrieves the authenticated user ID injected by Auth middleware.
 */
func UserIDFromContext(fiberContext fiber.Ctx) (int64, bool) {
	value := fiberContext.Locals(userIDKey)
	userID, valid := value.(int64)

	return userID, valid && userID > 0
}

/**
 * UserRoleFromContext retrieves the authenticated user's PBAC role injected by Auth middleware.
 */
func UserRoleFromContext(fiberContext fiber.Ctx) (models.UserRole, bool) {
	value := fiberContext.Locals(userRoleKey)
	userRole, valid := value.(models.UserRole)

	return userRole, valid && userRole != ""
}

/**
 * TokenFromContext retrieves the raw Bearer token injected by Auth middleware.
 */
func TokenFromContext(fiberContext fiber.Ctx) string {
	value := fiberContext.Locals(tokenKey)
	token, _ := value.(string)

	return token
}
