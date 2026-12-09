package bootstrap

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/config"
	authcontroller "github.com/nuhptr/karyaflow/backend/app/controllers/auth"
	hriscontroller "github.com/nuhptr/karyaflow/backend/app/controllers/hris"
	"github.com/nuhptr/karyaflow/backend/app/controllers/system"
	"github.com/nuhptr/karyaflow/backend/app/database"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/routes"
	authservice "github.com/nuhptr/karyaflow/backend/app/services/auth"
	hrisservice "github.com/nuhptr/karyaflow/backend/app/services/hris"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * Run boots the Fiber v3 HTTP server with dependency injection, PBAC
 * middleware, hardened timeouts, and graceful shutdown. It is shared by the
 * local `app/main.go` entrypoint and the Vercel `cmd/api/main.go` entrypoint.
 */
func Run() {
	configuration := config.Load()
	store, denylist, closeStore, initError := database.Connect(configuration)
	if initError != nil {
		log.Fatalf("failed to initialize repository store: %v", initError)
	}

	hasher := security.NewPBKDF2Hasher()
	tokens := security.NewJWTServiceWithDenylist(configuration.JWTSecret, 15*time.Minute, denylist)
	refreshService := security.NewRefreshService(store, 7*24*time.Hour)
	passwordResetService := security.NewPasswordResetService(store, 15*time.Minute)

	companyService := hrisservice.NewCompanyService(store, store)
	roleService := hrisservice.NewRoleService(store, store, store, companyService)

	application := routes.NewRouter(routes.Handlers{
		Health:         system.NewHealthController(),
		Auth:           authcontroller.NewController(authservice.NewService(store, hasher, tokens, refreshService, passwordResetService)),
		Company:        hriscontroller.NewCompanyController(companyService),
		Team:           hriscontroller.NewTeamController(hrisservice.NewTeamService(store, store, companyService)),
		Role:           hriscontroller.NewRoleController(roleService),
		Responsibility: hriscontroller.NewResponsibilityController(hrisservice.NewResponsibilityService(store, roleService)),
		Employee:       hriscontroller.NewEmployeeController(hrisservice.NewEmployeeService(store, store, store, companyService)),
	}, routes.Options{
		CORSOrigin: configuration.CORSOrigin,
		RateLimit:  middleware.NewRateLimiter(20, 40),
		Tokens:     tokens,
		Users:      store,
	})

	go func() {
		log.Printf("Karyaflow Fiber backend listening on :%s", configuration.Port)

		if listenError := application.Listen(":" + configuration.Port); listenError != nil {
			log.Fatalf("server error: %v", listenError)
		}
	}()

	stopChannel := make(chan os.Signal, 1)
	signal.Notify(stopChannel, syscall.SIGINT, syscall.SIGTERM)
	<-stopChannel

	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	log.Println("shutting down server...")

	if shutdownError := application.ShutdownWithContext(shutdownContext); shutdownError != nil {
		log.Printf("graceful shutdown failed: %v", shutdownError)
	}

	closeStore(shutdownContext)
}
