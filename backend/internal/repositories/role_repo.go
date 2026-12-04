package repositories

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

func (s *MemoryStore) ListRolesByCompany(companyID int64) []models.Role {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Role, 0)
	for _, r := range s.roles {
		if r.CompanyID == companyID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *MemoryStore) FindRoleByID(id int64) (models.Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.roles[id]
	if !ok {
		return models.Role{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) CreateRole(r models.Role) (models.Role, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	r.ID = s.nextID()
	r.CreatedAt = now
	r.UpdatedAt = now
	s.roles[r.ID] = r

	if err := s.persistLocked(); err != nil {
		delete(s.roles, r.ID)
		return models.Role{}, err
	}
	return r, nil
}

func (s *MemoryStore) UpdateRole(r models.Role) (models.Role, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.roles[r.ID]
	if !ok {
		return models.Role{}, ErrNotFound
	}
	r.CompanyID = existing.CompanyID
	r.CreatedAt = existing.CreatedAt
	r.UpdatedAt = time.Now().UTC()
	s.roles[r.ID] = r

	if err := s.persistLocked(); err != nil {
		s.roles[r.ID] = existing
		return models.Role{}, err
	}
	return r, nil
}

func (s *MemoryStore) DeleteRole(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.roles[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.roles, id)
	if err := s.persistLocked(); err != nil {
		s.roles[id] = existing
		return err
	}
	return nil
}
