package middleware

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
)

/**
 * CORS enforces a strict allowlist of browser origins and short-circuits
 * OPTIONS preflight requests with 204 No Content.
 */
func CORS(allowedOrigin string) fiber.Handler {
	origins := make(map[string]struct{})

	for entry := range strings.SplitSeq(allowedOrigin, ",") {
		if trimmed := strings.TrimSpace(entry); trimmed != "" {
			origins[trimmed] = struct{}{}
		}
	}

	return func(fiberContext fiber.Ctx) error {
		origin := fiberContext.Get("Origin")

		if _, allowed := origins[origin]; allowed {
			fiberContext.Set("Access-Control-Allow-Origin", origin)
			fiberContext.Set("Vary", "Origin")
			fiberContext.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			fiberContext.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			fiberContext.Set("Access-Control-Max-Age", "600")
		}

		if fiberContext.Method() == http.MethodOptions {
			return fiberContext.SendStatus(http.StatusNoContent)
		}

		return fiberContext.Next()
	}
}
