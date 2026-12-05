package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

/**
 * SecurityHeaders attaches hardened HTTP security response headers and
 * caps incoming request bodies at 1 MB to mitigate DoS and clickjacking.
 */
func SecurityHeaders() gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		headers := ginCtx.Writer.Header()
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("X-Frame-Options", "DENY")
		headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		headers.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		headers.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		headers.Set("Cache-Control", "no-store")

		ginCtx.Request.Body = http.MaxBytesReader(
			ginCtx.Writer,
			ginCtx.Request.Body,
			maxRequestBodyBytes,
		)
		ginCtx.Next()
	}
}
