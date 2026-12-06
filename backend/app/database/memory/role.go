package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * ListRolesByCompany returns all roles belonging to companyID sorted by ID.
 */
func (store *Store) ListRolesByCompany(companyID int64) []models.Role {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	result := make([]models.Role, 0)

	for _, role := range store.roles {
		if role.CompanyID == companyID {
			result = append(result, role)
		}
	}

	sort.Slice(result, func(leftIndex, rightIndex int) bool {
		return result[leftIndex].ID < result[rightIndex].ID
	})

	return result
}

/**
 * FindRoleByID retrieves a single role by its unique identifier.
 */
func (store *Store) FindRoleByID(roleID int64) (models.Role, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	role, exists := store.roles[roleID]
	if !exists {
		return models.Role{}, repositories.ErrNotFound
	}

	return role, nil
}

/**
 * CreateRole inserts a new role record with generated ID and timestamps.
 */
func (store *Store) CreateRole(role models.Role) (models.Role, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	now := time.Now().UTC()
	role.ID = store.nextID()
	role.CreatedAt = now
	role.UpdatedAt = now
	store.roles[role.ID] = role

	if persistError := store.persistLocked(); persistError != nil {
		delete(store.roles, role.ID)

		return models.Role{}, persistError
	}

	return role, nil
}

/**
 * UpdateRole modifies an existing role while preserving company ownership.
 */
func (store *Store) UpdateRole(role models.Role) (models.Role, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.roles[role.ID]
	if !exists {
		return models.Role{}, repositories.ErrNotFound
	}

	role.CompanyID = existing.CompanyID
	role.CreatedAt = existing.CreatedAt
	role.UpdatedAt = time.Now().UTC()
	store.roles[role.ID] = role

	if persistError := store.persistLocked(); persistError != nil {
		store.roles[role.ID] = existing

		return models.Role{}, persistError
	}

	return role, nil
}

/**
 * DeleteRole removes a role by ID from the in-memory store.
 */
func (store *Store) DeleteRole(roleID int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.roles[roleID]
	if !exists {
		return repositories.ErrNotFound
	}

	delete(store.roles, roleID)

	if persistError := store.persistLocked(); persistError != nil {
		store.roles[roleID] = existing

		return persistError
	}

	return nil
}
