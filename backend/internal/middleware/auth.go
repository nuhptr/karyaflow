package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/services/security"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

const (
	userIDKey = "auth_user_id"
	tokenKey  = "auth_token"
)

/**
 * Auth verifies the Bearer JWT in the Authorization header and stores the
 * authenticated user ID and raw token in the Gin request context.
 */
func Auth(tokens security.TokenService) gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		rawHeader := ginCtx.GetHeader("Authorization")
		if !strings.HasPrefix(rawHeader, "Bearer ") {
			views.Error(ginCtx, http.StatusUnauthorized, "missing or invalid authorization header")
			ginCtx.Abort()
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(rawHeader, "Bearer "))
		userID, err := tokens.Verify(token)
		if err != nil {
			views.Error(ginCtx, http.StatusUnauthorized, "invalid or expired token")
			ginCtx.Abort()
			return
		}
		ginCtx.Set(userIDKey, userID)
		ginCtx.Set(tokenKey, token)
		ginCtx.Next()
	}
}

/**
 * UserIDFromContext retrieves the authenticated user ID injected by Auth middleware.
 */
func UserIDFromContext(ginCtx *gin.Context) (int64, bool) {
	value, exists := ginCtx.Get(userIDKey)
	if !exists {
		return 0, false
	}
	userID, valid := value.(int64)
	return userID, valid && userID > 0
}

/**
 * TokenFromContext retrieves the raw Bearer token injected by Auth middleware.
 */
func TokenFromContext(ginCtx *gin.Context) string {
	value, exists := ginCtx.Get(tokenKey)
	if !exists {
		return ""
	}
	token, _ := value.(string)
	return token
}
