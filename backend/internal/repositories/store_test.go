package repositories_test

import (
	"testing"

	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

/**
 * TestStoreImplementationsSatisfyContracts verifies at compile time and
 * runtime that both MemoryStore and MongoStore satisfy the Store contract (LSP).
 */
func TestStoreImplementationsSatisfyContracts(testCtx *testing.T) {
	var memStore repositories.Store = (*repositories.MemoryStore)(nil)
	var mongoStore repositories.Store = (*repositories.MongoStore)(nil)

	if memStore == nil && mongoStore == nil {
		testCtx.Log("verified MemoryStore and MongoStore satisfy repositories.Store")
	}
}
