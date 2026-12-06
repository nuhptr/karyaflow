package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

/**
 * CORS enforces a strict allowlist of browser origins and short-circuits
 * OPTIONS preflight requests with 204 No Content.
 */
func CORS(allowedOrigin string) gin.HandlerFunc {
	origins := make(map[string]struct{})
	for entry := range strings.SplitSeq(allowedOrigin, ",") {
		if trimmed := strings.TrimSpace(entry); trimmed != "" {
			origins[trimmed] = struct{}{}
		}
	}

	return func(ginCtx *gin.Context) {
		origin := ginCtx.GetHeader("Origin")
		if _, allowed := origins[origin]; allowed {
			headers := ginCtx.Writer.Header()
			headers.Set("Access-Control-Allow-Origin", origin)
			headers.Set("Vary", "Origin")
			headers.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			headers.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			headers.Set("Access-Control-Max-Age", "600")
		}

		if ginCtx.Request.Method == http.MethodOptions {
			ginCtx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ginCtx.Next()
	}
}
