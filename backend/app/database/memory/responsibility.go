package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * ListResponsibilitiesByRole returns all duties assigned to roleID sorted by ID.
 */
func (store *Store) ListResponsibilitiesByRole(roleID int64) []models.Responsibility {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	result := make([]models.Responsibility, 0)

	for _, responsibility := range store.responsibilities {
		if responsibility.RoleID == roleID {
			result = append(result, responsibility)
		}
	}

	sort.Slice(result, func(leftIndex, rightIndex int) bool {
		return result[leftIndex].ID < result[rightIndex].ID
	})

	return result
}

/**
 * FindResponsibilityByID retrieves a single responsibility by its identifier.
 */
func (store *Store) FindResponsibilityByID(responsibilityID int64) (models.Responsibility, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	responsibility, exists := store.responsibilities[responsibilityID]
	if !exists {
		return models.Responsibility{}, repositories.ErrNotFound
	}

	return responsibility, nil
}

/**
 * CreateResponsibility inserts a new responsibility record for a role.
 */
func (store *Store) CreateResponsibility(responsibility models.Responsibility) (models.Responsibility, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	responsibility.ID = store.nextID()
	responsibility.CreatedAt = time.Now().UTC()
	store.responsibilities[responsibility.ID] = responsibility

	if persistError := store.persistLocked(); persistError != nil {
		delete(store.responsibilities, responsibility.ID)

		return models.Responsibility{}, persistError
	}

	return responsibility, nil
}

/**
 * DeleteResponsibility removes a responsibility by ID from the in-memory store.
 */
func (store *Store) DeleteResponsibility(responsibilityID int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.responsibilities[responsibilityID]
	if !exists {
		return repositories.ErrNotFound
	}

	delete(store.responsibilities, responsibilityID)

	if persistError := store.persistLocked(); persistError != nil {
		store.responsibilities[responsibilityID] = existing

		return persistError
	}

	return nil
}
