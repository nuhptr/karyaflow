package repositories

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/nuhptr/karyaflow/backend/internal/models"
)

type storedUser struct {
	models.User
	PasswordHash string `json:"password_hash"`
}

type storeSnapshot struct {
	Seq              int64                           `json:"seq"`
	Users            map[int64]storedUser            `json:"users"`
	Companies        map[int64]models.Company        `json:"companies"`
	Teams            map[int64]models.Team           `json:"teams"`
	Roles            map[int64]models.Role           `json:"roles"`
	Responsibilities map[int64]models.Responsibility `json:"responsibilities"`
	Employees        map[int64]models.Employee       `json:"employees"`
}

// MemoryStore is a thread-safe in-memory repository with optional JSON file persistence.
type MemoryStore struct {
	mu               sync.RWMutex
	filePath         string
	seq              int64
	users            map[int64]models.User
	companies        map[int64]models.Company
	teams            map[int64]models.Team
	roles            map[int64]models.Role
	responsibilities map[int64]models.Responsibility
	employees        map[int64]models.Employee
}

// NewMemoryStore initializes a MemoryStore and loads existing state if filePath is set.
func NewMemoryStore(filePath string) (*MemoryStore, error) {
	s := &MemoryStore{
		filePath:         filePath,
		users:            make(map[int64]models.User),
		companies:        make(map[int64]models.Company),
		teams:            make(map[int64]models.Team),
		roles:            make(map[int64]models.Role),
		responsibilities: make(map[int64]models.Responsibility),
		employees:        make(map[int64]models.Employee),
	}
	if filePath != "" {
		if err := s.load(); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return s, nil
}

func (s *MemoryStore) nextID() int64 {
	s.seq++
	return s.seq
}

func (s *MemoryStore) load() error {
	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	var snap storeSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	s.seq = snap.Seq
	for id, su := range snap.Users {
		u := su.User
		u.PasswordHash = su.PasswordHash
		s.users[id] = u
	}
	copyMap(snap.Companies, s.companies)
	copyMap(snap.Teams, s.teams)
	copyMap(snap.Roles, s.roles)
	copyMap(snap.Responsibilities, s.responsibilities)
	copyMap(snap.Employees, s.employees)
	return nil
}

func copyMap[K comparable, V any](src, dst map[K]V) {
	for k, v := range src {
		dst[k] = v
	}
}

// persistLocked writes the current store state atomically; caller must hold s.mu.
func (s *MemoryStore) persistLocked() error {
	if s.filePath == "" {
		return nil
	}
	users := make(map[int64]storedUser, len(s.users))
	for id, u := range s.users {
		users[id] = storedUser{User: u, PasswordHash: u.PasswordHash}
	}
	data, err := json.MarshalIndent(storeSnapshot{
		Seq: s.seq, Users: users, Companies: s.companies,
		Teams: s.teams, Roles: s.roles,
		Responsibilities: s.responsibilities, Employees: s.employees,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o750); err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}
