package tests

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/nuhptr/karyaflow/backend/app/models"
)

/**
 * TestHasPermissionMatrix verifies that granular permission checks grant only
 * expected capabilities per role and default-deny unknown or empty roles.
 */
func TestHasPermissionMatrix(testingContext *testing.T) {
	if !models.HasPermission(models.RoleAdmin, models.PermissionCompanyDelete) {
		testingContext.Fatal("expected admin role to have company:delete permission")
	}

	if models.HasPermission(models.RoleManager, models.PermissionCompanyDelete) {
		testingContext.Fatal("expected manager role to be denied company:delete permission")
	}

	if !models.HasPermission(models.RoleEditor, models.PermissionEmployeeUpdate) {
		testingContext.Fatal("expected editor role to have employee:update permission")
	}

	if models.HasPermission(models.RoleEditor, models.PermissionEmployeeDelete) {
		testingContext.Fatal("expected editor role to be denied employee:delete permission")
	}

	if !models.HasPermission(models.RoleViewer, models.PermissionCompanyRead) {
		testingContext.Fatal("expected viewer role to have company:read permission")
	}

	if models.HasPermission(models.RoleViewer, models.PermissionEmployeeCreate) {
		testingContext.Fatal("expected viewer role to be denied employee:create permission")
	}

	if models.HasPermission(models.UserRole("unknown"), models.PermissionCompanyRead) {
		testingContext.Fatal("expected unknown role to default-deny")
	}

	if models.HasPermission(models.UserRole(""), models.PermissionCompanyRead) {
		testingContext.Fatal("expected empty role to default-deny")
	}
}

/**
 * TestPBACRouteEnforcement verifies that Fiber v3 route middleware enforces
 * granular role permissions for viewer and editor accounts.
 */
func TestPBACRouteEnforcement(testingContext *testing.T) {
	application, store, tokens := newTestEnvironment(testingContext)

	viewer, viewerError := store.CreateUser(models.User{
		Name:         "Vera Viewer",
		Email:        "viewer@karyaflow.io",
		Role:         models.RoleViewer,
		PasswordHash: "seeded-hash",
	})
	if viewerError != nil {
		testingContext.Fatalf("seed viewer user: %v", viewerError)
	}

	viewerToken, viewerTokenError := tokens.Generate(viewer.ID)
	if viewerTokenError != nil {
		testingContext.Fatalf("generate viewer token: %v", viewerTokenError)
	}

	listStatus, listBody := doJSON(testingContext, application, http.MethodGet, "/api/v1/companies", viewerToken, nil)
	if listStatus != http.StatusOK {
		testingContext.Fatalf("viewer GET /api/v1/companies expected 200, got %d: %s", listStatus, string(listBody))
	}

	createStatus, createBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/companies", viewerToken, map[string]any{
		"name": "Unauthorized Corp",
	})
	if createStatus != http.StatusForbidden {
		testingContext.Fatalf("viewer POST /api/v1/companies expected 403, got %d: %s", createStatus, string(createBody))
	}

	if !bytes.Contains(createBody, []byte("insufficient permissions")) {
		testingContext.Fatalf("expected insufficient permissions message, got: %s", string(createBody))
	}

	editor, editorError := store.CreateUser(models.User{
		Name:         "Edi Editor",
		Email:        "editor@karyaflow.io",
		Role:         models.RoleEditor,
		PasswordHash: "seeded-hash",
	})
	if editorError != nil {
		testingContext.Fatalf("seed editor user: %v", editorError)
	}

	editorToken, editorTokenError := tokens.Generate(editor.ID)
	if editorTokenError != nil {
		testingContext.Fatalf("generate editor token: %v", editorTokenError)
	}

	deleteStatus, deleteBody := doJSON(testingContext, application, http.MethodDelete, "/api/v1/companies/1", editorToken, nil)
	if deleteStatus != http.StatusForbidden {
		testingContext.Fatalf("editor DELETE /api/v1/companies/1 expected 403, got %d: %s", deleteStatus, string(deleteBody))
	}
}
