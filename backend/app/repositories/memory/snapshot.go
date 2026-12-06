package memory

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"

	"github.com/nuhptr/karyaflow/backend/app/models"
)

/** storedUser wraps models.User to serialize PasswordHash into disk snapshots. */
type storedUser struct {
	models.User
	PasswordHash string `json:"password_hash"`
}

/** storeSnapshot represents the complete serializable state of the memory Store. */
type storeSnapshot struct {
	Seq              int64                           `json:"seq"`
	Users            map[int64]storedUser            `json:"users"`
	Companies        map[int64]models.Company        `json:"companies"`
	Teams            map[int64]models.Team           `json:"teams"`
	Roles            map[int64]models.Role           `json:"roles"`
	Responsibilities map[int64]models.Responsibility `json:"responsibilities"`
	Employees        map[int64]models.Employee       `json:"employees"`
}

/** load reads and hydrates the in-memory maps from the JSON snapshot file. */
func (store *Store) load() error {
	raw, err := os.ReadFile(store.filePath)
	if err != nil {
		return err
	}
	var snap storeSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	store.seq = snap.Seq
	for userID, saved := range snap.Users {
		user := saved.User
		user.PasswordHash = saved.PasswordHash
		store.users[userID] = user
	}
	copyMap(snap.Companies, store.companies)
	copyMap(snap.Teams, store.teams)
	copyMap(snap.Roles, store.roles)
	copyMap(snap.Responsibilities, store.responsibilities)
	copyMap(snap.Employees, store.employees)
	return nil
}

/** copyMap duplicates entries from source into destination during snapshot hydration. */
func copyMap[Key comparable, Value any](source, destination map[Key]Value) {
	maps.Copy(destination, source)
}

/** persistLocked writes the store state atomically to disk; caller holds mu. */
func (store *Store) persistLocked() error {
	if store.filePath == "" {
		return nil
	}
	users := make(map[int64]storedUser, len(store.users))
	for userID, user := range store.users {
		users[userID] = storedUser{User: user, PasswordHash: user.PasswordHash}
	}
	data, err := json.MarshalIndent(storeSnapshot{
		Seq: store.seq, Users: users, Companies: store.companies, Teams: store.teams,
		Roles: store.roles, Responsibilities: store.responsibilities, Employees: store.employees,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(store.filePath), 0o750); err != nil {
		return err
	}
	tmpPath := store.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmpPath, store.filePath)
}
