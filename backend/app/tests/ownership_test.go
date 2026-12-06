package tests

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
func TestOwnershipIsolation(testingContext *testing.T) {
	application := newTestRouter(testingContext)
	ownerAToken, _ := registerUser(testingContext, application, "Owner A", "owner-a@karyaflow.io", "Password123!")
	ownerBToken, _ := registerUser(testingContext, application, "Owner B", "owner-b@karyaflow.io", "Password123!")

	companyStatus, companyBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/companies", ownerAToken, map[string]any{
		"name": "Secret Corp",
	})
	if companyStatus != http.StatusCreated {
		testingContext.Fatalf("create company expected 201, got %d", companyStatus)
	}

	var identifierResponse struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}

	_ = json.Unmarshal(companyBody, &identifierResponse)
	companyID := identifierResponse.Data.ID

	updateStatus, _ := doJSON(testingContext, application, http.MethodPut, fmt.Sprintf("/api/v1/companies/%d", companyID), ownerBToken, map[string]any{
		"name": "Hijacked Corp",
	})
	if updateStatus != http.StatusForbidden {
		testingContext.Fatalf("expected 403 for cross-tenant update, got %d", updateStatus)
	}

	deleteStatus, _ := doJSON(testingContext, application, http.MethodDelete, fmt.Sprintf("/api/v1/companies/%d", companyID), ownerBToken, nil)
	if deleteStatus != http.StatusForbidden {
		testingContext.Fatalf("expected 403 for cross-tenant delete, got %d", deleteStatus)
	}

	teamsStatus, _ := doJSON(testingContext, application, http.MethodGet, fmt.Sprintf("/api/v1/teams?company_id=%d", companyID), ownerBToken, nil)
	if teamsStatus != http.StatusForbidden {
		testingContext.Fatalf("expected 403 for cross-tenant teams list, got %d", teamsStatus)
	}
}
