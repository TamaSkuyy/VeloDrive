# ROADMAP.md — Cloud File Storage Application (Laravel for Go)

This roadmap outlines the end-to-end engineering plan for building a Google Drive-style cloud file storage application powered by **Laravel for Go**, **PostgreSQL**, and **Inertia.js (React, TypeScript, Tailwind CSS, Vite Plus)**. It is structured for incremental, milestone-driven development and agentic coding workflows governed by `AGENTS.md`.

---

## 1. Architecture & Framework Mapping

Because Laravel for Go is built directly on Go's standard `net/http` package (`http.Handler` and embedded `*http.Request`), the application combines Go's performance with a full-stack web architecture. All core Drive capabilities map directly to official Laravel for Go modules:

| Application Capability | Laravel for Go Module | Engineering Purpose |
| :--- | :--- | :--- |
| Request routing & health checks | Routing, Handlers, Middleware | HTTP route registration, `/up` health check, and request pipelines |
| Input & upload guardrails | Requests, Validation, CSRF Protection | Server-side file size/MIME validation and form security |
| Folder tree & file metadata | Database, Migrations, Schema Builder, Models, Relationships | PostgreSQL schema for hierarchical folders, files, and user ownership |
| Binary storage & retrieval | File Storage | Abstraction over local disk and cloud object storage |
| User accounts & access control | Authentication, Authorization, Encryption, Hashing | Session-based auth, ownership enforcement, and share permissions |
| File discovery | Search, Pagination | Querying files and folders by name, type, or parent directory |
| Background processing | Queues, Concurrency and Tasks | Asynchronous thumbnail generation or heavy file operations |
| Frontend explorer UI | Inertia (React / TypeScript), Asset Bundling (Vite) | Single-page file explorer experience with Tailwind CSS |
| Verification | Testing, Logging, Tracing | Automated backend tests and structured observability |

---

## 2. Engineering Best Practices for First-Time Setup

Before starting Phase 1, follow these foundational practices to keep the codebase clean and recruiter-ready:

* **Verify Prerequisites**: Confirm **Go 1.27 or later**, **Node.js (LTS)**, and **Git** are installed. Note that Laravel for Go is currently in **beta**, so pre-1.0 releases may introduce breaking changes.
* **Use PostgreSQL from Day One**: Laravel for Go defaults to PostgreSQL (`DATABASE_URL` in `.env`). Developing against the same database engine planned for production ensures consistent migrations, queries, and tests.
* **Understand the `app` Module Convention**: Regardless of the project folder name, the Go module is always named `app`, so all internal imports start with `app/` (e.g., `app/models`).
* **Commit per Phase**: Work in small, verifiable increments and create a Git commit after each phase passes verification. Never commit `.env` (which holds `APP_KEY` and `DATABASE_URL`).
* **Run Built-In Checks Continuously**: Use `laravel route:list`, `npm run check`, and `go build -o /dev/null .` after every feature to catch regressions early.

---

## 3. Phased Development Roadmap

### Phase 0 — Environment Setup & Project Initialization
**Goal**: Bootstrap a working full-stack skeleton with database connectivity and agent guardrails.

1. Install the Laravel CLI (`curl -fsSL https://laravel.com/install.sh | sh` on macOS/Linux, or the PowerShell installer on Windows) and verify `laravel --version`.
2. Scaffold the project with `laravel new <project-name> --go` (pre-configured with Inertia, React, TypeScript, Tailwind CSS, and Vite Plus).
3. Configure `DATABASE_URL` in `.env` for PostgreSQL and run `laravel migrate` to create the default `users`, `sessions`, and `queue` tables.
4. Start the local stack with `laravel dev` (runs the Go server, queue worker, and Vite Plus at `http://127.0.0.1:8000`).
5. Place `AGENTS.md` and `ROADMAP.md` in the repository root and create the initial Git commit.

### Phase 1 — Database Schema & Domain Models
**Goal**: Model the hierarchical folder tree and file metadata in PostgreSQL.

1. Create migrations using **Migrations** and **Schema Builder** for:
   * `folders`: `id`, `user_id`, `parent_id` (nullable self-reference for nested directories), `name`, timestamps.
   * `files`: `id`, `user_id`, `folder_id` (nullable for root-level files), `original_name`, `storage_key` (UUID/hash), `mime_type`, `size`, timestamps.
2. Define Go models and associations under `app/models` using **Models** and **Relationships** (`User` has many `Folders` and `Files`; `Folder` belongs to parent `Folder` and has many child `Folders` and `Files`).
3. Add database indexes on `user_id`, `parent_id`, and `folder_id` for fast directory listing.

### Phase 2 — File Storage Engine & Core Upload/Download
**Goal**: Enable secure file uploads, downloads, and deletions backed by Laravel File Storage.

1. Build a storage service under `app/` that wraps Laravel's **File Storage** module.
2. Implement **Validation** rules for maximum upload size and allowed MIME types on the backend.
3. Generate a unique `storage_key` (UUID/hash) when persisting files so user-supplied filenames never touch the physical filesystem path directly.
4. Expose authenticated handlers and routes for uploading files, streaming downloads with proper `Content-Disposition` headers, and deleting files (cleaning up both the database record and stored object).

### Phase 3 — Folder Hierarchy, Navigation & Search
**Goal**: Deliver full directory management and fast file discovery.

1. Implement folder creation, renaming, and moving (with cycle detection so a folder cannot be moved into its own descendant).
2. Add recursive or cascading deletion for folders and their nested contents.
3. Build breadcrumb resolution from `parent_id` chains so the UI can render nested paths cleanly.
4. Integrate **Search** and **Pagination** to filter files and folders by name and MIME category.

### Phase 4 — Authorization & File Sharing
**Goal**: Enforce strict access control and support secure file sharing.

1. Apply **Authorization** policies across all file and folder endpoints to guarantee users can only access resources they own or have been granted permission to view.
2. Create a `shares` table and model supporting:
   * User-to-user sharing with role levels (e.g., `viewer`, `editor`).
   * Tokenized share links with optional expiration timestamps.
3. Enforce **Rate Limiting** on public/shared download routes to prevent abuse.

### Phase 5 — Interactive Drive Frontend (Inertia + React + TypeScript)
**Goal**: Build a responsive, intuitive file explorer UI.

Design contract: [`DESIGN.md`](DESIGN.md) with the interactive reference [`docs/design/prototype.html`](docs/design/prototype.html) and rendered states in `docs/design/screens/`. Build to those tokens and states; the small additive backend deltas listed in DESIGN.md §7 must be applied first.

1. Design typed Inertia pages and reusable React components using **TypeScript** and **Tailwind CSS**:
   * Sidebar navigation (My Drive, Shared with Me, Recent/Search).
   * Breadcrumb bar and grid/list view toggle.
   * Drag-and-drop file upload zone with upload progress feedback.
   * Context actions for rename, move, share, download, and delete.
   * In-browser preview modal for images, PDFs, and text files.
2. Verify zero lint or type errors using `npm run check`.

### Phase 6 — Testing, Code Hygiene & Production Build
**Goal**: Validate reliability, security, and production deployment readiness.

1. Write integration and unit tests using Laravel's **Testing** module covering authentication, authorization boundaries, upload validation, folder nesting, and sharing tokens.
2. Run a full **Deslop** and **Architecture Review** audit against `AGENTS.md` to eliminate debug logs, unused code, and weak TypeScript types.
3. Verify production configuration (`APP_ENV=production`, `APP_DEBUG=false`), compile frontend assets (`npm run build`), build the single Go binary (`go build -o app .`), and test the `/up` health check endpoint.
4. Deploy to **Laravel Cloud** (leveraging managed Postgres, Object Storage, and managed queues) or a containerized environment.

---

## 4. Agentic Coding Execution Workflow (Antigravity)

When working with an AI coding agent, execute one phase per session using structured prompts:

1. **Context Initialization**: Instruct the agent to read `AGENTS.md` and `ROADMAP.md`, inspect `bootstrap/app.go` and existing directories, and summarize the current project state.
2. **Plan Before Code**: Ask the agent to propose the exact files, migrations, routes, and components for the target phase before making edits.
3. **Implement & Verify**: After implementation, require the agent to run `laravel route:list`, `npm run check`, `go build -o /dev/null .`, and `go test ./...`.
4. **Review & Commit**: Review the diff against `AGENTS.md` guardrails, then commit the completed phase to Git before moving to the next phase.
