# KaryaFlow

Modern Human Resource Information System (HRIS) web application built with **Nuxt 4** on the frontend and **Golang + Gin + MongoDB Atlas** on the backend.

## Architecture

- **Frontend (`frontend/`)**: Nuxt 4 + TypeScript + Tailwind CSS v4 + Pinia following **MVVM** (Models, Services, ViewModels, Views) and **SOLID** principles.
- **Backend (`backend/`)**: Go + **Gin** + **MongoDB Go Driver v2** (with automatic in-memory fallback when `MONGODB_URI` is unset) following **MVC** (Models, Views, Controllers, Services, Repositories, Middleware) and **SOLID** principles.
- **Security & Clean Code**: Every source file is strictly under 120 lines, uses descriptive variable names (no single-character identifiers), documents every function's use-case with `/** */`, and enforces PBKDF2-SHA256 password hashing, HS256 JWT with revocation, strict CORS, rate limiting, 1MB body limit, security headers, ownership isolation, and parameterized BSON queries.
   - **Token lifecycle**: Access JWTs expire in 15 minutes, revocation is persisted in the denylist collection, and 7-day refresh tokens rotate on every use with their SHA-256 hash stored in MongoDB (reuse revokes the whole family).
- **Monorepo**: Bun workspaces (`backend`, `frontend`) orchestrated by Turborepo; run everything from the root with `bun run <task>`.

## Monorepo Commands

Install dependencies once from the root, then use the Turbo scripts:

```bash
bun install
bun run dev          # Nuxt dev server + Go API together
bun run build        # both builds
bun run test         # Go tests (frontend has no test script yet)
bun run typecheck    # Nuxt typecheck + go vet
bun run lint         # gofmt check (frontend has no lint script yet)
```

Tasks without a script in a workspace are skipped by Turbo, not treated as errors.

## Quick Start

### Backend (Go + Gin + MongoDB Atlas)

```bash
cd backend
cp .env.example .env
# Edit .env and set MONGODB_URI to your MongoDB Atlas connection string
go run ./app
```

If `MONGODB_URI` is left empty, the server runs with an in-memory store for instant local testing.

Default API URL: `http://localhost:8080/api/v1`

#### Generating a JWT secret for `.env`

The value stored in `.env` is the JWT **secret** (`JWT_SECRET`), used to sign tokens — not the token itself. Generate a long random value:

```bash
openssl rand -base64 32
# or, with Bun:
bun -e 'console.log(require("crypto").randomBytes(32).toString("base64"))'
```

Paste the result into `backend/.env`:

```
JWT_SECRET=<generated-value>
```

When `JWT_SECRET` is unset, the backend generates an ephemeral random secret on every boot (local development only) — all previously issued tokens become invalid after a restart. Always set it explicitly in production.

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
cd backend && go vet ./... && go test -race ./... && go build -o server ./app

# Frontend
cd frontend && bun run typecheck && bun run build
```

## License

MIT — see [LICENSE](./LICENSE).
