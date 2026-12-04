package repositories

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

func (s *MemoryStore) ListTeamsByCompany(companyID int64) []models.Team {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Team, 0)
	for _, t := range s.teams {
		if t.CompanyID == companyID {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *MemoryStore) FindTeamByID(id int64) (models.Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.teams[id]
	if !ok {
		return models.Team{}, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) CreateTeam(t models.Team) (models.Team, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	t.ID = s.nextID()
	t.CreatedAt = now
	t.UpdatedAt = now
	s.teams[t.ID] = t

	if err := s.persistLocked(); err != nil {
		delete(s.teams, t.ID)
		return models.Team{}, err
	}
	return t, nil
}

func (s *MemoryStore) UpdateTeam(t models.Team) (models.Team, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.teams[t.ID]
	if !ok {
		return models.Team{}, ErrNotFound
	}
	t.CompanyID = existing.CompanyID
	t.CreatedAt = existing.CreatedAt
	t.UpdatedAt = time.Now().UTC()
	s.teams[t.ID] = t

	if err := s.persistLocked(); err != nil {
		s.teams[t.ID] = existing
		return models.Team{}, err
	}
	return t, nil
}

func (s *MemoryStore) DeleteTeam(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.teams[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.teams, id)
	if err := s.persistLocked(); err != nil {
		s.teams[id] = existing
		return err
	}
	return nil
}
