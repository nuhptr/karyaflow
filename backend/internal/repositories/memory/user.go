package memory

import (
	"strings"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

/**
 * CreateUser persists a new user in memory after enforcing email uniqueness.
 */
func (store *Store) CreateUser(user models.User) (models.User, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(user.Email))
	for _, existing := range store.users {
		if existing.Email == email {
			return models.User{}, repositories.ErrConflict
		}
	}

	now := time.Now().UTC()
	user.ID = store.nextID()
	user.Email = email
	user.CreatedAt = now
	user.UpdatedAt = now
	store.users[user.ID] = user

	if err := store.persistLocked(); err != nil {
		delete(store.users, user.ID)
		return models.User{}, err
	}
	return user, nil
}

/**
 * FindUserByEmail looks up a user account by normalized email for login.
 */
func (store *Store) FindUserByEmail(email string) (models.User, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	target := strings.ToLower(strings.TrimSpace(email))
	for _, user := range store.users {
		if user.Email == target {
			return user, nil
		}
	}
	return models.User{}, repositories.ErrNotFound
}

/**
 * FindUserByID retrieves a user account by primary identifier.
 */
func (store *Store) FindUserByID(userID int64) (models.User, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	user, exists := store.users[userID]
	if !exists {
		return models.User{}, repositories.ErrNotFound
	}
	return user, nil
}
