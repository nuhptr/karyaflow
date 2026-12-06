package memory

import (
	"sort"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/**
 * ListTeamsByCompany returns all teams belonging to companyID sorted by ID.
 */
func (store *Store) ListTeamsByCompany(companyID int64) []models.Team {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	result := make([]models.Team, 0)

	for _, team := range store.teams {
		if team.CompanyID == companyID {
			result = append(result, team)
		}
	}

	sort.Slice(result, func(leftIndex, rightIndex int) bool {
		return result[leftIndex].ID < result[rightIndex].ID
	})

	return result
}

/**
 * FindTeamByID retrieves a single team by its unique identifier.
 */
func (store *Store) FindTeamByID(teamID int64) (models.Team, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	team, exists := store.teams[teamID]
	if !exists {
		return models.Team{}, repositories.ErrNotFound
	}

	return team, nil
}

/**
 * CreateTeam inserts a new team record with generated ID and timestamps.
 */
func (store *Store) CreateTeam(team models.Team) (models.Team, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	now := time.Now().UTC()
	team.ID = store.nextID()
	team.CreatedAt = now
	team.UpdatedAt = now
	store.teams[team.ID] = team

	if persistError := store.persistLocked(); persistError != nil {
		delete(store.teams, team.ID)

		return models.Team{}, persistError
	}

	return team, nil
}

/**
 * UpdateTeam modifies an existing team while preserving company ownership.
 */
func (store *Store) UpdateTeam(team models.Team) (models.Team, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.teams[team.ID]
	if !exists {
		return models.Team{}, repositories.ErrNotFound
	}

	team.CompanyID = existing.CompanyID
	team.CreatedAt = existing.CreatedAt
	team.UpdatedAt = time.Now().UTC()
	store.teams[team.ID] = team

	if persistError := store.persistLocked(); persistError != nil {
		store.teams[team.ID] = existing

		return models.Team{}, persistError
	}

	return team, nil
}

/**
 * DeleteTeam removes a team by ID from the in-memory store.
 */
func (store *Store) DeleteTeam(teamID int64) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	existing, exists := store.teams[teamID]
	if !exists {
		return repositories.ErrNotFound
	}

	delete(store.teams, teamID)

	if persistError := store.persistLocked(); persistError != nil {
		store.teams[teamID] = existing

		return persistError
	}

	return nil
}
