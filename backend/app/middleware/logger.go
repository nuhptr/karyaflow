package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

/**
 * RequestLogger logs structured HTTP method, path, status code, latency, client IP,
 * and authenticated user ID (when present) for every request outside test mode.
 */
func RequestLogger() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		startedAt := time.Now()
		ginContext.Next()

		if gin.Mode() == gin.TestMode {
			return
		}

		elapsed := time.Since(startedAt)
		statusCode := ginContext.Writer.Status()
		httpMethod := ginContext.Request.Method
		requestPath := ginContext.Request.URL.Path
		clientIP := ginContext.ClientIP()

		if userID, authenticated := UserIDFromContext(ginContext); authenticated {
			log.Printf("[HTTP] %d | %10s | %s | user=%d | %s %s",
				statusCode, elapsed.Round(time.Microsecond), clientIP, userID, httpMethod, requestPath)
			return
		}

		log.Printf("[HTTP] %d | %10s | %s | %s %s",
			statusCode, elapsed.Round(time.Microsecond), clientIP, httpMethod, requestPath)
	}
}
