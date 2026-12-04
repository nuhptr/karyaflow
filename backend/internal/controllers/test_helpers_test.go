package controllers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/controllers"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/routes"
	"github.com/nuhptr/karyaflow/backend/internal/services"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	store, err := repositories.NewMemoryStore("")
	if err != nil {
		t.Fatalf("store init: %v", err)
	}
	tokens := services.NewJWTService("test-jwt-secret", time.Hour)
	companySvc := services.NewCompanyService(store)
	roleSvc := services.NewRoleService(store, store, companySvc)

	return routes.NewRouter(routes.Handlers{
		Health:         controllers.NewHealthController(),
		Auth:           controllers.NewAuthController(services.NewAuthService(store, services.NewPBKDF2Hasher(), tokens)),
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

func doReq(r http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:3000")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}
