package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

/**
 * TestHealthAndSecurityHeaders verifies liveness probe, security headers,
 * and strict CORS response headers on the Fiber v3 router.
 */
func TestHealthAndSecurityHeaders(testingContext *testing.T) {
	application := newTestRouter(testingContext)

	httpRequest := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	httpRequest.Header.Set("Origin", "http://localhost:3000")

	response, testError := application.Test(httpRequest)
	if testError != nil {
		testingContext.Fatalf("health request failed: %v", testError)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		testingContext.Fatalf("expected 200, got %d", response.StatusCode)
	}

	if response.Header.Get("X-Content-Type-Options") != "nosniff" {
		testingContext.Fatal("missing X-Content-Type-Options header")
	}

	if response.Header.Get("X-Frame-Options") != "DENY" {
		testingContext.Fatal("missing X-Frame-Options header")
	}

	if response.Header.Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		testingContext.Fatal("missing CORS allow origin header")
	}
}

/**
 * TestRefreshRotationEndpoint verifies that a presented refresh token is
 * single-use, that reuse is rejected, and that the issued access token works.
 */
func TestRefreshRotationEndpoint(testingContext *testing.T) {
	application := newTestRouter(testingContext)
	_, initialRefreshToken := registerUser(testingContext, application, "Rani Admin", "rani@karyaflow.io", "Password123!")

	if initialRefreshToken == "" {
		testingContext.Fatal("expected refresh_token in register response")
	}

	refreshStatus, refreshBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": initialRefreshToken,
	})
	if refreshStatus != http.StatusOK {
		testingContext.Fatalf("refresh expected 200, got %d: %s", refreshStatus, string(refreshBody))
	}

	var refreshed struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}

	if decodeError := json.Unmarshal(refreshBody, &refreshed); decodeError != nil {
		testingContext.Fatalf("decode refresh response: %v", decodeError)
	}

	if refreshed.Data.RefreshToken == "" || refreshed.Data.RefreshToken == initialRefreshToken {
		testingContext.Fatal("expected a distinct rotated refresh token")
	}

	profileStatus, _ := doJSON(testingContext, application, http.MethodGet, "/api/v1/auth/me", refreshed.Data.Token, nil)
	if profileStatus != http.StatusOK {
		testingContext.Fatalf("new access token expected 200 on /me, got %d", profileStatus)
	}

	reuseStatus, _ := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": initialRefreshToken,
	})
	if reuseStatus != http.StatusUnauthorized {
		testingContext.Fatalf("reused refresh token expected 401, got %d", reuseStatus)
	}

	familyStatus, _ := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": refreshed.Data.RefreshToken,
	})
	if familyStatus != http.StatusUnauthorized {
		testingContext.Fatalf("expected reuse to revoke the whole family, got %d", familyStatus)
	}
}
