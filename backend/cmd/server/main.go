package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/config"
	authctrl "github.com/nuhptr/karyaflow/backend/internal/controllers/auth"
	hrisctrl "github.com/nuhptr/karyaflow/backend/internal/controllers/hris"
	"github.com/nuhptr/karyaflow/backend/internal/controllers/system"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/repositories/memory"
	"github.com/nuhptr/karyaflow/backend/internal/repositories/mongodb"
	"github.com/nuhptr/karyaflow/backend/internal/routes"
	authsvc "github.com/nuhptr/karyaflow/backend/internal/services/auth"
	hrissvc "github.com/nuhptr/karyaflow/backend/internal/services/hris"
	"github.com/nuhptr/karyaflow/backend/internal/services/security"
)

/** initStore selects mongodb.Store when MONGODB_URI is set, else memory.Store. */
func initStore(cfg config.Config) (repositories.Store, func(context.Context), error) {
	if cfg.MongoURI != "" {
		initCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		mongoStore, err := mongodb.NewStore(initCtx, cfg.MongoURI, cfg.MongoDatabase)
		if err != nil {
			return nil, nil, err
		}
		log.Printf("connected to MongoDB Atlas database %q", cfg.MongoDatabase)
		cleanup := func(shutdownCtx context.Context) {
			if closeErr := mongoStore.Close(shutdownCtx); closeErr != nil {
				log.Printf("mongo disconnect error: %v", closeErr)
			}
		}
		return mongoStore, cleanup, nil
	}
	memStore, err := memory.NewStore(cfg.DataFile)
	if err != nil {
		return nil, nil, err
	}
	log.Println("MONGODB_URI not set; running with in-memory repository fallback")
	return memStore, func(context.Context) {}, nil
}

/** main boots the Gin HTTP server with DI, hardened timeouts, and graceful shutdown. */
func main() {
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	cfg := config.Load()
	store, closeStore, err := initStore(cfg)
	if err != nil {
		log.Fatalf("failed to initialize repository store: %v", err)
	}
	hasher := security.NewPBKDF2Hasher()
	tokens := security.NewJWTService(cfg.JWTSecret, 24*time.Hour)

	companySvc := hrissvc.NewCompanyService(store)
	roleSvc := hrissvc.NewRoleService(store, store, companySvc)

	router := routes.NewRouter(routes.Handlers{
		Health:         system.NewHealthController(),
		Auth:           authctrl.NewController(authsvc.NewService(store, hasher, tokens)),
		Company:        hrisctrl.NewCompanyController(companySvc),
		Team:           hrisctrl.NewTeamController(hrissvc.NewTeamService(store, companySvc)),
		Role:           hrisctrl.NewRoleController(roleSvc),
		Responsibility: hrisctrl.NewResponsibilityController(hrissvc.NewResponsibilityService(store, roleSvc)),
		Employee:       hrisctrl.NewEmployeeController(hrissvc.NewEmployeeService(store, store, store, companySvc)),
	}, routes.Options{
		CORSOrigin: cfg.CORSOrigin,
		RateLimit:  middleware.NewRateLimiter(20, 40),
		Tokens:     tokens,
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("KaryaFlow Gin backend listening on :%s", cfg.Port)
		if serveErr := server.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Fatalf("server error: %v", serveErr)
		}
	}()

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, syscall.SIGINT, syscall.SIGTERM)
	<-stopChan

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Println("shutting down server...")
	if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
		log.Printf("graceful shutdown failed: %v", shutdownErr)
	}
	closeStore(shutdownCtx)
}
