package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

/**
 * TokenDenylist persists revoked access token digests so logout survives a
 * process restart when backed by MongoDB (DIP/ISP).
 */
type TokenDenylist interface {
	Revoke(ctx context.Context, token string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, token string) (bool, error)
}

/**
 * HashToken returns the SHA-256 hex digest used as the storage key for an
 * opaque token, ensuring no raw token is written to the denylist or refresh
 * token store.
 */
func HashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

/**
 * memoryDenylist is the in-process TokenDenylist used by the two-argument
 * JWTService constructor and by tests that run without a database.
 */
type memoryDenylist struct {
	mu      sync.RWMutex
	entries map[string]time.Time
}

/** newMemoryDenylist creates an empty in-process revoked token store. */
func newMemoryDenylist() *memoryDenylist {
	return &memoryDenylist{entries: make(map[string]time.Time)}
}

/** Revoke records the token digest until its expiry and prunes stale entries. */
func (denylist *memoryDenylist) Revoke(ctx context.Context, token string, expiresAt time.Time) error {
	denylist.mu.Lock()
	defer denylist.mu.Unlock()

	now := time.Now().UTC()
	for entry, expiry := range denylist.entries {
		if !now.Before(expiry) {
			delete(denylist.entries, entry)
		}
	}
	denylist.entries[HashToken(token)] = expiresAt
	return nil
}

/** IsRevoked reports whether the token digest is currently denylisted. */
func (denylist *memoryDenylist) IsRevoked(ctx context.Context, token string) (bool, error) {
	denylist.mu.Lock()
	defer denylist.mu.Unlock()

	expiry, found := denylist.entries[HashToken(token)]
	if !found {
		return false, nil
	}
	if !time.Now().UTC().Before(expiry) {
		delete(denylist.entries, HashToken(token))
		return false, nil
	}
	return true, nil
}
