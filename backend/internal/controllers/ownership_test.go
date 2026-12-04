package controllers_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

/**
 * TestOwnershipIsolation verifies that users cannot read, modify, or delete
 * companies or sub-resources owned by another tenant.
 */
func TestOwnershipIsolation(testCtx *testing.T) {
	router := newTestRouter(testCtx)

	regOwnerA := doReq(router, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Owner A", "email": "owner-a@karyaflow.io", "password": "Password123!",
	})
	regOwnerB := doReq(router, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Owner B", "email": "owner-b@karyaflow.io", "password": "Password123!",
	})

	var resOwnerA, resOwnerB struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(regOwnerA.Body.Bytes(), &resOwnerA)
	_ = json.Unmarshal(regOwnerB.Body.Bytes(), &resOwnerB)

	comp := doReq(router, http.MethodPost, "/api/v1/companies", resOwnerA.Data.Token, map[string]any{
		"name": "Secret Corp",
	})
	var idRes struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(comp.Body.Bytes(), &idRes)
	compID := idRes.Data.ID

	upd := doReq(router, http.MethodPut, fmt.Sprintf("/api/v1/companies/%d", compID), resOwnerB.Data.Token, map[string]any{
		"name": "Hijacked Corp",
	})
	if upd.Code != http.StatusForbidden {
		testCtx.Fatalf("expected 403 for cross-tenant update, got %d", upd.Code)
	}

	del := doReq(router, http.MethodDelete, fmt.Sprintf("/api/v1/companies/%d", compID), resOwnerB.Data.Token, nil)
	if del.Code != http.StatusForbidden {
		testCtx.Fatalf("expected 403 for cross-tenant delete, got %d", del.Code)
	}

	teams := doReq(router, http.MethodGet, fmt.Sprintf("/api/v1/teams?company_id=%d", compID), resOwnerB.Data.Token, nil)
	if teams.Code != http.StatusForbidden {
		testCtx.Fatalf("expected 403 for cross-tenant teams list, got %d", teams.Code)
	}
}
