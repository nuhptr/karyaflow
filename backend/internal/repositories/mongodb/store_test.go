package mongodb

import (
	"testing"

	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

var _ repositories.Store = (*Store)(nil)

/**
 * TestStoreSatisfiesContract verifies at compile time and runtime that the
 * MongoDB Store satisfies the repositories.Store aggregate contract (LSP).
 */
func TestStoreSatisfiesContract(testCtx *testing.T) {
	var contract repositories.Store = (*Store)(nil)
	if contract == nil {
		testCtx.Log("verified mongodb.Store satisfies repositories.Store")
	}
}
