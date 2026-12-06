package memory

import (
	"testing"

	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

var _ repositories.Store = (*Store)(nil)

/**
 * TestStoreSatisfiesContract verifies that the in-memory Store initializes
 * cleanly and satisfies the repositories.Store aggregate contract (LSP).
 */
func TestStoreSatisfiesContract(testContext *testing.T) {
	store, createError := NewStore("")
	if createError != nil {
		testContext.Fatalf("unexpected error creating memory store: %v", createError)
	}
	if store == nil {
		testContext.Fatal("expected non-nil memory Store implementation")
	}
	var _ repositories.Store = store
}
