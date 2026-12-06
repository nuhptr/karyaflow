package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * ListEmployeesByCompany returns all employees in companyID sorted by ID.
 */
func (store *Store) ListEmployeesByCompany(companyID int64) []models.Employee {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	result := make([]models.Employee, 0)

	for _, employee := range store.employees {
		if employee.CompanyID == companyID {
			result = append(result, employee)
		}
	}

	sort.Slice(result, func(leftIndex, rightIndex int) bool {
		return result[leftIndex].ID < result[rightIndex].ID
	})

	return result
}

/**
 * FindEmployeeByID retrieves a single employee by primary identifier.
 */
func (store *Store) FindEmployeeByID(employeeID int64) (models.Employee, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	employee, exists := store.employees[employeeID]
	if !exists {
		return models.Employee{}, repositories.ErrNotFound
	}

	return employee, nil
}

/**
 * CreateEmployee inserts a new employee record with generated ID and timestamps.
 */
func (store *Store) CreateEmployee(employee models.Employee) (models.Employee, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	now := time.Now().UTC()
	employee.ID = store.nextID()
	employee.CreatedAt = now
	employee.UpdatedAt = now
	store.employees[employee.ID] = employee

	if persistError := store.persistLocked(); persistError != nil {
		delete(store.employees, employee.ID)

		return models.Employee{}, persistError
	}

	return employee, nil
}

/**
 * UpdateEmployee modifies an existing employee while preserving company ownership.
 */
func (store *Store) UpdateEmployee(employee models.Employee) (models.Employee, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.employees[employee.ID]
	if !exists {
		return models.Employee{}, repositories.ErrNotFound
	}

	employee.CompanyID = existing.CompanyID
	employee.CreatedAt = existing.CreatedAt
	employee.UpdatedAt = time.Now().UTC()
	store.employees[employee.ID] = employee

	if persistError := store.persistLocked(); persistError != nil {
		store.employees[employee.ID] = existing

		return models.Employee{}, persistError
	}

	return employee, nil
}

/**
 * DeleteEmployee removes an employee by ID from the in-memory store.
 */
func (store *Store) DeleteEmployee(employeeID int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.employees[employeeID]
	if !exists {
		return repositories.ErrNotFound
	}

	delete(store.employees, employeeID)

	if persistError := store.persistLocked(); persistError != nil {
		store.employees[employeeID] = existing

		return persistError
	}

	return nil
}
