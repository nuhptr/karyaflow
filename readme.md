# KaryaFlow

Modern Human Resource Information System (HRIS) web application built with **Nuxt** (MVVM) on the frontend and **Golang** (MVC) on the backend.

## Architecture

- **Frontend (`frontend/`)**: Nuxt + TypeScript + Tailwind CSS v4 + Pinia following **MVVM** (Models, Services, ViewModels, Views) and **SOLID** principles.
- **Backend (`backend/`)**: Pure Go standard library HTTP API following **MVC** (Models, Views, Controllers, Services, Repositories, Middleware) and **SOLID** principles with zero third-party dependencies.
- **Security & Clean Code**: Every source file is kept strictly under 120 lines to minimize attack surface and cognitive complexity, with PBKDF2-SHA256 password hashing, HS256 JWT authentication, strict CORS, rate limiting, request body limits, and security headers.

## Quick Start

### Backend (Go)

```bash
cd backend
go run ./cmd/server
```

Default API URL: `http://localhost:8080/api/v1`

### Frontend (Nuxt + Bun)

```bash
cd frontend
bun install
bun run dev
```

Default UI URL: `http://localhost:3000`

## Verification

```bash
# Backend
cd backend && go vet ./... && go test -race ./... && go build ./cmd/server

# Frontend
cd frontend && bun run build
```

## License

MIT — see [LICENSE](./LICENSE).
