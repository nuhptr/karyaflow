package memory

import (
	"context"
	"sync"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * TokenDenylistStore is the thread-safe in-memory fallback for revoked access
 * token digests when MongoDB is not configured.
 */
type TokenDenylistStore struct {
	mu      sync.RWMutex
	entries map[string]time.Time
}

/** NewTokenDenylistStore creates an empty in-memory revoked token store. */
func NewTokenDenylistStore() *TokenDenylistStore {
	return &TokenDenylistStore{entries: make(map[string]time.Time)}
}

var _ security.TokenDenylist = (*TokenDenylistStore)(nil)

/** Revoke records the token digest until expiry and prunes already expired entries. */
func (denylist *TokenDenylistStore) Revoke(ctx context.Context, token string, expiresAt time.Time) error {
	denylist.mu.Lock()
	defer denylist.mu.Unlock()

	now := time.Now().UTC()
	for entry, expiry := range denylist.entries {
		if !now.Before(expiry) {
			delete(denylist.entries, entry)
		}
	}
	denylist.entries[security.HashToken(token)] = expiresAt
	return nil
}

/** IsRevoked checks the token digest and discards an expired entry on read. */
func (denylist *TokenDenylistStore) IsRevoked(ctx context.Context, token string) (bool, error) {
	denylist.mu.Lock()
	defer denylist.mu.Unlock()

	hash := security.HashToken(token)
	expiry, found := denylist.entries[hash]
	if !found {
		return false, nil
	}
	if !time.Now().UTC().Before(expiry) {
		delete(denylist.entries, hash)
		return false, nil
	}
	return true, nil
}
