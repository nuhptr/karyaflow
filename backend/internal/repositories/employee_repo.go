package repositories

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

func (s *MemoryStore) ListEmployeesByCompany(companyID int64) []models.Employee {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Employee, 0)
	for _, e := range s.employees {
		if e.CompanyID == companyID {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *MemoryStore) FindEmployeeByID(id int64) (models.Employee, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, ok := s.employees[id]
	if !ok {
		return models.Employee{}, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) CreateEmployee(e models.Employee) (models.Employee, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	e.ID = s.nextID()
	e.CreatedAt = now
	e.UpdatedAt = now
	s.employees[e.ID] = e

	if err := s.persistLocked(); err != nil {
		delete(s.employees, e.ID)
		return models.Employee{}, err
	}
	return e, nil
}

func (s *MemoryStore) UpdateEmployee(e models.Employee) (models.Employee, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.employees[e.ID]
	if !ok {
		return models.Employee{}, ErrNotFound
	}
	e.CompanyID = existing.CompanyID
	e.CreatedAt = existing.CreatedAt
	e.UpdatedAt = time.Now().UTC()
	s.employees[e.ID] = e

	if err := s.persistLocked(); err != nil {
		s.employees[e.ID] = existing
		return models.Employee{}, err
	}
	return e, nil
}

func (s *MemoryStore) DeleteEmployee(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.employees[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.employees, id)
	if err := s.persistLocked(); err != nil {
		s.employees[id] = existing
		return err
	}
	return nil
}
