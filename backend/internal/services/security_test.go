package services_test

import (
	"strings"
	"testing"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/services"
)

func TestPBKDF2Hasher(t *testing.T) {
	hasher := services.NewPBKDF2Hasher()

	h1, err := hasher.Hash("StrongPass123!")
	if err != nil {
		t.Fatalf("unexpected hash error: %v", err)
	}
	h2, err := hasher.Hash("StrongPass123!")
	if err != nil {
		t.Fatalf("unexpected second hash error: %v", err)
	}
	if h1 == h2 {
		t.Fatal("expected distinct salts to produce distinct hashes")
	}
	if !hasher.Verify("StrongPass123!", h1) {
		t.Fatal("expected valid password to verify")
	}
	if hasher.Verify("WrongPass123!", h1) {
		t.Fatal("expected invalid password to fail verification")
	}
	if hasher.Verify("StrongPass123!", "malformed$hash") {
		t.Fatal("expected malformed hash to fail verification")
	}
}

func TestJWTServiceSignVerifyTamperAndRevoke(t *testing.T) {
	jwt := services.NewJWTService("super-secret-test-key", time.Hour)

	tok, err := jwt.Generate(42)
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	uid, err := jwt.Verify(tok)
	if err != nil || uid != 42 {
		t.Fatalf("expected user 42, got %d (err=%v)", uid, err)
	}

	parts := strings.Split(tok, ".")
	tampered := parts[0] + "." + parts[1] + ".invalidsig"
	if _, err := jwt.Verify(tampered); err == nil {
		t.Fatal("expected tampered token to be rejected")
	}

	other := services.NewJWTService("different-secret", time.Hour)
	if _, err := other.Verify(tok); err == nil {
		t.Fatal("expected token signed with different secret to be rejected")
	}

	jwt.Revoke(tok)
	if _, err := jwt.Verify(tok); err == nil {
		t.Fatal("expected revoked token to be rejected")
	}
}

func TestJWTServiceExpiration(t *testing.T) {
	jwt := services.NewJWTService("exp-secret", -time.Second)
	tok, err := jwt.Generate(7)
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	if _, err := jwt.Verify(tok); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}
