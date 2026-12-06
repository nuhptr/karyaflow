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
	Sequence         int64                           `json:"seq"`
	Users            map[int64]storedUser            `json:"users"`
	Companies        map[int64]models.Company        `json:"companies"`
	Teams            map[int64]models.Team           `json:"teams"`
	Roles            map[int64]models.Role           `json:"roles"`
	Responsibilities map[int64]models.Responsibility `json:"responsibilities"`
	Employees        map[int64]models.Employee       `json:"employees"`
}

/** load reads and hydrates the in-memory maps from the JSON snapshot file. */
func (store *Store) load() error {
	rawBytes, readError := os.ReadFile(store.filePath)
	if readError != nil {
		return readError
	}

	var snapshot storeSnapshot

	if unmarshalError := json.Unmarshal(rawBytes, &snapshot); unmarshalError != nil {
		return unmarshalError
	}

	store.sequence = snapshot.Sequence

	for userID, saved := range snapshot.Users {
		user := saved.User
		user.PasswordHash = saved.PasswordHash
		store.users[userID] = user
	}

	maps.Copy(store.companies, snapshot.Companies)
	maps.Copy(store.teams, snapshot.Teams)
	maps.Copy(store.roles, snapshot.Roles)
	maps.Copy(store.responsibilities, snapshot.Responsibilities)
	maps.Copy(store.employees, snapshot.Employees)

	return nil
}

/** persistLocked writes the store state atomically to disk; caller holds mutex. */
func (store *Store) persistLocked() error {
	if store.filePath == "" {
		return nil
	}

	users := make(map[int64]storedUser, len(store.users))

	for userID, user := range store.users {
		users[userID] = storedUser{User: user, PasswordHash: user.PasswordHash}
	}

	serializedBytes, marshalError := json.MarshalIndent(storeSnapshot{
		Sequence: store.sequence, Users: users, Companies: store.companies, Teams: store.teams,
		Roles: store.roles, Responsibilities: store.responsibilities, Employees: store.employees,
	}, "", "  ")
	if marshalError != nil {
		return marshalError
	}

	if mkdirError := os.MkdirAll(filepath.Dir(store.filePath), 0o750); mkdirError != nil {
		return mkdirError
	}

	temporaryPath := store.filePath + ".tmp"

	if writeError := os.WriteFile(temporaryPath, serializedBytes, 0o600); writeError != nil {
		return writeError
	}

	return os.Rename(temporaryPath, store.filePath)
}
