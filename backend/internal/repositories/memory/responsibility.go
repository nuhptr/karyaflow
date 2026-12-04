package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

/**
 * ListResponsibilitiesByRole returns all duties assigned to roleID sorted by ID.
 */
func (store *Store) ListResponsibilitiesByRole(roleID int64) []models.Responsibility {
	store.mu.RLock()
	defer store.mu.RUnlock()

	result := make([]models.Responsibility, 0)
	for _, resp := range store.responsibilities {
		if resp.RoleID == roleID {
			result = append(result, resp)
		}
	}
	sort.Slice(result, func(leftIdx, rightIdx int) bool {
		return result[leftIdx].ID < result[rightIdx].ID
	})
	return result
}

/**
 * FindResponsibilityByID retrieves a single responsibility by its identifier.
 */
func (store *Store) FindResponsibilityByID(respID int64) (models.Responsibility, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	resp, exists := store.responsibilities[respID]
	if !exists {
		return models.Responsibility{}, repositories.ErrNotFound
	}
	return resp, nil
}

/**
 * CreateResponsibility inserts a new responsibility record for a role.
 */
func (store *Store) CreateResponsibility(resp models.Responsibility) (models.Responsibility, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	resp.ID = store.nextID()
	resp.CreatedAt = time.Now().UTC()
	store.responsibilities[resp.ID] = resp

	if err := store.persistLocked(); err != nil {
		delete(store.responsibilities, resp.ID)
		return models.Responsibility{}, err
	}
	return resp, nil
}

/**
 * DeleteResponsibility removes a responsibility by ID from the in-memory store.
 */
func (store *Store) DeleteResponsibility(respID int64) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	existing, exists := store.responsibilities[respID]
	if !exists {
		return repositories.ErrNotFound
	}
	delete(store.responsibilities, respID)
	if err := store.persistLocked(); err != nil {
		store.responsibilities[respID] = existing
		return err
	}
	return nil
}
