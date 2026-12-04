package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

/**
 * ListEmployeesByCompany returns all employees in companyID sorted by ID.
 */
func (store *Store) ListEmployeesByCompany(companyID int64) []models.Employee {
	store.mu.RLock()
	defer store.mu.RUnlock()

	result := make([]models.Employee, 0)
	for _, employee := range store.employees {
		if employee.CompanyID == companyID {
			result = append(result, employee)
		}
	}
	sort.Slice(result, func(leftIdx, rightIdx int) bool {
		return result[leftIdx].ID < result[rightIdx].ID
	})
	return result
}

/**
 * FindEmployeeByID retrieves a single employee by primary identifier.
 */
func (store *Store) FindEmployeeByID(empID int64) (models.Employee, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	employee, exists := store.employees[empID]
	if !exists {
		return models.Employee{}, repositories.ErrNotFound
	}
	return employee, nil
}

/**
 * CreateEmployee inserts a new employee record with generated ID and timestamps.
 */
func (store *Store) CreateEmployee(employee models.Employee) (models.Employee, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	now := time.Now().UTC()
	employee.ID = store.nextID()
	employee.CreatedAt = now
	employee.UpdatedAt = now
	store.employees[employee.ID] = employee

	if err := store.persistLocked(); err != nil {
		delete(store.employees, employee.ID)
		return models.Employee{}, err
	}
	return employee, nil
}

/**
 * UpdateEmployee modifies an existing employee while preserving company ownership.
 */
func (store *Store) UpdateEmployee(employee models.Employee) (models.Employee, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	existing, exists := store.employees[employee.ID]
	if !exists {
		return models.Employee{}, repositories.ErrNotFound
	}
	employee.CompanyID = existing.CompanyID
	employee.CreatedAt = existing.CreatedAt
	employee.UpdatedAt = time.Now().UTC()
	store.employees[employee.ID] = employee

	if err := store.persistLocked(); err != nil {
		store.employees[employee.ID] = existing
		return models.Employee{}, err
	}
	return employee, nil
}

/**
 * DeleteEmployee removes an employee by ID from the in-memory store.
 */
func (store *Store) DeleteEmployee(empID int64) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	existing, exists := store.employees[empID]
	if !exists {
		return repositories.ErrNotFound
	}
	delete(store.employees, empID)
	if err := store.persistLocked(); err != nil {
		store.employees[empID] = existing
		return err
	}
	return nil
}
