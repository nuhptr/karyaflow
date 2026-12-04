package security_test

import (
	"strings"
	"testing"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/services/security"
)

/**
 * TestPBKDF2Hasher verifies salted hashing, constant-time validation, and
 * rejection of wrong passwords or malformed hash strings.
 */
func TestPBKDF2Hasher(testCtx *testing.T) {
	hasher := security.NewPBKDF2Hasher()

	firstHash, err := hasher.Hash("StrongPass123!")
	if err != nil {
		testCtx.Fatalf("unexpected hash error: %v", err)
	}
	secondHash, err := hasher.Hash("StrongPass123!")
	if err != nil {
		testCtx.Fatalf("unexpected second hash error: %v", err)
	}
	if firstHash == secondHash {
		testCtx.Fatal("expected distinct salts to produce distinct hashes")
	}
	if !hasher.Verify("StrongPass123!", firstHash) {
		testCtx.Fatal("expected valid password to verify")
	}
	if hasher.Verify("WrongPass123!", firstHash) {
		testCtx.Fatal("expected invalid password to fail verification")
	}
	if hasher.Verify("StrongPass123!", "malformed$hash") {
		testCtx.Fatal("expected malformed hash to fail verification")
	}
}

/**
 * TestJWTServiceSignVerifyTamperAndRevoke verifies HS256 token issuance,
 * tampering rejection, cross-secret rejection, and logout revocation.
 */
func TestJWTServiceSignVerifyTamperAndRevoke(testCtx *testing.T) {
	jwtSvc := security.NewJWTService("super-secret-test-key", time.Hour)

	token, err := jwtSvc.Generate(42)
	if err != nil {
		testCtx.Fatalf("generate failed: %v", err)
	}
	userID, err := jwtSvc.Verify(token)
	if err != nil || userID != 42 {
		testCtx.Fatalf("expected user 42, got %d (err=%v)", userID, err)
	}

	parts := strings.Split(token, ".")
	tampered := parts[0] + "." + parts[1] + ".invalidsig"
	if _, err := jwtSvc.Verify(tampered); err == nil {
		testCtx.Fatal("expected tampered token to be rejected")
	}

	otherSvc := security.NewJWTService("different-secret", time.Hour)
	if _, err := otherSvc.Verify(token); err == nil {
		testCtx.Fatal("expected token signed with different secret to be rejected")
	}

	jwtSvc.Revoke(token)
	if _, err := jwtSvc.Verify(token); err == nil {
		testCtx.Fatal("expected revoked token to be rejected")
	}
}

/**
 * TestJWTServiceExpiration verifies that expired JWT tokens are rejected.
 */
func TestJWTServiceExpiration(testCtx *testing.T) {
	jwtSvc := security.NewJWTService("exp-secret", -time.Second)
	token, err := jwtSvc.Generate(7)
	if err != nil {
		testCtx.Fatalf("generate failed: %v", err)
	}
	if _, err := jwtSvc.Verify(token); err == nil {
		testCtx.Fatal("expected expired token to be rejected")
	}
}
