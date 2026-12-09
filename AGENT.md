# AGENT.md — Engineering & AI Agent Guidelines

This document defines the architectural standards, security guardrails, code quality rules, and verification workflows for building a cloud file storage application (similar to Google Drive) using **Laravel for Go**. Every contributor and AI coding agent (such as Antigravity) must follow these guidelines before generating or modifying code.

---

## 1. Project Context & Tech Stack

* **Framework**: Laravel for Go (beta — APIs and configuration may evolve prior to 1.0)
* **Backend**: Go 1.27+ built directly on Go's standard `net/http` package (`http.Handler`, embedding `*http.Request`)
* **Go Module Name**: Always `app` (all internal package imports must begin with `app/`, e.g., `app/models`)
* **Frontend**: Inertia.js + React + TypeScript + Tailwind CSS + Vite Plus
* **Database**: PostgreSQL (default; managed via Laravel Migrations, Schema Builder, Query Builder, and Models)
* **Storage**: Laravel for Go File Storage module (with Object Storage support for production)
* **Health Check Endpoint**: `/up` (configured in `bootstrap/app.go`)

---

## 2. Pre-Coding Rules (Discovery First)

1. **Inspect Before Writing**: Never guess directory layouts or framework APIs. Before creating or editing files, inspect the current project structure, including `go.mod`, `bootstrap/app.go`, `routes/`, `app/`, and `resources/`.
2. **One Phase at a Time**: Execute strictly according to the active phase in `ROADMAP.md`. Do not implement out-of-scope features prematurely.
3. **Prefer Built-In Framework Modules**: Use official Laravel for Go capabilities (Routing, Handlers, Middleware, Requests, Validation, Responses, File Storage, Authentication, Authorization, Queues, Search, Testing) before introducing third-party Go packages.
4. **Propose Before Large Changes**: For multi-file features, present a concise implementation plan and wait for confirmation before writing code.

---

## 3. Architecture & Security Guardrails (Architecture Review)

### Separation of Concerns
* **HTTP Handlers**: Keep handlers thin — responsible only for request parsing, validation, authorization checks, calling services/models, and returning Inertia or JSON responses.
* **Service & Domain Layer**: Isolate file storage operations, folder tree traversal, and sharing logic inside dedicated service packages under `app/` so business rules remain testable and decoupled from HTTP transport.

### Authentication & Authorization
* **Mandatory Ownership Checks**: Every endpoint that reads, previews, downloads, renames, moves, shares, or deletes a file or folder must enforce backend authorization (`user_id` ownership or a valid share permission) via Laravel's Authentication and Authorization layers.
* **CSRF & Session Security**: Rely on Laravel's built-in Session and CSRF Protection middleware for all state-changing web/Inertia requests.

### File Storage Security
* **Server-Side Validation**: Always validate file size limits and MIME types on the backend using Laravel Validation, never solely on the client.
* **Safe Physical Naming**: Never use raw user-supplied filenames as physical storage keys on disk or object storage. Generate a cryptographically random UUID or hash for the stored object key, and preserve the original filename strictly as metadata in PostgreSQL.
* **Path Traversal Prevention**: Sanitize and normalize all virtual paths and parent folder references; verify that target parent folders belong to the authenticated user before moving or creating items.

### Error Handling & Secrets
* **Explicit Error Handling**: Handle every `error` in Go explicitly. Never discard errors silently (`_ = ...`), and never leak internal stack traces or database errors in production responses.
* **Environment & Secrets**: Never hardcode `APP_KEY`, `DATABASE_URL`, or storage credentials. Keep all secrets in `.env` and ensure `.env` is excluded from version control.

---

## 4. Code Quality & Anti-Slop Standards (Deslop)

* **Zero Dead Code**: Do not leave `fmt.Println` or `console.log` debug statements, unused imports, unused variables, commented-out code blocks, or placeholder `// TODO` stubs in committed code.
* **Strict TypeScript**: Avoid `any` in frontend code. Define explicit TypeScript interfaces for all Inertia page props, file/folder DTOs, and API responses.
* **Idiomatic & Minimal Go**: Write clean, readable, idiomatic Go. Avoid premature abstractions or over-engineered patterns that are not justified by the current phase.
* **Self-Review Before Handoff**: Review all modified files for authorization gaps, unhandled errors, duplicated logic, and adherence to `ROADMAP.md` before marking a task complete.

---

## 5. Mandatory Verification Checklist

After every code change, run the relevant verification commands and ensure they pass with zero errors:

1. **Inspect Registered Routes**: `laravel route:list`
2. **Frontend Format, Lint & Type Check**: `npm run check` (or `npm run check:fix` to auto-fix formatting)
3. **Backend Compilation Check**: `go build -o /dev/null .`
4. **Automated Test Suite**: `go test ./...`
5. **Production Readiness Check (before release)**:
   * Verify `APP_ENV=production` and `APP_DEBUG=false`
   * Build frontend assets: `npm run build`
   * Build standalone binary: `go build -o app .`
