package tests

import (
	"testing"

	"github.com/nuhptr/karyaflow/backend/app/database/memory"
	"github.com/nuhptr/karyaflow/backend/app/database/mongodb"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

var (
	_ repositories.Store = (*memory.Store)(nil)
	_ repositories.Store = (*mongodb.Store)(nil)
)

/**
 * TestRepositoryStoresSatisfyContract verifies that both the in-memory and
 * MongoDB stores satisfy the repositories.Store aggregate contract (LSP).
 */
func TestRepositoryStoresSatisfyContract(testingContext *testing.T) {
	memoryStore, createError := memory.NewStore("")
	if createError != nil {
		testingContext.Fatalf("unexpected error creating memory store: %v", createError)
	}

	if memoryStore == nil {
		testingContext.Fatal("expected non-nil memory.Store implementation")
	}

	var mongoInstance any = (*mongodb.Store)(nil)

	if _, satisfies := mongoInstance.(repositories.Store); !satisfies {
		testingContext.Fatal("expected mongodb.Store to satisfy repositories.Store")
	}
}
