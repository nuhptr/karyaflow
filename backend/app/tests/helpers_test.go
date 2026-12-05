package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	authctrl "github.com/nuhptr/karyaflow/backend/app/controllers/auth"
	hrisctrl "github.com/nuhptr/karyaflow/backend/app/controllers/hris"
	"github.com/nuhptr/karyaflow/backend/app/controllers/system"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/repositories/memory"
	"github.com/nuhptr/karyaflow/backend/app/routes"
	authsvc "github.com/nuhptr/karyaflow/backend/app/services/auth"
	hrissvc "github.com/nuhptr/karyaflow/backend/app/services/hris"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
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
	denylist := memory.NewTokenDenylistStore()
	tokens := security.NewJWTServiceWithDenylist("test-jwt-secret", time.Hour, denylist)
	refreshSvc := security.NewRefreshService(store, 7*24*time.Hour)
	companySvc := hrissvc.NewCompanyService(store)
	roleSvc := hrissvc.NewRoleService(store, store, companySvc)

	return routes.NewRouter(routes.Handlers{
		Health:         system.NewHealthController(),
		Auth:           authctrl.NewController(authsvc.NewService(store, security.NewPBKDF2Hasher(), tokens, refreshSvc)),
		Company:        hrisctrl.NewCompanyController(companySvc),
		Team:           hrisctrl.NewTeamController(hrissvc.NewTeamService(store, companySvc)),
		Role:           hrisctrl.NewRoleController(roleSvc),
		Responsibility: hrisctrl.NewResponsibilityController(hrissvc.NewResponsibilityService(store, roleSvc)),
		Employee:       hrisctrl.NewEmployeeController(hrissvc.NewEmployeeService(store, store, store, companySvc)),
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
