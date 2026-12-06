package routes

import (
	"time"

	"github.com/gofiber/fiber/v3"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	authcontroller "github.com/nuhptr/karyaflow/backend/app/controllers/auth"
	hriscontroller "github.com/nuhptr/karyaflow/backend/app/controllers/hris"
	"github.com/nuhptr/karyaflow/backend/app/controllers/system"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * Handlers groups all domain controllers needed to wire /api/v1 routes.
 */
type Handlers struct {
	Health         *system.HealthController
	Auth           *authcontroller.Controller
	Company        *hriscontroller.CompanyController
	Team           *hriscontroller.TeamController
	Role           *hriscontroller.RoleController
	Responsibility *hriscontroller.ResponsibilityController
	Employee       *hriscontroller.EmployeeController
}

/**
 * Options configures global Fiber middleware and auth dependencies for the router.
 */
type Options struct {
	CORSOrigin string
	RateLimit  *middleware.RateLimiter
	Tokens     security.TokenService
	Users      repositories.UserRepository
}

/**
 * NewRouter constructs a hardened Fiber v3 application registering all /api/v1
 * public, JWT-authenticated, and PBAC-guarded HRIS endpoints.
 */
func NewRouter(handlers Handlers, options Options) *fiber.App {
	application := fiber.New(fiber.Config{
		BodyLimit:    1 << 20,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	})

	application.Use(recoverer.New())
	application.Use(middleware.RequestLogger())
	application.Use(middleware.SecurityHeaders())
	application.Use(middleware.CORS(options.CORSOrigin))

	if options.RateLimit != nil {
		application.Use(options.RateLimit.Middleware())
	}

	apiGroup := application.Group("/api/v1")

	apiGroup.Get("/health", handlers.Health.Check)
	apiGroup.Post("/auth/register", handlers.Auth.Register)
	apiGroup.Post("/auth/login", handlers.Auth.Login)
	apiGroup.Post("/auth/refresh", handlers.Auth.Refresh)
	apiGroup.Post("/auth/forgot-password", handlers.Auth.ForgotPassword)
	apiGroup.Post("/auth/reset-password", handlers.Auth.ResetPassword)

	protected := apiGroup.Group("", middleware.Auth(options.Tokens, options.Users))

	protected.Post("/auth/logout", handlers.Auth.Logout)
	protected.Get("/auth/me", handlers.Auth.Me)

	protected.Get("/companies", middleware.RequirePermission(models.PermissionCompanyRead), handlers.Company.List)
	protected.Post("/companies", middleware.RequirePermission(models.PermissionCompanyCreate), handlers.Company.Create)
	protected.Put("/companies/:id", middleware.RequirePermission(models.PermissionCompanyUpdate), handlers.Company.Update)
	protected.Delete("/companies/:id", middleware.RequirePermission(models.PermissionCompanyDelete), handlers.Company.Delete)

	protected.Get("/teams", middleware.RequirePermission(models.PermissionTeamRead), handlers.Team.List)
	protected.Post("/teams", middleware.RequirePermission(models.PermissionTeamCreate), handlers.Team.Create)
	protected.Put("/teams/:id", middleware.RequirePermission(models.PermissionTeamUpdate), handlers.Team.Update)
	protected.Delete("/teams/:id", middleware.RequirePermission(models.PermissionTeamDelete), handlers.Team.Delete)

	protected.Get("/roles", middleware.RequirePermission(models.PermissionRoleRead), handlers.Role.List)
	protected.Post("/roles", middleware.RequirePermission(models.PermissionRoleCreate), handlers.Role.Create)
	protected.Put("/roles/:id", middleware.RequirePermission(models.PermissionRoleUpdate), handlers.Role.Update)
	protected.Delete("/roles/:id", middleware.RequirePermission(models.PermissionRoleDelete), handlers.Role.Delete)

	protected.Get("/responsibilities", middleware.RequirePermission(models.PermissionResponsibilityRead), handlers.Responsibility.List)
	protected.Post("/responsibilities", middleware.RequirePermission(models.PermissionResponsibilityCreate), handlers.Responsibility.Create)
	protected.Delete("/responsibilities/:id", middleware.RequirePermission(models.PermissionResponsibilityDelete), handlers.Responsibility.Delete)

	protected.Get("/employees", middleware.RequirePermission(models.PermissionEmployeeRead), handlers.Employee.List)
	protected.Post("/employees", middleware.RequirePermission(models.PermissionEmployeeCreate), handlers.Employee.Create)
	protected.Put("/employees/:id", middleware.RequirePermission(models.PermissionEmployeeUpdate), handlers.Employee.Update)
	protected.Delete("/employees/:id", middleware.RequirePermission(models.PermissionEmployeeDelete), handlers.Employee.Delete)

	return application
}
