package memory

import (
	"strings"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * CreateUser persists a new user in memory after enforcing email uniqueness.
 */
func (store *Store) CreateUser(user models.User) (models.User, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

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

	if persistError := store.persistLocked(); persistError != nil {
		delete(store.users, user.ID)

		return models.User{}, persistError
	}

	return user, nil
}

/**
 * FindUserByEmail looks up a user account by normalized email for login.
 */
func (store *Store) FindUserByEmail(email string) (models.User, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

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
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	user, exists := store.users[userID]
	if !exists {
		return models.User{}, repositories.ErrNotFound
	}

	return user, nil
}

/**
 * UpdateUserPassword replaces a user's stored password hash in memory and persists the snapshot.
 */
func (store *Store) UpdateUserPassword(userID int64, passwordHash string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	user, exists := store.users[userID]
	if !exists {
		return repositories.ErrNotFound
	}

	previous := user
	user.PasswordHash = passwordHash
	user.UpdatedAt = time.Now().UTC()
	store.users[userID] = user

	if persistError := store.persistLocked(); persistError != nil {
		store.users[userID] = previous

		return persistError
	}

	return nil
}
