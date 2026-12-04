# KaryaFlow Agent Guidelines

## Repository Overview

KaryaFlow is a full-stack HRIS application:
- `backend/` — Golang MVC REST API (zero third-party dependencies, Go stdlib).
- `frontend/` — Nuxt + TypeScript + Tailwind CSS v4 + Pinia MVVM application managed with Bun.

## Mandatory Engineering Standards

1. **Architecture**:
   - Frontend: **MVVM** (`models/`, `services/`, `viewmodels/`, `components/`, `layouts/`, `pages/`).
   - Backend: **MVC** (`cmd/server/`, `internal/models/`, `internal/views/`, `internal/controllers/`, `internal/services/`, `internal/repositories/`, `internal/middleware/`, `internal/routes/`).
2. **SOLID Principles**: Strictly enforce SRP, OCP, LSP, ISP, and DIP across both frontend and backend.
3. **Clean Code & Security (`< 120` lines/file)**:
   - Keep every source file strictly under 120 lines to simplify security auditing and minimize attack surface.
   - Never leak secrets, password hashes, or internal errors. Always validate inputs and enforce auth/ownership checks.
4. **Formatting & Naming**:
   - Format frontend/config files with Prettier (`.prettierrc` & `.prettierignore`).
   - Keep `readme.md` and `agents.md` lowercase.
   - Use `bun` for all JavaScript/TypeScript commands.
5. **Parallel Work**:
   - Delegate independent frontend and backend work to dedicated `fe-agent` and `be-agent` subagents in parallel.
