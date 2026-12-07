package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	authController "github.com/nuhptr/karyaflow/backend/app/controllers/auth"
	hrisController "github.com/nuhptr/karyaflow/backend/app/controllers/hris"
	"github.com/nuhptr/karyaflow/backend/app/controllers/system"
	"github.com/nuhptr/karyaflow/backend/app/database/memory"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/routes"
	authService "github.com/nuhptr/karyaflow/backend/app/services/auth"
	hrisService "github.com/nuhptr/karyaflow/backend/app/services/hris"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/** newTestEnvironment wires a Fiber v3 app, in-memory store, and JWT service for isolated integration tests. */
func newTestEnvironment(testingContext *testing.T) (*fiber.App, *memory.Store, *security.JWTService) {
	testingContext.Helper()
	store, storeError := memory.NewStore("")
	if storeError != nil {
		testingContext.Fatalf("store init: %v", storeError)
	}

	denylist := security.NewMemoryDenylist()
	tokens := security.NewJWTServiceWithDenylist("test-jwt-secret", time.Hour, denylist)
	refreshService := security.NewRefreshService(store, 7*24*time.Hour)
	passwordResetService := security.NewPasswordResetService(store, 15*time.Minute)
	companyService := hrisService.NewCompanyService(store, store)
	roleService := hrisService.NewRoleService(store, store, store, companyService)

	return routes.NewRouter(routes.Handlers{
		Health:         system.NewHealthController(),
		Auth:           authController.NewController(authService.NewService(store, security.NewPBKDF2Hasher(), tokens, refreshService, passwordResetService)),
		Company:        hrisController.NewCompanyController(companyService),
		Team:           hrisController.NewTeamController(hrisService.NewTeamService(store, store, companyService)),
		Role:           hrisController.NewRoleController(roleService),
		Responsibility: hrisController.NewResponsibilityController(hrisService.NewResponsibilityService(store, roleService)),
		Employee:       hrisController.NewEmployeeController(hrisService.NewEmployeeService(store, store, store, companyService)),
	}, routes.Options{
		CORSOrigin: "http://localhost:3000",
		RateLimit:  middleware.NewRateLimiter(100, 100),
		Tokens:     tokens,
		Users:      store,
	}), store, tokens
}

/** newTestRouter returns an isolated Fiber v3 test application backed by memory.Store. */
func newTestRouter(testingContext *testing.T) *fiber.App {
	testingContext.Helper()
	application, _, _ := newTestEnvironment(testingContext)

	return application
}

/** doJSON sends an HTTP JSON request to the Fiber v3 app and returns status code and response bytes. */
func doJSON(testingContext *testing.T, application *fiber.App, method, path, token string, body any) (int, []byte) {
	testingContext.Helper()
	var payload bytes.Buffer

	if body != nil {
		_ = json.NewEncoder(&payload).Encode(body)
	}

	httpRequest := httptest.NewRequest(method, path, &payload)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Origin", "http://localhost:3000")

	if token != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+token)
	}

	response, testError := application.Test(httpRequest)
	if testError != nil {
		testingContext.Fatalf("fiber test request %s %s: %v", method, path, testError)
	}
	defer response.Body.Close()

	responseBytes, readError := io.ReadAll(response.Body)
	if readError != nil {
		testingContext.Fatalf("read response body: %v", readError)
	}

	return response.StatusCode, responseBytes
}

/** registerUser creates a user via POST /api/v1/auth/register and returns access and refresh tokens. */
func registerUser(testingContext *testing.T, application *fiber.App, name, email, password string) (string, string) {
	testingContext.Helper()
	statusCode, bodyBytes := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": name, "email": email, "password": password,
	})
	if statusCode != http.StatusCreated {
		testingContext.Fatalf("register expected 201, got %d: %s", statusCode, string(bodyBytes))
	}

	var registered struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}

	if decodeError := json.Unmarshal(bodyBytes, &registered); decodeError != nil {
		testingContext.Fatalf("decode register response: %v", decodeError)
	}

	return registered.Data.Token, registered.Data.RefreshToken
}
