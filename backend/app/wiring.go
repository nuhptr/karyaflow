package main

import (
	"context"
	"log"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/config"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/repositories/memory"
	"github.com/nuhptr/karyaflow/backend/app/repositories/mongodb"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * initStore selects the MongoDB repository and its persistent token denylist
 * when MONGODB_URI is set, otherwise it wires the in-memory fallback (DIP).
 */
func initStore(cfg config.Config) (repositories.Store, security.TokenDenylist, func(context.Context), error) {
	if cfg.MongoURI != "" {
		initCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		mongoStore, err := mongodb.NewStore(initCtx, cfg.MongoURI, cfg.MongoDatabase)
		if err != nil {
			return nil, nil, nil, err
		}

		log.Printf("connected to MongoDB Atlas database %q", cfg.MongoDatabase)
		cleanup := func(shutdownCtx context.Context) {
			if closeErr := mongoStore.Close(shutdownCtx); closeErr != nil {
				log.Printf("mongo disconnect error: %v", closeErr)
			}
		}

		return mongoStore, mongodb.NewTokenDenylistStore(mongoStore), cleanup, nil
	}

	memStore, err := memory.NewStore(cfg.DataFile)
	if err != nil {
		return nil, nil, nil, err
	}

	log.Println("MONGODB_URI not set; running with in-memory repository fallback")
	return memStore, memory.NewTokenDenylistStore(), func(context.Context) {}, nil
}
