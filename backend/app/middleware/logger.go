package middleware

import (
	"log"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

/**
 * RequestLogger logs structured HTTP method, path, status code, latency, client IP,
 * and authenticated user ID (when present) for every request outside test runs.
 */
func RequestLogger() fiber.Handler {
	return func(fiberContext fiber.Ctx) error {
		startedAt := time.Now()
		handlerError := fiberContext.Next()

		if testing.Testing() {
			return handlerError
		}

		elapsed := time.Since(startedAt)
		statusCode := fiberContext.Response().StatusCode()
		httpMethod := fiberContext.Method()
		requestPath := fiberContext.Path()
		clientIP := fiberContext.IP()

		if userID, authenticated := UserIDFromContext(fiberContext); authenticated {
			log.Printf("[HTTP] %d | %10s | %s | user=%d | %s %s",
				statusCode, elapsed.Round(time.Microsecond), clientIP, userID, httpMethod, requestPath)

			return handlerError
		}

		log.Printf("[HTTP] %d | %10s | %s | %s %s",
			statusCode, elapsed.Round(time.Microsecond), clientIP, httpMethod, requestPath)

		return handlerError
	}
}
