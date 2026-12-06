package tests

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/database/memory"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * TestRefreshServiceIssueRotateAndReuseDetection verifies that rotation
 * consumes the old token and that reuse revokes the whole token family.
 */
func TestRefreshServiceIssueRotateAndReuseDetection(testingContext *testing.T) {
	store, storeError := memory.NewStore("")
	if storeError != nil {
		testingContext.Fatalf("store init: %v", storeError)
	}

	requestContext := context.Background()
	service := security.NewRefreshService(store, 7*24*time.Hour)

	firstToken, issueError := service.Issue(requestContext, 42)
	if issueError != nil || firstToken == "" {
		testingContext.Fatalf("issue failed: %v", issueError)
	}

	if _, lookupError := store.FindRefreshToken(requestContext, firstToken); !errors.Is(lookupError, repositories.ErrNotFound) {
		testingContext.Fatal("raw refresh token must never be used as the storage key")
	}

	userID, secondToken, rotateError := service.Rotate(requestContext, firstToken)
	if rotateError != nil || userID != 42 || secondToken == "" || secondToken == firstToken {
		testingContext.Fatalf("rotate failed: user=%d error=%v", userID, rotateError)
	}

	if _, _, reuseError := service.Rotate(requestContext, firstToken); !errors.Is(reuseError, security.ErrInvalidRefreshToken) {
		testingContext.Fatalf("expected reuse to be rejected, got %v", reuseError)
	}

	if _, _, revokedError := service.Rotate(requestContext, secondToken); !errors.Is(revokedError, security.ErrInvalidRefreshToken) {
		testingContext.Fatalf("expected rotated family to be revoked, got %v", revokedError)
	}
}

/**
 * TestRefreshServiceExpiryAndFamilyRevocation verifies expired token rejection
 * and explicit family revocation on logout.
 */
func TestRefreshServiceExpiryAndFamilyRevocation(testingContext *testing.T) {
	store, storeError := memory.NewStore("")
	if storeError != nil {
		testingContext.Fatalf("store init: %v", storeError)
	}

	requestContext := context.Background()

	expiredService := security.NewRefreshService(store, -time.Second)
	expiredToken, issueError := expiredService.Issue(requestContext, 7)
	if issueError != nil {
		testingContext.Fatalf("issue failed: %v", issueError)
	}

	if _, _, rotateError := expiredService.Rotate(requestContext, expiredToken); !errors.Is(rotateError, security.ErrInvalidRefreshToken) {
		testingContext.Fatalf("expected expired refresh token to be rejected, got %v", rotateError)
	}

	service := security.NewRefreshService(store, time.Hour)
	activeToken, activeIssueError := service.Issue(requestContext, 9)
	if activeIssueError != nil {
		testingContext.Fatalf("issue failed: %v", activeIssueError)
	}

	service.RevokeFamily(requestContext, activeToken)

	if _, _, revokedError := service.Rotate(requestContext, activeToken); !errors.Is(revokedError, security.ErrInvalidRefreshToken) {
		testingContext.Fatalf("expected revoked family to be rejected, got %v", revokedError)
	}
}
