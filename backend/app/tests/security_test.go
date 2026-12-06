package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * TestPBKDF2Hasher verifies salted hashing, constant-time validation, and
 * rejection of wrong passwords or malformed hash strings.
 */
func TestPBKDF2Hasher(testingContext *testing.T) {
	hasher := security.NewPBKDF2Hasher()

	firstHash, firstHashError := hasher.Hash("StrongPass123!")
	if firstHashError != nil {
		testingContext.Fatalf("unexpected hash error: %v", firstHashError)
	}

	secondHash, secondHashError := hasher.Hash("StrongPass123!")
	if secondHashError != nil {
		testingContext.Fatalf("unexpected second hash error: %v", secondHashError)
	}

	if firstHash == secondHash {
		testingContext.Fatal("expected distinct salts to produce distinct hashes")
	}

	if !hasher.Verify("StrongPass123!", firstHash) {
		testingContext.Fatal("expected valid password to verify")
	}

	if hasher.Verify("WrongPass123!", firstHash) {
		testingContext.Fatal("expected invalid password to fail verification")
	}

	if hasher.Verify("StrongPass123!", "malformed$hash") {
		testingContext.Fatal("expected malformed hash to fail verification")
	}
}

/**
 * TestJWTServiceSignVerifyTamperAndRevoke verifies HS256 token issuance,
 * tampering rejection, cross-secret rejection, and logout revocation.
 */
func TestJWTServiceSignVerifyTamperAndRevoke(testingContext *testing.T) {
	jwtService := security.NewJWTService("super-secret-test-key", time.Hour)

	token, generateError := jwtService.Generate(42)
	if generateError != nil {
		testingContext.Fatalf("generate failed: %v", generateError)
	}

	userID, verifyError := jwtService.Verify(token)
	if verifyError != nil || userID != 42 {
		testingContext.Fatalf("expected user 42, got %d (error=%v)", userID, verifyError)
	}

	parts := strings.Split(token, ".")
	tampered := parts[0] + "." + parts[1] + ".invalidsig"

	if _, tamperError := jwtService.Verify(tampered); tamperError == nil {
		testingContext.Fatal("expected tampered token to be rejected")
	}

	otherService := security.NewJWTService("different-secret", time.Hour)

	if _, otherVerifyError := otherService.Verify(token); otherVerifyError == nil {
		testingContext.Fatal("expected token signed with different secret to be rejected")
	}

	jwtService.Revoke(token)

	if _, revokedError := jwtService.Verify(token); revokedError == nil {
		testingContext.Fatal("expected revoked token to be rejected")
	}
}

/**
 * TestJWTServiceExpiration verifies that expired JWT tokens are rejected.
 */
func TestJWTServiceExpiration(testingContext *testing.T) {
	jwtService := security.NewJWTService("exp-secret", -time.Second)
	token, generateError := jwtService.Generate(7)
	if generateError != nil {
		testingContext.Fatalf("generate failed: %v", generateError)
	}

	if _, verifyError := jwtService.Verify(token); verifyError == nil {
		testingContext.Fatal("expected expired token to be rejected")
	}
}
