package repositories

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

func (s *MemoryStore) ListCompaniesByOwner(ownerID int64) []models.Company {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Company, 0)
	for _, c := range s.companies {
		if c.OwnerID == ownerID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *MemoryStore) FindCompanyByID(id int64) (models.Company, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.companies[id]
	if !ok {
		return models.Company{}, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) CreateCompany(c models.Company) (models.Company, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	c.ID = s.nextID()
	c.CreatedAt = now
	c.UpdatedAt = now
	s.companies[c.ID] = c

	if err := s.persistLocked(); err != nil {
		delete(s.companies, c.ID)
		return models.Company{}, err
	}
	return c, nil
}

func (s *MemoryStore) UpdateCompany(c models.Company) (models.Company, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.companies[c.ID]
	if !ok {
		return models.Company{}, ErrNotFound
	}
	c.OwnerID = existing.OwnerID
	c.CreatedAt = existing.CreatedAt
	c.UpdatedAt = time.Now().UTC()
	s.companies[c.ID] = c

	if err := s.persistLocked(); err != nil {
		s.companies[c.ID] = existing
		return models.Company{}, err
	}
	return c, nil
}

func (s *MemoryStore) DeleteCompany(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.companies[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.companies, id)
	if err := s.persistLocked(); err != nil {
		s.companies[id] = existing
		return err
	}
	return nil
}
