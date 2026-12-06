package routes

import (
	"github.com/gin-gonic/gin"
	authctrl "github.com/nuhptr/karyaflow/backend/app/controllers/auth"
	hrisctrl "github.com/nuhptr/karyaflow/backend/app/controllers/hris"
	"github.com/nuhptr/karyaflow/backend/app/controllers/system"
	"github.com/nuhptr/karyaflow/backend/app/middleware"
	"github.com/nuhptr/karyaflow/backend/app/services/security"
)

/**
 * Handlers groups all domain controllers needed to wire /api/v1 routes.
 */
type Handlers struct {
	Health         *system.HealthController
	Auth           *authctrl.Controller
	Company        *hrisctrl.CompanyController
	Team           *hrisctrl.TeamController
	Role           *hrisctrl.RoleController
	Responsibility *hrisctrl.ResponsibilityController
	Employee       *hrisctrl.EmployeeController
}

/**
 * Options configures global Gin middleware behavior for the router.
 */
type Options struct {
	CORSOrigin string
	RateLimit  *middleware.RateLimiter
	Tokens     security.TokenService
}

/**
 * NewRouter constructs a hardened Gin engine registering all /api/v1
 * public and JWT-protected HRIS endpoints.
 */
func NewRouter(handlers Handlers, opts Options) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.RequestLogger())
	engine.Use(middleware.SecurityHeaders())
	engine.Use(middleware.CORS(opts.CORSOrigin))

	if opts.RateLimit != nil {
		engine.Use(opts.RateLimit.Middleware())
	}

	api := engine.Group("/api/v1")

	api.GET("/health", handlers.Health.Check)
	api.POST("/auth/register", handlers.Auth.Register)
	api.POST("/auth/login", handlers.Auth.Login)
	api.POST("/auth/refresh", handlers.Auth.Refresh)

	protected := api.Group("")
	protected.Use(middleware.Auth(opts.Tokens))
	{
		protected.POST("/auth/logout", handlers.Auth.Logout)
		protected.GET("/auth/me", handlers.Auth.Me)

		protected.GET("/companies", handlers.Company.List)
		protected.POST("/companies", handlers.Company.Create)
		protected.PUT("/companies/:id", handlers.Company.Update)
		protected.DELETE("/companies/:id", handlers.Company.Delete)

		protected.GET("/teams", handlers.Team.List)
		protected.POST("/teams", handlers.Team.Create)
		protected.PUT("/teams/:id", handlers.Team.Update)
		protected.DELETE("/teams/:id", handlers.Team.Delete)

		protected.GET("/roles", handlers.Role.List)
		protected.POST("/roles", handlers.Role.Create)
		protected.PUT("/roles/:id", handlers.Role.Update)
		protected.DELETE("/roles/:id", handlers.Role.Delete)

		protected.GET("/responsibilities", handlers.Responsibility.List)
		protected.POST("/responsibilities", handlers.Responsibility.Create)
		protected.DELETE("/responsibilities/:id", handlers.Responsibility.Delete)

		protected.GET("/employees", handlers.Employee.List)
		protected.POST("/employees", handlers.Employee.Create)
		protected.PUT("/employees/:id", handlers.Employee.Update)
		protected.DELETE("/employees/:id", handlers.Employee.Delete)
	}

	return engine
}
