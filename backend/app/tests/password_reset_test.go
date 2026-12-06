package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * TestPasswordResetFlowAndReplayProtection verifies forgot-password token issuance,
 * single-use password reset, credential rotation, replay rejection, and non-enumeration.
 */
func TestPasswordResetFlowAndReplayProtection(testingContext *testing.T) {
	application, store, _ := newTestEnvironment(testingContext)
	email := "reset.user@karyaflow.dev"
	oldPassword := "OldPassword123!"
	newPassword := "NewPassword456!"

	registerUser(testingContext, application, "Reset User", email, oldPassword)

	forgotStatus, forgotBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]any{
		"email": email,
	})
	if forgotStatus != http.StatusOK {
		testingContext.Fatalf("forgot-password expected 200, got %d: %s", forgotStatus, string(forgotBody))
	}

	var forgotResponse struct {
		Data struct {
			Message          string `json:"message"`
			ResetToken       string `json:"reset_token"`
			ExpiresInMinutes int    `json:"expires_in_minutes"`
		} `json:"data"`
	}

	if decodeError := json.Unmarshal(forgotBody, &forgotResponse); decodeError != nil {
		testingContext.Fatalf("decode forgot-password response: %v", decodeError)
	}

	resetToken := forgotResponse.Data.ResetToken
	if resetToken == "" || forgotResponse.Data.ExpiresInMinutes != 15 {
		testingContext.Fatalf("unexpected forgot-password payload: %+v", forgotResponse.Data)
	}

	if _, lookupError := store.FindPasswordResetToken(context.Background(), resetToken); !errors.Is(lookupError, repositories.ErrNotFound) {
		testingContext.Fatal("raw reset token must never be stored directly as the repository key")
	}

	resetStatus, resetBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/reset-password", "", map[string]any{
		"token":    resetToken,
		"password": newPassword,
	})
	if resetStatus != http.StatusOK {
		testingContext.Fatalf("reset-password expected 200, got %d: %s", resetStatus, string(resetBody))
	}

	oldLoginStatus, _ := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": email, "password": oldPassword,
	})
	if oldLoginStatus != http.StatusUnauthorized {
		testingContext.Fatalf("login with old password expected 401, got %d", oldLoginStatus)
	}

	newLoginStatus, newLoginBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": email, "password": newPassword,
	})
	if newLoginStatus != http.StatusOK {
		testingContext.Fatalf("login with new password expected 200, got %d: %s", newLoginStatus, string(newLoginBody))
	}

	replayStatus, _ := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/reset-password", "", map[string]any{
		"token":    resetToken,
		"password": "AnotherPassword789!",
	})
	if replayStatus != http.StatusUnauthorized {
		testingContext.Fatalf("reusing consumed reset token expected 401, got %d", replayStatus)
	}

	unknownStatus, unknownBody := doJSON(testingContext, application, http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]any{
		"email": "missing.account@karyaflow.dev",
	})
	if unknownStatus != http.StatusOK {
		testingContext.Fatalf("unknown email forgot-password expected 200, got %d: %s", unknownStatus, string(unknownBody))
	}

	var unknownResponse struct {
		Data struct {
			ResetToken       string `json:"reset_token"`
			ExpiresInMinutes int    `json:"expires_in_minutes"`
		} `json:"data"`
	}

	if decodeError := json.Unmarshal(unknownBody, &unknownResponse); decodeError != nil {
		testingContext.Fatalf("decode unknown email response: %v", decodeError)
	}

	if unknownResponse.Data.ResetToken != "" || unknownResponse.Data.ExpiresInMinutes != 15 {
		testingContext.Fatalf("unknown email must not leak a reset token: %+v", unknownResponse.Data)
	}
}
