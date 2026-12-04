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

	"github.com/nuhptr/karyaflow/backend/internal/config"
	"github.com/nuhptr/karyaflow/backend/internal/controllers"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"github.com/nuhptr/karyaflow/backend/internal/routes"
	"github.com/nuhptr/karyaflow/backend/internal/services"
)

func main() {
	cfg := config.Load()

	store, err := repositories.NewMemoryStore(cfg.DataFile)
	if err != nil {
		log.Fatalf("failed to initialize store: %v", err)
	}

	hasher := services.NewPBKDF2Hasher()
	tokens := services.NewJWTService(cfg.JWTSecret, 24*time.Hour)

	authSvc := services.NewAuthService(store, hasher, tokens)
	companySvc := services.NewCompanyService(store)
	teamSvc := services.NewTeamService(store, companySvc)
	roleSvc := services.NewRoleService(store, store, companySvc)
	respSvc := services.NewResponsibilityService(store, roleSvc)
	empSvc := services.NewEmployeeService(store, store, store, companySvc)

	router := routes.NewRouter(routes.Handlers{
		Health:         controllers.NewHealthController(),
		Auth:           controllers.NewAuthController(authSvc),
		Company:        controllers.NewCompanyController(companySvc),
		Team:           controllers.NewTeamController(teamSvc),
		Role:           controllers.NewRoleController(roleSvc),
		Responsibility: controllers.NewResponsibilityController(respSvc),
		Employee:       controllers.NewEmployeeController(empSvc),
	}, routes.Options{
		CORSOrigin: cfg.CORSOrigin,
		RateLimit:  middleware.NewRateLimiter(20, 40),
		Tokens:     tokens,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("KaryaFlow backend listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Println("shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
