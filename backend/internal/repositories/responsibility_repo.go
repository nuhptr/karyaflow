package repositories

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

func (s *MemoryStore) ListResponsibilitiesByRole(roleID int64) []models.Responsibility {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Responsibility, 0)
	for _, r := range s.responsibilities {
		if r.RoleID == roleID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *MemoryStore) FindResponsibilityByID(id int64) (models.Responsibility, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.responsibilities[id]
	if !ok {
		return models.Responsibility{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) CreateResponsibility(r models.Responsibility) (models.Responsibility, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r.ID = s.nextID()
	r.CreatedAt = time.Now().UTC()
	s.responsibilities[r.ID] = r

	if err := s.persistLocked(); err != nil {
		delete(s.responsibilities, r.ID)
		return models.Responsibility{}, err
	}
	return r, nil
}

func (s *MemoryStore) DeleteResponsibility(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.responsibilities[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.responsibilities, id)
	if err := s.persistLocked(); err != nil {
		s.responsibilities[id] = existing
		return err
	}
	return nil
}
