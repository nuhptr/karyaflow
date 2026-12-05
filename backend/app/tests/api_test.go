package tests

import (
	"encoding/json"
	"net/http"
	"testing"
)

/**
 * TestHealthAndSecurityHeaders verifies liveness probe, security headers,
 * and strict CORS response headers on the Gin router.
 */
func TestHealthAndSecurityHeaders(testCtx *testing.T) {
	router := newTestRouter(testCtx)
	recorder := doReq(router, http.MethodGet, "/api/v1/health", "", nil)
	if recorder.Code != http.StatusOK {
		testCtx.Fatalf("expected 200, got %d", recorder.Code)
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
		testCtx.Fatal("missing X-Content-Type-Options header")
	}
	if recorder.Header().Get("X-Frame-Options") != "DENY" {
		testCtx.Fatal("missing X-Frame-Options header")
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		testCtx.Fatal("missing CORS allow origin header")
	}
}

/**
 * TestRefreshRotationEndpoint verifies that a presented refresh token is
 * single-use, that reuse is rejected, and that the issued access token works.
 */
func TestRefreshRotationEndpoint(testCtx *testing.T) {
	router := newTestRouter(testCtx)
	reg := doReq(router, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Rani Admin", "email": "rani@karyaflow.io", "password": "Password123!",
	})
	if reg.Code != http.StatusCreated {
		testCtx.Fatalf("register expected 201, got %d: %s", reg.Code, reg.Body.String())
	}

	var registered struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(reg.Body.Bytes(), &registered); err != nil {
		testCtx.Fatalf("decode register response: %v", err)
	}
	if registered.Data.RefreshToken == "" {
		testCtx.Fatal("expected refresh_token in register response")
	}

	rotated := doReq(router, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": registered.Data.RefreshToken,
	})
	if rotated.Code != http.StatusOK {
		testCtx.Fatalf("refresh expected 200, got %d: %s", rotated.Code, rotated.Body.String())
	}
	var refreshed struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rotated.Body.Bytes(), &refreshed); err != nil {
		testCtx.Fatalf("decode refresh response: %v", err)
	}
	if refreshed.Data.RefreshToken == "" || refreshed.Data.RefreshToken == registered.Data.RefreshToken {
		testCtx.Fatal("expected a distinct rotated refresh token")
	}
	if me := doReq(router, http.MethodGet, "/api/v1/auth/me", refreshed.Data.Token, nil); me.Code != http.StatusOK {
		testCtx.Fatalf("new access token expected 200 on /me, got %d", me.Code)
	}
	if reuse := doReq(router, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": registered.Data.RefreshToken,
	}); reuse.Code != http.StatusUnauthorized {
		testCtx.Fatalf("reused refresh token expected 401, got %d", reuse.Code)
	}
	if family := doReq(router, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": refreshed.Data.RefreshToken,
	}); family.Code != http.StatusUnauthorized {
		testCtx.Fatalf("expected reuse to revoke the whole family, got %d", family.Code)
	}
}
