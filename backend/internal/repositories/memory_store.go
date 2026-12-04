package repositories

import (
	"os"
	"sync"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

/** MemoryStore is a thread-safe in-memory repository fallback with optional JSON persistence. */
type MemoryStore struct {
	mu               sync.RWMutex
	filePath         string
	seq              int64
	users            map[int64]models.User
	companies        map[int64]models.Company
	teams            map[int64]models.Team
	roles            map[int64]models.Role
	responsibilities map[int64]models.Responsibility
	employees        map[int64]models.Employee
}

/** NewMemoryStore initializes a MemoryStore and restores any existing JSON snapshot. */
func NewMemoryStore(filePath string) (*MemoryStore, error) {
	store := &MemoryStore{
		filePath:         filePath,
		users:            make(map[int64]models.User),
		companies:        make(map[int64]models.Company),
		teams:            make(map[int64]models.Team),
		roles:            make(map[int64]models.Role),
		responsibilities: make(map[int64]models.Responsibility),
		employees:        make(map[int64]models.Employee),
	}
	if filePath != "" {
		if err := store.load(); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return store, nil
}

/** nextID increments and returns the next unique integer identifier. */
func (store *MemoryStore) nextID() int64 {
	store.seq++
	return store.seq
}
