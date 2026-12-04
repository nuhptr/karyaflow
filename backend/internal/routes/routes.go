package routes

import (
	"net/http"

	"github.com/nuhptr/karyaflow/backend/internal/controllers"
	"github.com/nuhptr/karyaflow/backend/internal/middleware"
	"github.com/nuhptr/karyaflow/backend/internal/services"
)

// Handlers groups all domain controllers for route registration.
type Handlers struct {
	Health         *controllers.HealthController
	Auth           *controllers.AuthController
	Company        *controllers.CompanyController
	Team           *controllers.TeamController
	Role           *controllers.RoleController
	Responsibility *controllers.ResponsibilityController
	Employee       *controllers.EmployeeController
}

// Options configures global middleware behavior.
type Options struct {
	CORSOrigin string
	RateLimit  *middleware.RateLimiter
	Tokens     services.TokenService
}

// NewRouter registers all /api/v1 routes and wraps them with security middleware.
func NewRouter(h Handlers, opts Options) http.Handler {
	mux := http.NewServeMux()
	auth := middleware.Auth(opts.Tokens)
	protect := func(fn http.HandlerFunc) http.Handler { return auth(fn) }

	mux.HandleFunc("GET /api/v1/health", h.Health.Check)

	mux.HandleFunc("POST /api/v1/auth/register", h.Auth.Register)
	mux.HandleFunc("POST /api/v1/auth/login", h.Auth.Login)
	mux.Handle("POST /api/v1/auth/logout", protect(h.Auth.Logout))
	mux.Handle("GET /api/v1/auth/me", protect(h.Auth.Me))

	mux.Handle("GET /api/v1/companies", protect(h.Company.List))
	mux.Handle("POST /api/v1/companies", protect(h.Company.Create))
	mux.Handle("PUT /api/v1/companies/{id}", protect(h.Company.Update))
	mux.Handle("DELETE /api/v1/companies/{id}", protect(h.Company.Delete))

	mux.Handle("GET /api/v1/teams", protect(h.Team.List))
	mux.Handle("POST /api/v1/teams", protect(h.Team.Create))
	mux.Handle("PUT /api/v1/teams/{id}", protect(h.Team.Update))
	mux.Handle("DELETE /api/v1/teams/{id}", protect(h.Team.Delete))

	mux.Handle("GET /api/v1/roles", protect(h.Role.List))
	mux.Handle("POST /api/v1/roles", protect(h.Role.Create))
	mux.Handle("PUT /api/v1/roles/{id}", protect(h.Role.Update))
	mux.Handle("DELETE /api/v1/roles/{id}", protect(h.Role.Delete))

	mux.Handle("GET /api/v1/responsibilities", protect(h.Responsibility.List))
	mux.Handle("POST /api/v1/responsibilities", protect(h.Responsibility.Create))
	mux.Handle("DELETE /api/v1/responsibilities/{id}", protect(h.Responsibility.Delete))

	mux.Handle("GET /api/v1/employees", protect(h.Employee.List))
	mux.Handle("POST /api/v1/employees", protect(h.Employee.Create))
	mux.Handle("PUT /api/v1/employees/{id}", protect(h.Employee.Update))
	mux.Handle("DELETE /api/v1/employees/{id}", protect(h.Employee.Delete))

	var handler http.Handler = mux
	if opts.RateLimit != nil {
		handler = opts.RateLimit.Middleware(handler)
	}
	handler = middleware.CORS(opts.CORSOrigin)(handler)
	handler = middleware.SecurityHeaders(handler)
	return handler
}
