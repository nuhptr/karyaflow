package system

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/responses"
)

/**
 * HealthController exposes the liveness and readiness probe endpoint.
 */
type HealthController struct{}

/**
 * NewHealthController constructs a HealthController instance.
 */
func NewHealthController() *HealthController {
	return &HealthController{}
}

/**
 * Check handles GET /api/v1/health and returns service liveness metadata.
 */
func (controller *HealthController) Check(fiberContext fiber.Ctx) error {
	return responses.OK(fiberContext, map[string]any{
		"status":    "ok",
		"service":   "karyaflow-backend",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
