package middleware

import "github.com/gofiber/fiber/v3"

/**
 * SecurityHeaders attaches hardened HTTP security response headers to every
 * response to mitigate MIME sniffing, clickjacking, and content injection.
 */
func SecurityHeaders() fiber.Handler {
	return func(fiberContext fiber.Ctx) error {
		fiberContext.Set("X-Content-Type-Options", "nosniff")
		fiberContext.Set("X-Frame-Options", "DENY")
		fiberContext.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		fiberContext.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		fiberContext.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		fiberContext.Set("Cache-Control", "no-store")

		return fiberContext.Next()
	}
}
