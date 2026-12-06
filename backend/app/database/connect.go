package database

import (
	"context"
	"log"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/config"
	"github.com/nuhptr/karyaflow/backend/app/database/memory"
	"github.com/nuhptr/karyaflow/backend/app/database/mongodb"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * Connect initializes the configured storage adapter (MongoDB Atlas when
 * MONGODB_URI is set, otherwise the in-memory fallback) and returns the
 * repository store, token denylist, and graceful close callback.
 */
func Connect(configuration config.Config) (repositories.Store, security.TokenDenylist, func(context.Context), error) {
	if configuration.MongoURI != "" {
		connectContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		mongoStore, connectError := mongodb.NewStore(connectContext, configuration.MongoURI, configuration.MongoDatabase)
		if connectError != nil {
			return nil, nil, nil, connectError
		}

		log.Printf("connected to MongoDB Atlas database %q", configuration.MongoDatabase)
		closeCallback := func(shutdownContext context.Context) {
			if closeError := mongoStore.Close(shutdownContext); closeError != nil {
				log.Printf("mongodb disconnect error: %v", closeError)
			}
		}

		return mongoStore, mongodb.NewTokenDenylistStore(mongoStore), closeCallback, nil
	}

	log.Println("MONGODB_URI not set; running with in-memory database fallback")
	memoryStore, storeError := memory.NewStore(configuration.DataFile)
	if storeError != nil {
		return nil, nil, nil, storeError
	}

	return memoryStore, security.NewMemoryDenylist(), func(context.Context) {}, nil
}
