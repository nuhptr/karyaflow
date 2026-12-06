# KaryaFlow Agent Guidelines

## Repository Overview

KaryaFlow is a full-stack HRIS application:

- `backend/` — Golang + Gin + MongoDB Atlas MVC REST API (with DIP/LSP in-memory fallback).
- `frontend/` — Nuxt 4 + TypeScript + Tailwind CSS v4 + Reka UI + Pinia MVVM application managed with Bun.

## Mandatory Engineering Standards

1. **Parallel Subagents**:
   - Delegate independent frontend and backend work to dedicated `fe-agent` and `be-agent` subagents in parallel.
2. **Architecture & SOLID**:
   - Frontend: **MVVM** (`app/models/`, `app/services/`, `app/viewmodels/`, `app/components/`, `app/layouts/`, `app/pages/`, `app/middleware/`, `app/assets/css/`).
   - Backend: **MVC** (`app/main.go`, `app/wiring.go`, `app/config/`, `app/models/`, `app/views/`, `app/controllers/`, `app/services/`, `app/repositories/`, `app/middleware/`, `app/routes/`, `app/tests/`).
   - Strictly enforce SRP, OCP, LSP, ISP, and DIP across both frontend and backend.
3. **Readability & Documentation**:
   - **No Single-Character or Abbreviated Variable Names (Strict, Especially in Go)**: Never use 1-letter or abbreviated variable, parameter, loop index, struct field, or method receiver names — override terse Go conventions.
     - Avoid `w`, `r`, `c`, `s`, `h`, `i`, `v`, `ctx`, `req`, `res`, `resp`, `cfg`, `db`, `tx`, `repo`, `svc`, `hdl`, `usr`, `msg`, `val`, `idx`, `buf`, `str`, `env`, `err`.
     - Always use full, descriptive names (e.g., `ginContext`, `requestContext`, `httpRequest`, `responseWriter`, `configuration`, `database`, `transaction`, `repository`, `service`, `handler`, `user`, `message`, `value`, `index`).
     - Avoid shadowing Go built-ins or imported packages (e.g., use `requestContext`/`ginContext` instead of `context`, and descriptive error names like `queryError`, `decodeError`, or `validationError` instead of `error`).
   - **Use-Case Comments (`/** */`)**: Document every function, method, interface, and handler with a `/** ... */` comment explaining its use-case.
4. **Clean Code & Security (`< 120` lines/file)**:
   - Keep every source file strictly under 120 lines to simplify security auditing and minimize attack surface.
   - Never leak secrets, password hashes, or internal errors. Always validate inputs, use parameterized BSON queries, and enforce auth/ownership checks.
5. **Formatting & Naming**:
   - Format frontend/config files with Prettier (`.prettierrc` & `.prettierignore`).
   - Keep `readme.md` and `agents.md` lowercase.
   - Use `bun` for all JavaScript/TypeScript commands.
