package controllers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestOwnershipIsolation(t *testing.T) {
	r := newTestRouter(t)

	regA := doReq(r, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Owner A", "email": "owner-a@karyaflow.io", "password": "Password123!",
	})
	regB := doReq(r, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Owner B", "email": "owner-b@karyaflow.io", "password": "Password123!",
	})

	var resA, resB struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(regA.Body.Bytes(), &resA)
	_ = json.Unmarshal(regB.Body.Bytes(), &resB)

	comp := doReq(r, http.MethodPost, "/api/v1/companies", resA.Data.Token, map[string]any{
		"name": "Secret Corp",
	})
	var idRes struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(comp.Body.Bytes(), &idRes)
	compID := idRes.Data.ID

	upd := doReq(r, http.MethodPut, fmt.Sprintf("/api/v1/companies/%d", compID), resB.Data.Token, map[string]any{
		"name": "Hijacked Corp",
	})
	if upd.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-tenant update, got %d", upd.Code)
	}

	del := doReq(r, http.MethodDelete, fmt.Sprintf("/api/v1/companies/%d", compID), resB.Data.Token, nil)
	if del.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-tenant delete, got %d", del.Code)
	}

	teams := doReq(r, http.MethodGet, fmt.Sprintf("/api/v1/teams?company_id=%d", compID), resB.Data.Token, nil)
	if teams.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-tenant teams list, got %d", teams.Code)
	}
}
