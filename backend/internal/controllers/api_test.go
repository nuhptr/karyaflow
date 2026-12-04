package controllers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestHealthAndSecurityHeaders(t *testing.T) {
	r := newTestRouter(t)
	rec := doReq(r, http.MethodGet, "/api/v1/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing X-Content-Type-Options header")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("missing X-Frame-Options header")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Fatal("missing CORS allow origin header")
	}
}

func TestAuthAndFullHRISCRUDFlow(t *testing.T) {
	r := newTestRouter(t)

	reg := doReq(r, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Adi Admin", "email": "adi@karyaflow.io", "password": "Password123!",
	})
	if reg.Code != http.StatusCreated {
		t.Fatalf("register expected 201, got %d: %s", reg.Code, reg.Body.String())
	}
	if bytes.Contains(reg.Body.Bytes(), []byte("PasswordHash")) || bytes.Contains(reg.Body.Bytes(), []byte("pbkdf2$")) {
		t.Fatal("password hash leaked in register response")
	}
	var authRes struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(reg.Body.Bytes(), &authRes)
	tok := authRes.Data.Token

	if me := doReq(r, http.MethodGet, "/api/v1/auth/me", tok, nil); me.Code != http.StatusOK {
		t.Fatalf("me expected 200, got %d", me.Code)
	}

	var idRes struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	comp := doReq(r, http.MethodPost, "/api/v1/companies", tok, map[string]any{"name": "KaryaFlow Corp"})
	if comp.Code != http.StatusCreated {
		t.Fatalf("create company expected 201, got %d", comp.Code)
	}
	_ = json.Unmarshal(comp.Body.Bytes(), &idRes)
	compID := idRes.Data.ID

	team := doReq(r, http.MethodPost, "/api/v1/teams", tok, map[string]any{"company_id": compID, "name": "Engineering"})
	if team.Code != http.StatusCreated {
		t.Fatalf("create team expected 201, got %d", team.Code)
	}
	_ = json.Unmarshal(team.Body.Bytes(), &idRes)
	teamID := idRes.Data.ID

	role := doReq(r, http.MethodPost, "/api/v1/roles", tok, map[string]any{"company_id": compID, "name": "Backend Engineer"})
	if role.Code != http.StatusCreated {
		t.Fatalf("create role expected 201, got %d", role.Code)
	}
	_ = json.Unmarshal(role.Body.Bytes(), &idRes)
	roleID := idRes.Data.ID

	resp := doReq(r, http.MethodPost, "/api/v1/responsibilities", tok, map[string]any{"role_id": roleID, "name": "Build APIs"})
	if resp.Code != http.StatusCreated {
		t.Fatalf("create responsibility expected 201, got %d", resp.Code)
	}

	emp := doReq(r, http.MethodPost, "/api/v1/employees", tok, map[string]any{
		"company_id": compID, "team_id": teamID, "role_id": roleID,
		"name": "Budi", "email": "budi@karyaflow.io", "gender": "MALE", "age": 28,
	})
	if emp.Code != http.StatusCreated {
		t.Fatalf("create employee expected 201, got %d: %s", emp.Code, emp.Body.String())
	}

	list := doReq(r, http.MethodGet, fmt.Sprintf("/api/v1/employees?company_id=%d&search=budi", compID), tok, nil)
	if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte("budi@karyaflow.io")) {
		t.Fatalf("list employees failed: %d %s", list.Code, list.Body.String())
	}

	if logout := doReq(r, http.MethodPost, "/api/v1/auth/logout", tok, nil); logout.Code != http.StatusOK {
		t.Fatalf("logout expected 200, got %d", logout.Code)
	}
	if after := doReq(r, http.MethodGet, "/api/v1/auth/me", tok, nil); after.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", after.Code)
	}
}
