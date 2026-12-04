package controllers

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/views"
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
func (ctrl *HealthController) Check(ginCtx *gin.Context) {
	views.OK(ginCtx, map[string]any{
		"status":    "ok",
		"service":   "karyaflow-backend",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
