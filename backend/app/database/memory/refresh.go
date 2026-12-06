package memory

import (
	"context"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

var _ repositories.RefreshTokenRepository = (*Store)(nil)

/** SaveRefreshToken stores a hashed refresh token record under its digest key. */
func (store *Store) SaveRefreshToken(requestContext context.Context, token models.RefreshToken) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if _, exists := store.refreshTokens[token.Hash]; exists {
		return repositories.ErrConflict
	}

	store.refreshTokens[token.Hash] = token

	return nil
}

/** FindRefreshToken retrieves a refresh token record by digest, pruning expired entries. */
func (store *Store) FindRefreshToken(requestContext context.Context, hash string) (models.RefreshToken, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	token, exists := store.refreshTokens[hash]
	if !exists || !time.Now().UTC().Before(token.ExpiresAt) {
		delete(store.refreshTokens, hash)

		return models.RefreshToken{}, repositories.ErrNotFound
	}

	return token, nil
}

/** MarkRefreshTokenUsed consumes an unconsumed digest atomically under the store lock. */
func (store *Store) MarkRefreshTokenUsed(requestContext context.Context, hash string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	token, exists := store.refreshTokens[hash]
	if !exists || token.Used || !time.Now().UTC().Before(token.ExpiresAt) {
		return repositories.ErrNotFound
	}

	token.Used = true
	store.refreshTokens[hash] = token

	return nil
}

/** DeleteRefreshTokenFamily removes every digest sharing the given family identifier. */
func (store *Store) DeleteRefreshTokenFamily(requestContext context.Context, familyID string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	for hash, token := range store.refreshTokens {
		if token.FamilyID == familyID {
			delete(store.refreshTokens, hash)
		}
	}

	return nil
}
