package memory

import (
	"context"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

var _ repositories.PasswordResetRepository = (*Store)(nil)

/** SavePasswordResetToken stores a hashed password reset token under its digest key. */
func (store *Store) SavePasswordResetToken(requestContext context.Context, token models.PasswordResetToken) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if _, exists := store.passwordResetTokens[token.Hash]; exists {
		return repositories.ErrConflict
	}

	store.passwordResetTokens[token.Hash] = token

	return nil
}

/** FindPasswordResetToken retrieves a password reset token by digest, pruning expired entries. */
func (store *Store) FindPasswordResetToken(requestContext context.Context, hash string) (models.PasswordResetToken, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	token, exists := store.passwordResetTokens[hash]
	if !exists || !time.Now().UTC().Before(token.ExpiresAt) {
		delete(store.passwordResetTokens, hash)

		return models.PasswordResetToken{}, repositories.ErrNotFound
	}

	return token, nil
}

/** ConsumePasswordResetToken marks an unconsumed, unexpired reset token as used atomically. */
func (store *Store) ConsumePasswordResetToken(requestContext context.Context, hash string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	token, exists := store.passwordResetTokens[hash]
	if !exists || token.Used || !time.Now().UTC().Before(token.ExpiresAt) {
		return repositories.ErrNotFound
	}

	token.Used = true
	store.passwordResetTokens[hash] = token

	return nil
}
