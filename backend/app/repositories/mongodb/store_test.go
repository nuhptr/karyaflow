package mongodb

import (
	"testing"

	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

var _ repositories.Store = (*Store)(nil)

/**
 * TestStoreSatisfiesContract verifies at compile time and runtime that the
 * MongoDB Store satisfies the repositories.Store aggregate contract (LSP).
 */
func TestStoreSatisfiesContract(testContext *testing.T) {
	var instance any = (*Store)(nil)
	if _, satisfies := instance.(repositories.Store); !satisfies {
		testContext.Fatal("expected mongodb.Store to satisfy repositories.Store")
	}
}
