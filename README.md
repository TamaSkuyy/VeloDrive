# VeloDrive

VeloDrive is a Google Drive–style cloud file storage app: a calm, Apple-inspired
workspace for uploading files, organising them in folders, previewing them in the
browser, and sharing them with people or public links.

Built with **Laravel for Go** (`go.laravel.com`), **PostgreSQL**, and an
**Inertia v3 + React + TypeScript + Tailwind CSS** frontend compiled with Vite Plus.

## Features

- **Accounts** — register, sign in with remember-me, rate-limited login attempts,
  and sign out from every device.
- **My Drive** — grid and list views, nested folders with breadcrumbs, rename,
  move, delete (cascades to contents and stored objects), sort by name or
  modified date, and pagination.
- **Uploads** — drag-and-drop, multi-file queue with progress, retry, cancel, and
  a 50 MB per-file limit. File types are validated from their content on the
  server; physical objects are stored under random keys.
- **Previews** — images, PDFs, video, audio, and text/JSON render in a modal
  viewer with previous/next navigation, download, and keyboard support.
- **Sharing** — share files and folders with other users as viewer or editor, or
  create revocable public links with an optional expiry. Shared items appear in
  **Shared with me**; links open a standalone page with download and preview.
- **Search** — a command palette (⌘K / Ctrl+K) searches files and folders by
  name across the drive.
- **Themes & responsive layout** — light and dark appearance, with a mobile
  bottom-tab layout and sidebar drawer below 1024 px.

Scope and deliberate limits are tracked in [ROADMAP.md](ROADMAP.md); the visual
contract is documented in [DESIGN.md](DESIGN.md) and demonstrated by the
interactive prototype at [docs/design/prototype.html](docs/design/prototype.html).

## Requirements

- Go 1.27+
- Node.js 22.18+, 24.11+, or 26+ and npm
- Docker or Podman (for local infrastructure and production containers)
- PostgreSQL 17 and Redis 7 (started by the docker compose files)

## Local development

```bash
cp .env.example .env      # adjust if you use different ports
./dev-local.sh --init     # start Postgres/Redis/Mailpit, install deps, generate APP_KEY, migrate
./dev-local.sh            # Go server + Vite hot reload (default http://localhost:8000)
```

Open http://localhost:8000 and create an account on `/register`.

Useful flags: `--with-queue`, `--no-infra`, `--keep-infra`, `--stop`, and
`./dev-local.sh test` to run the Go test suite. Other pass-through commands:
`./dev-local.sh laravel route:list`, `./dev-local.sh go test ./...`,
`./dev-local.sh npm run build`, `./dev-local.sh psql`.

## Testing and checks

```bash
go vet ./... && go build -o /dev/null .
go test ./...                 # feature tests in tests/feature plus model/action unit tests
npm run types:check
npm run check                 # Vite Plus lint + format check
npm run build                 # production assets into public/build
```

Feature tests start from a clean database each run (see `tests/tests.go`) and use
subsystem fakes (`laraveltest.FakeDisk`, time travel via `client.Travel`) rather
than real storage or external services.

## Production deployment

VeloDrive ships as one container image holding the compiled Go binary, views, and
built frontend assets, fronted by nginx. Postgres, Redis, a queue worker, and the
scheduler run alongside it.

```bash
cp .env.prod.example .env.prod
# Set APP_KEY (php artisan key:generate equivalent: 32 random bytes, base64),
# APP_URL, DB_PASSWORD, and any storage settings.
./deploy-production.sh --dry-run   # review the plan
./deploy-production.sh             # build image, back up DB, migrate, roll out
./deploy-production.sh --status    # containers + health
./deploy-production.sh --logs app  # follow logs (app|queue|scheduler|db|redis|edge)
./deploy-production.sh --rollback  # return to the previous image tag
```

The edge publishes on `127.0.0.1:8095` by default (`EDGE_BIND` / `EDGE_PORT`);
health is exposed at `/up` (app) and `/healthz` (edge). The deploy script refuses
to run when `APP_ENV` is not `production`, `APP_DEBUG` is enabled, or
`APP_KEY` / `DB_PASSWORD` are unset or left at their example values. Each deploy
dumps PostgreSQL before migrating and serialises concurrent runs with `flock`.

## Project layout

- `bootstrap/app.go` — application wiring: routes, middleware, shared Inertia
  props, database drivers, migrations, commands, and services.
- `routes/` — HTTP routes (`web.go`) and health check (`/up`).
- `handlers/` — resource-oriented request handlers (`files`, `folders`, `shares`,
  `sessions`, `registrations`, `drive`, `shared`, `users`, `home`).
- `actions/` — multi-step domain operations (upload/update/delete files, folder
  tree moves and cascades, share creation and lookup).
- `models/` — database models, abilities (authorization policies), and share
  resolution rules.
- `resources/js/` — Inertia pages (`pages/`), shared components (`components/`),
  and typed helpers (`lib/`, `types.ts`).
- `resources/css/app.css` — the small design-token and component stylesheet
  derived from `DESIGN.md`; Tailwind handles page-level layout utilities.
- `database/migrations/` — forward-only schema for users, files, folders, and
  shares.
- `tests/feature/` — HTTP feature tests; model and action unit tests live beside
  their packages.
- `docs/design/` — the interactive prototype and reference screenshots.

## Security model

- Every file and folder route authorizes the signed-in user on the backend
  (owner, share role, or valid link share); foreign ids answer `404`.
- Uploads validate format from bytes, enforce the 50 MB cap in the request body,
  and store objects under random keys — original names live only in PostgreSQL.
- Folder moves walk the parent chain to reject cycles; folder deletes cascade to
  descendants and their stored objects.
- Share links are 256-bit URL-safe tokens, stored in PostgreSQL, revocable, and
  can expire; public link pages expose only safe file metadata.
- Session cookies, CSRF protection, and password hashing come from Laravel for Go;
  production refuses to boot with `APP_DEBUG=true`.
- Login and public link routes are rate limited.
