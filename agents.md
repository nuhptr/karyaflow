# KaryaFlow Agent Guidelines

## Repository Overview

KaryaFlow is a full-stack HRIS application:
- `backend/` — Golang + Gin + MongoDB Atlas MVC REST API (with DIP/LSP in-memory fallback).
- `frontend/` — Nuxt 4 + TypeScript + Tailwind CSS v4 + Pinia MVVM application managed with Bun.

## Mandatory Engineering Standards

1. **Parallel Subagents**:
   - Delegate independent frontend and backend work to dedicated `fe-agent` and `be-agent` subagents in parallel.
2. **Architecture & SOLID**:
   - Frontend: **MVVM** (`models/`, `services/`, `viewmodels/`, `components/`, `layouts/`, `pages/`).
   - Backend: **MVC** (`cmd/server/`, `internal/models/`, `internal/views/`, `internal/controllers/`, `internal/services/`, `internal/repositories/`, `internal/middleware/`, `internal/routes/`).
   - Strictly enforce SRP, OCP, LSP, ISP, and DIP across both frontend and backend.
3. **Readability & Documentation**:
   - **No Single-Character Variable Names**: Never use 1-letter variable, parameter, loop index, or receiver names.
   - **Use-Case Comments (`/** */`)**: Document every function, method, interface, and handler with a `/** ... */` comment explaining its use-case.
4. **Clean Code & Security (`< 120` lines/file)**:
   - Keep every source file strictly under 120 lines to simplify security auditing and minimize attack surface.
   - Never leak secrets, password hashes, or internal errors. Always validate inputs, use parameterized BSON queries, and enforce auth/ownership checks.
5. **Formatting & Naming**:
   - Format frontend/config files with Prettier (`.prettierrc` & `.prettierignore`).
   - Keep `readme.md` and `agents.md` lowercase.
   - Use `bun` for all JavaScript/TypeScript commands.
