package memory

import (
	"os"
	"sync"

	"github.com/nuhptr/karyaflow/backend/app/models"
)

/**
 * Store is a thread-safe in-memory repository fallback with optional JSON persistence.
 */
type Store struct {
	mutex               sync.RWMutex
	filePath            string
	sequence            int64
	users               map[int64]models.User
	companies           map[int64]models.Company
	teams               map[int64]models.Team
	roles               map[int64]models.Role
	responsibilities    map[int64]models.Responsibility
	employees           map[int64]models.Employee
	refreshTokens       map[string]models.RefreshToken
	passwordResetTokens map[string]models.PasswordResetToken
}

/**
 * NewStore initializes an in-memory Store and restores any existing JSON snapshot.
 */
func NewStore(filePath string) (*Store, error) {
	store := &Store{
		filePath:            filePath,
		users:               make(map[int64]models.User),
		companies:           make(map[int64]models.Company),
		teams:               make(map[int64]models.Team),
		roles:               make(map[int64]models.Role),
		responsibilities:    make(map[int64]models.Responsibility),
		employees:           make(map[int64]models.Employee),
		refreshTokens:       make(map[string]models.RefreshToken),
		passwordResetTokens: make(map[string]models.PasswordResetToken),
	}

	if filePath != "" {
		if loadError := store.load(); loadError != nil && !os.IsNotExist(loadError) {
			return nil, loadError
		}
	}

	return store, nil
}

/**
 * nextID increments and returns the next unique integer identifier.
 */
func (store *Store) nextID() int64 {
	store.sequence++

	return store.sequence
}
