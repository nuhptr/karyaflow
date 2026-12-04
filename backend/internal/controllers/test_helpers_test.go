package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/controllers"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/repositories/memory"
	"github.com/nuhptr/karyaflow/backend/internal/routes"
	"github.com/nuhptr/karyaflow/backend/internal/services"
	"github.com/nuhptr/karyaflow/backend/internal/services/security"
)

/**
 * newTestRouter wires a Gin test router backed by an isolated memory.Store
 * so integration tests run fast with zero external database dependencies.
 */
func newTestRouter(testCtx *testing.T) http.Handler {
	testCtx.Helper()
	gin.SetMode(gin.TestMode)

	store, err := memory.NewStore("")
	if err != nil {
		testCtx.Fatalf("store init: %v", err)
	}
	tokens := security.NewJWTService("test-jwt-secret", time.Hour)
	companySvc := services.NewCompanyService(store)
	roleSvc := services.NewRoleService(store, store, companySvc)

	return routes.NewRouter(routes.Handlers{
		Health:         controllers.NewHealthController(),
		Auth:           controllers.NewAuthController(services.NewAuthService(store, security.NewPBKDF2Hasher(), tokens)),
		Company:        controllers.NewCompanyController(companySvc),
		Team:           controllers.NewTeamController(services.NewTeamService(store, companySvc)),
		Role:           controllers.NewRoleController(roleSvc),
		Responsibility: controllers.NewResponsibilityController(services.NewResponsibilityService(store, roleSvc)),
		Employee:       controllers.NewEmployeeController(services.NewEmployeeService(store, store, store, companySvc)),
	}, routes.Options{
		CORSOrigin: "http://localhost:3000",
		RateLimit:  middleware.NewRateLimiter(100, 100),
		Tokens:     tokens,
	})
}

/**
 * doReq executes an HTTP request against the test router with optional
 * Bearer token and JSON body, returning the recorded response.
 */
func doReq(router http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	var payload bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&payload).Encode(body)
	}
	req := httptest.NewRequest(method, path, &payload)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:3000")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}
