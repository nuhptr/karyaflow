package memory

import (
	"testing"

	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

var _ repositories.Store = (*Store)(nil)

/**
 * TestStoreSatisfiesContract verifies that the in-memory Store initializes
 * cleanly and satisfies the repositories.Store aggregate contract (LSP).
 */
func TestStoreSatisfiesContract(testCtx *testing.T) {
	store, err := NewStore("")
	if err != nil {
		testCtx.Fatalf("unexpected error creating memory store: %v", err)
	}
	var contract repositories.Store = store
	if contract == nil {
		testCtx.Fatal("expected non-nil repositories.Store implementation")
	}
}
