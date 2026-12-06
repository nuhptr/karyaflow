package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

/**
 * TestAuthAndFullHRISCRUDFlow exercises registration, auth/me, company,
 * team, role, responsibility, employee CRUD/search, and logout revocation.
 */
func TestAuthAndFullHRISCRUDFlow(testingContext *testing.T) {
	application := newTestRouter(testingContext)

	registerStatus, registerBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name": "Adi Admin", "email": "adi@karyaflow.io", "password": "Password123!",
	})
	if registerStatus != http.StatusCreated {
		testingContext.Fatalf("register expected 201, got %d: %s", registerStatus, string(registerBody))
	}

	if bytes.Contains(registerBody, []byte("PasswordHash")) || bytes.Contains(registerBody, []byte("pbkdf2$")) {
		testingContext.Fatal("password hash leaked in register response")
	}

	var authResponse struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	_ = json.Unmarshal(registerBody, &authResponse)
	token := authResponse.Data.Token

	profileStatus, _ := doJSON(testingContext, application, http.MethodGet, "/api/v1/auth/me", token, nil)
	if profileStatus != http.StatusOK {
		testingContext.Fatalf("me expected 200, got %d", profileStatus)
	}

	var identifierResponse struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}

	companyStatus, companyBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/companies", token, map[string]any{"name": "Karyaflow Corp"})
	if companyStatus != http.StatusCreated {
		testingContext.Fatalf("create company expected 201, got %d", companyStatus)
	}

	_ = json.Unmarshal(companyBody, &identifierResponse)
	companyID := identifierResponse.Data.ID

	teamStatus, teamBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/teams", token, map[string]any{"company_id": companyID, "name": "Engineering"})
	if teamStatus != http.StatusCreated {
		testingContext.Fatalf("create team expected 201, got %d", teamStatus)
	}

	_ = json.Unmarshal(teamBody, &identifierResponse)
	teamID := identifierResponse.Data.ID

	roleStatus, roleBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/roles", token, map[string]any{"company_id": companyID, "name": "Backend Engineer"})
	if roleStatus != http.StatusCreated {
		testingContext.Fatalf("create role expected 201, got %d", roleStatus)
	}

	_ = json.Unmarshal(roleBody, &identifierResponse)
	roleID := identifierResponse.Data.ID

	responsibilityStatus, _ := doJSON(testingContext, application, http.MethodPost, "/api/v1/responsibilities", token, map[string]any{"role_id": roleID, "name": "Build APIs"})
	if responsibilityStatus != http.StatusCreated {
		testingContext.Fatalf("create responsibility expected 201, got %d", responsibilityStatus)
	}

	employeeStatus, employeeBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/employees", token, map[string]any{
		"company_id": companyID, "team_id": teamID, "role_id": roleID,
		"name": "Budi", "email": "budi@karyaflow.io", "gender": "MALE", "age": 28,
	})
	if employeeStatus != http.StatusCreated {
		testingContext.Fatalf("create employee expected 201, got %d: %s", employeeStatus, string(employeeBody))
	}

	listStatus, listBody := doJSON(testingContext, application, http.MethodGet, fmt.Sprintf("/api/v1/employees?company_id=%d&search=budi", companyID), token, nil)
	if listStatus != http.StatusOK || !bytes.Contains(listBody, []byte("budi@karyaflow.io")) {
		testingContext.Fatalf("list employees failed: %d %s", listStatus, string(listBody))
	}

	logoutStatus, _ := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/logout", token, nil)
	if logoutStatus != http.StatusOK {
		testingContext.Fatalf("logout expected 200, got %d", logoutStatus)
	}

	afterLogoutStatus, _ := doJSON(testingContext, application, http.MethodGet, "/api/v1/auth/me", token, nil)
	if afterLogoutStatus != http.StatusUnauthorized {
		testingContext.Fatalf("expected 401 after logout, got %d", afterLogoutStatus)
	}
}
