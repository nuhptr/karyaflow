package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

/**
 * ListCompaniesByOwner returns all companies owned by ownerID sorted by ID.
 */
func (store *Store) ListCompaniesByOwner(ownerID int64) []models.Company {
	store.mu.RLock()
	defer store.mu.RUnlock()

	result := make([]models.Company, 0)
	for _, company := range store.companies {
		if company.OwnerID == ownerID {
			result = append(result, company)
		}
	}
	sort.Slice(result, func(leftIdx, rightIdx int) bool {
		return result[leftIdx].ID < result[rightIdx].ID
	})
	return result
}

/**
 * FindCompanyByID retrieves a single company by its unique identifier.
 */
func (store *Store) FindCompanyByID(companyID int64) (models.Company, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	company, exists := store.companies[companyID]
	if !exists {
		return models.Company{}, repositories.ErrNotFound
	}
	return company, nil
}

/**
 * CreateCompany inserts a new company record with generated ID and timestamps.
 */
func (store *Store) CreateCompany(company models.Company) (models.Company, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	now := time.Now().UTC()
	company.ID = store.nextID()
	company.CreatedAt = now
	company.UpdatedAt = now
	store.companies[company.ID] = company

	if err := store.persistLocked(); err != nil {
		delete(store.companies, company.ID)
		return models.Company{}, err
	}
	return company, nil
}

/**
 * UpdateCompany modifies an existing company while preserving immutable metadata.
 */
func (store *Store) UpdateCompany(company models.Company) (models.Company, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	existing, exists := store.companies[company.ID]
	if !exists {
		return models.Company{}, repositories.ErrNotFound
	}
	company.OwnerID = existing.OwnerID
	company.CreatedAt = existing.CreatedAt
	company.UpdatedAt = time.Now().UTC()
	store.companies[company.ID] = company

	if err := store.persistLocked(); err != nil {
		store.companies[company.ID] = existing
		return models.Company{}, err
	}
	return company, nil
}

/**
 * DeleteCompany removes a company by ID from the in-memory store.
 */
func (store *Store) DeleteCompany(companyID int64) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	existing, exists := store.companies[companyID]
	if !exists {
		return repositories.ErrNotFound
	}
	delete(store.companies, companyID)
	if err := store.persistLocked(); err != nil {
		store.companies[companyID] = existing
		return err
	}
	return nil
}
