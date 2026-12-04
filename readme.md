# KaryaFlow

Modern Human Resource Information System (HRIS) web application built with **Nuxt 4** (MVVM) on the frontend and **Golang + Gin + MongoDB Atlas** (MVC) on the backend.

## Architecture

- **Frontend (`frontend/`)**: Nuxt 4 + TypeScript + Tailwind CSS v4 + Pinia following **MVVM** (Models, Services, ViewModels, Views) and **SOLID** principles.
- **Backend (`backend/`)**: Go + **Gin** + **MongoDB Go Driver v2** (with automatic in-memory fallback when `MONGODB_URI` is unset) following **MVC** (Models, Views, Controllers, Services, Repositories, Middleware) and **SOLID** principles.
- **Security & Clean Code**: Every source file is strictly under 120 lines, uses descriptive variable names (no single-character identifiers), documents every function's use-case with `/** */`, and enforces PBKDF2-SHA256 password hashing, HS256 JWT with revocation, strict CORS, rate limiting, 1MB body limit, security headers, ownership isolation, and parameterized BSON queries.

## Quick Start

### Backend (Go + Gin + MongoDB Atlas)

```bash
cd backend
cp .env.example .env
# Edit .env and set MONGODB_URI to your MongoDB Atlas connection string
go run ./cmd/server
```

If `MONGODB_URI` is left empty, the server runs with an in-memory store for instant local testing.

Default API URL: `http://localhost:8080/api/v1`

### Frontend (Nuxt 4 + Bun)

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
cd frontend && bun run typecheck && bun run build
```

## License

MIT — see [LICENSE](./LICENSE).
