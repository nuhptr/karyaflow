package security_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/repositories/memory"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * TestRefreshServiceIssueRotateAndReuseDetection verifies that rotation
 * consumes the old token and that reuse revokes the whole token family.
 */
func TestRefreshServiceIssueRotateAndReuseDetection(testCtx *testing.T) {
	store, err := memory.NewStore("")
	if err != nil {
		testCtx.Fatalf("store init: %v", err)
	}
	ctx := context.Background()
	svc := security.NewRefreshService(store, 7*24*time.Hour)

	firstToken, err := svc.Issue(ctx, 42)
	if err != nil || firstToken == "" {
		testCtx.Fatalf("issue failed: %v", err)
	}
	if _, err := store.FindRefreshToken(ctx, firstToken); !errors.Is(err, repositories.ErrNotFound) {
		testCtx.Fatal("raw refresh token must never be used as the storage key")
	}

	userID, secondToken, err := svc.Rotate(ctx, firstToken)
	if err != nil || userID != 42 || secondToken == "" || secondToken == firstToken {
		testCtx.Fatalf("rotate failed: user=%d err=%v", userID, err)
	}
	if _, _, err := svc.Rotate(ctx, firstToken); !errors.Is(err, security.ErrInvalidRefreshToken) {
		testCtx.Fatalf("expected reuse to be rejected, got %v", err)
	}
	if _, _, err := svc.Rotate(ctx, secondToken); !errors.Is(err, security.ErrInvalidRefreshToken) {
		testCtx.Fatalf("expected rotated family to be revoked, got %v", err)
	}
}

/**
 * TestRefreshServiceExpiryAndFamilyRevocation verifies expired token rejection
 * and explicit family revocation on logout.
 */
func TestRefreshServiceExpiryAndFamilyRevocation(testCtx *testing.T) {
	store, err := memory.NewStore("")
	if err != nil {
		testCtx.Fatalf("store init: %v", err)
	}
	ctx := context.Background()

	expiredSvc := security.NewRefreshService(store, -time.Second)
	expiredToken, err := expiredSvc.Issue(ctx, 7)
	if err != nil {
		testCtx.Fatalf("issue failed: %v", err)
	}
	if _, _, err := expiredSvc.Rotate(ctx, expiredToken); !errors.Is(err, security.ErrInvalidRefreshToken) {
		testCtx.Fatalf("expected expired refresh token to be rejected, got %v", err)
	}

	svc := security.NewRefreshService(store, time.Hour)
	activeToken, err := svc.Issue(ctx, 9)
	if err != nil {
		testCtx.Fatalf("issue failed: %v", err)
	}
	svc.RevokeFamily(ctx, activeToken)
	if _, _, err := svc.Rotate(ctx, activeToken); !errors.Is(err, security.ErrInvalidRefreshToken) {
		testCtx.Fatalf("expected revoked family to be rejected, got %v", err)
	}
}
