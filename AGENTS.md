# VeloDrive — Engineering & AI Agent Guidelines

This is **VeloDrive**, a full-stack Google Drive-style cloud file storage application built with **Laravel for Go** (`go.laravel.com`), **PostgreSQL**, and an **Inertia.js + React + TypeScript + Tailwind CSS (Vite Plus)** frontend.

## Project Layout & Tech Stack

- **Framework**: Laravel for Go (`go.laravel.com`, beta — APIs may evolve prior to 1.0)
- **Backend**: Go 1.27+ built on `net/http` (`http.Handler`, `*web.Request` embedding `*http.Request`)
- **Go Module Name**: Always `app` (all internal package imports start with `app/`, e.g., `app/models`, `app/services`, `app/actions`)
- **Frontend**: Inertia v3 + React + TypeScript + Tailwind CSS + Vite Plus
- **Database**: PostgreSQL (Migrations, Schema Builder, Query Builder, Models)
- **Storage**: Laravel for Go File Storage module (local disk in dev, local volume or S3-compatible object storage in production)
- **Health Check Endpoint**: `/up` (configured in `bootstrap/app.go`)

Directory layout:
- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, trusted proxies, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `actions/` — Reusable multi-step domain operations (`package actions`, grouped by domain file).
- `models/` — Database models, relationships, and `CurrentUser`.
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, schema dumps, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Local dev stack (Postgres, Redis, Mailpit + Go server + Vite): `./dev-local.sh` (`--init` for first setup, `--with-queue`, `--stop`)
- Production deploy: `./deploy-production.sh` (`--dry-run`, `--build`, `--status`, `--logs`, `--rollback`)
- Run tests: `go test ./...` (or `./dev-local.sh test`, filter with e.g. `go test ./tests/feature -run Folder`)
- Run app commands: `laravel <command>` (e.g., `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` / `./dev-local.sh laravel <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Backend compile check: `go build -o /dev/null .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions & Pre-Coding Rules

- **Inspect Before Writing**: Check the installed framework docs and sibling files first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- **One Phase at a Time**: Execute according to the active phase in `ROADMAP.md`. Do not implement out-of-scope features prematurely.
- **Propose Before Large Changes**: For multi-file features, present a concise implementation plan before writing code when scope or design decisions are not yet agreed.
- **Prefer Built-In Framework Modules**: Use official Laravel for Go capabilities (Routing, Handlers, Middleware, Validation, File Storage, Authentication, Authorization, Queues, Search, Testing) before introducing third-party Go packages.
- **Lean, Resource-Oriented Handlers**: Keep handlers thin and organized by resource using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource. Push reusable multi-step domain operations into `actions/` or `services/`.
- **Idiomatic & Minimal Go**: Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- **Clean Organization**: Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if used), and group small sets of events or listeners together rather than splitting every type into its own file.

## Security & Architecture Guardrails

- **Mandatory Ownership Checks**: Every endpoint that reads, previews, downloads, renames, moves, shares, or deletes a file or folder must enforce backend authorization (`user_id` ownership or a valid share permission) via Laravel's Authentication and Authorization layers.
- **CSRF & Session Security**: Rely on Laravel's built-in Session and CSRF Protection middleware for all state-changing web/Inertia requests.
- **Server-Side Upload Validation**: Always validate file size limits and MIME types on the backend using Laravel Validation, never solely on the client.
- **Safe Physical Naming**: Never use raw user-supplied filenames as physical storage keys on disk or object storage. Generate a cryptographically random UUID or hash for `storage_key`, and preserve the original filename strictly as metadata in PostgreSQL.
- **Path Traversal Prevention**: Sanitize and normalize all virtual paths and parent folder references; verify that target parent folders belong to the authenticated user before moving or creating items.
- **Explicit Error Handling & Secrets**: Handle every `error` in Go explicitly (`_ = ...` only when intentionally harmless and clear), never leak internal stack traces or database errors in production responses (`APP_DEBUG=false`), and never hardcode `APP_KEY`, `DATABASE_URL`, or storage credentials (keep secrets in `.env` / `.env.prod`, excluded from Git).

## Code Quality & Testing Standards

- **Zero Dead Code**: Do not leave `fmt.Println` or `console.log` debug statements, unused imports, unused variables, commented-out code blocks, or placeholder `// TODO` stubs.
- **Strict TypeScript**: Avoid `any` in frontend code. Define explicit TypeScript interfaces for all Inertia page props, file/folder DTOs, and API responses.
- **High-Signal Tests**: Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, `laraveltest.FakeDisk`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Verification Checklist

After every code change, run the relevant checks and ensure zero errors:
1. `go run . route:list` (or `laravel route:list`)
2. `npm run types:check` and `npm run check`
3. `go vet ./...` and `go build -o /dev/null .`
4. `go test ./...`
5. Before production release: verify `APP_ENV=production`, `APP_DEBUG=false`, `npm run build`, and `go build -o app .` (or `./deploy-production.sh`).

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
