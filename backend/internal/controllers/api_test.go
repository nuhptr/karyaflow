package controllers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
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
 * TestAuthAndFullHRISCRUDFlow exercises registration, auth/me, company,
 * team, role, responsibility, employee CRUD/search, and logout revocation.
 */
func TestAuthAndFullHRISCRUDFlow(testCtx *testing.T) {
	router := newTestRouter(testCtx)

	reg := doReq(router, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Adi Admin", "email": "adi@karyaflow.io", "password": "Password123!",
	})
	if reg.Code != http.StatusCreated {
		testCtx.Fatalf("register expected 201, got %d: %s", reg.Code, reg.Body.String())
	}
	if bytes.Contains(reg.Body.Bytes(), []byte("PasswordHash")) || bytes.Contains(reg.Body.Bytes(), []byte("pbkdf2$")) {
		testCtx.Fatal("password hash leaked in register response")
	}
	var authRes struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(reg.Body.Bytes(), &authRes)
	token := authRes.Data.Token

	if me := doReq(router, http.MethodGet, "/api/v1/auth/me", token, nil); me.Code != http.StatusOK {
		testCtx.Fatalf("me expected 200, got %d", me.Code)
	}

	var idRes struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	comp := doReq(router, http.MethodPost, "/api/v1/companies", token, map[string]any{"name": "KaryaFlow Corp"})
	if comp.Code != http.StatusCreated {
		testCtx.Fatalf("create company expected 201, got %d", comp.Code)
	}
	_ = json.Unmarshal(comp.Body.Bytes(), &idRes)
	compID := idRes.Data.ID

	team := doReq(router, http.MethodPost, "/api/v1/teams", token, map[string]any{"company_id": compID, "name": "Engineering"})
	if team.Code != http.StatusCreated {
		testCtx.Fatalf("create team expected 201, got %d", team.Code)
	}
	_ = json.Unmarshal(team.Body.Bytes(), &idRes)
	teamID := idRes.Data.ID

	role := doReq(router, http.MethodPost, "/api/v1/roles", token, map[string]any{"company_id": compID, "name": "Backend Engineer"})
	if role.Code != http.StatusCreated {
		testCtx.Fatalf("create role expected 201, got %d", role.Code)
	}
	_ = json.Unmarshal(role.Body.Bytes(), &idRes)
	roleID := idRes.Data.ID

	resp := doReq(router, http.MethodPost, "/api/v1/responsibilities", token, map[string]any{"role_id": roleID, "name": "Build APIs"})
	if resp.Code != http.StatusCreated {
		testCtx.Fatalf("create responsibility expected 201, got %d", resp.Code)
	}

	emp := doReq(router, http.MethodPost, "/api/v1/employees", token, map[string]any{
		"company_id": compID, "team_id": teamID, "role_id": roleID,
		"name": "Budi", "email": "budi@karyaflow.io", "gender": "MALE", "age": 28,
	})
	if emp.Code != http.StatusCreated {
		testCtx.Fatalf("create employee expected 201, got %d: %s", emp.Code, emp.Body.String())
	}

	list := doReq(router, http.MethodGet, fmt.Sprintf("/api/v1/employees?company_id=%d&search=budi", compID), token, nil)
	if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte("budi@karyaflow.io")) {
		testCtx.Fatalf("list employees failed: %d %s", list.Code, list.Body.String())
	}

	if logout := doReq(router, http.MethodPost, "/api/v1/auth/logout", token, nil); logout.Code != http.StatusOK {
		testCtx.Fatalf("logout expected 200, got %d", logout.Code)
	}
	if after := doReq(router, http.MethodGet, "/api/v1/auth/me", token, nil); after.Code != http.StatusUnauthorized {
		testCtx.Fatalf("expected 401 after logout, got %d", after.Code)
	}
}
