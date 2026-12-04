package controllers

import (
	"net/http"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/views"
)

// HealthController handles liveness and readiness probes.
type HealthController struct{}

// NewHealthController creates a HealthController.
func NewHealthController() *HealthController {
	return &HealthController{}
}

func (c *HealthController) Check(w http.ResponseWriter, _ *http.Request) {
	views.OK(w, map[string]any{
		"status":    "ok",
		"service":   "karyaflow-backend",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
