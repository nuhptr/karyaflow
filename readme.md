# Karyaflow

Karyaflow is an HRIS platform for organizing company, employee, team, and role data. The application combines a Nuxt frontend with a Go API and supports MongoDB Atlas as well as an in-memory development store.

## Overview

| Area | Technology | Architecture |
| --- | --- | --- |
| Frontend | Nuxt 4, TypeScript, Tailwind CSS v4, Reka UI, Pinia | MVVM |
| Backend | Go, Fiber v3, MongoDB Go Driver v2 | MVC |
| Workspace | Bun workspaces, Turborepo | Monorepo |

The backend uses layered repositories and falls back to in-memory storage when `MONGODB_URI` is not configured. In-memory data is temporary and is lost when the server restarts.

## Security

- Passwords are hashed with PBKDF2-SHA256.
- Access tokens are HS256 JWTs with a 15-minute lifetime and revocation support.
- Seven-day refresh tokens rotate when used; token hashes are persisted, and detected reuse revokes the token family.
- Authorization enforces granular Permission-Based Access Control (PBAC) mapped by role across protected API routes.
- API protections include strict CORS, rate limiting, a 1 MB request body limit, security headers, ownership checks, and parameterized BSON queries.

## Requirements

- Bun 1.3.11
- Node.js 26 or newer
- Go 1.25 or newer
- MongoDB Atlas, if persistent storage is required

## Getting Started

### 1. Install workspace dependencies

Run commands from the repository root:

```bash
bun install
```

### 2. Configure the backend

Create the backend environment file:

```bash
cp backend/.env.example backend/.env
```

Set `MONGODB_URI` in `backend/.env` to use MongoDB Atlas. Leave it unset to use the temporary in-memory store.

Configure `JWT_SECRET` with a secure, random value. Generate one with:

```bash
openssl rand -base64 32
```
or, with Bun:

```bash
bun -e 'console.log(require("crypto").randomBytes(32).toString("base64"))'
```

If `JWT_SECRET` is omitted, the backend generates a temporary secret at startup. Existing tokens will become invalid after a restart. Always configure a persistent secret in production.

### 3. Start the application

From the repository root, run:

```bash
bun run dev
```

The frontend is available at `http://localhost:3000`; the API is available at `http://localhost:8080/api/v1`.

To run the backend separately:

```bash
cd backend
go run ./app
```

## Workspace Commands

Run these commands from the repository root:

| Command | Description |
| --- | --- |
| `bun run dev` | Start the frontend and backend development servers |
| `bun run build` | Build both applications |
| `bun run test` | Run available workspace tests (currently the backend test suite) |
| `bun run typecheck` | Run frontend type checking and `go vet` |
| `bun run lint` | Check Go formatting with `gofmt` |

The frontend does not currently define test or lint scripts, so Turborepo skips those workspace tasks.

## Verification

Run the frontend checks from the repository root:

```bash
bun run typecheck
bun run build
```

Run backend checks from the `backend/` directory:

```bash
go test -race ./...
go vet ./...
go build ./...
```

## Deployment (Vercel)

Karyaflow is deployed as a **single Vercel project** from the repository root using [Vercel Services](https://vercel.com/docs/services). The root `vercel.json` defines two services — `frontend/` (Nuxt) and `backend/` (Go) — and routes `/api/*` to the backend and all other paths to the frontend.

See [deployment.md](./deployment.md) for the step-by-step guide, environment variables, and troubleshooting.

## License

Karyaflow is distributed under the MIT License. See [LICENSE](./LICENSE) for details.
