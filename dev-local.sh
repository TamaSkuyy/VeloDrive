#!/usr/bin/env bash
#
# One command for local VeloDrive development.
#
#   ./dev-local.sh                 # infra (Postgres, Redis, Mailpit) + Go server + Vite
#   ./dev-local.sh --with-queue    # ...plus a queue worker
#   ./dev-local.sh --init          # first run: deps, key, migrate, seed
#   ./dev-local.sh --no-infra      # bring your own Postgres/Redis
#   ./dev-local.sh --stop          # stop containers and app processes
#   ./dev-local.sh laravel ...     # run a Laravel Go command without leaving this shell
#
# Containers are only used for infrastructure (PostgreSQL, Redis, Mailpit).
# The Go server and Vite run directly on the host for fast hot-reload.
set -euo pipefail

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
CYAN='\033[0;36m'
NC='\033[0m'

log()  { echo -e "${GREEN}[dev-local]${NC} $*"; }
warn() { echo -e "${YELLOW}[warn]${NC} $*"; }
err()  { echo -e "${RED}[error]${NC} $*"; }

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

COMPOSE_FILE="$ROOT/docker-compose.yml"
ENV_FILE="$ROOT/.env"
PROJECT_NAME="velodrive-dev"

usage() {
  cat <<'EOF'
Usage:
  ./dev-local.sh [--init] [--no-infra] [--with-queue] [--keep-infra]
  ./dev-local.sh --stop
  ./dev-local.sh laravel [args...]
  ./dev-local.sh go [args...]
  ./dev-local.sh npm [args...]
  ./dev-local.sh psql [args...]
  ./dev-local.sh test [args...]

Options:
  --init         Install dependencies, generate APP_KEY, migrate, and seed
  --no-infra     Do not start Postgres/Redis/Mailpit containers
  --with-queue   Start a Laravel queue worker alongside the server and Vite
  --keep-infra   Leave containers running when the script exits
  --stop         Stop containers and any app processes this script started
  -h, --help     Show this help

Default behaviour:
  1) Start PostgreSQL, Redis, and Mailpit with podman/docker
  2) Serve the Go + Inertia backend with Air on APP_PORT (default 8000)
  3) Serve Vite Plus hot-reload assets
  4) Stop app processes on Ctrl+C
EOF
}

# --- runtime ---------------------------------------------------------------

podman_works() {
  command -v podman >/dev/null 2>&1 && podman info >/dev/null 2>&1
}

docker_works() {
  command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1
}

if [ -n "${CONTAINER_RUNTIME:-}" ]; then
  RUNTIME="$CONTAINER_RUNTIME"
elif podman_works; then
  RUNTIME="podman"
elif docker_works; then
  RUNTIME="docker"
else
  RUNTIME=""
fi

case "$RUNTIME" in
  podman) COMPOSE_CMD="podman compose" ;;
  docker) COMPOSE_CMD="docker compose" ;;
  *) COMPOSE_CMD="" ;;
esac

dc() {
  ${COMPOSE_CMD} --env-file "$ENV_FILE" -p "$PROJECT_NAME" -f "$COMPOSE_FILE" "$@"
}

# --- go / node / laravel cli -----------------------------------------------

command -v go >/dev/null 2>&1 || { err "Go binary not found."; exit 1; }
command -v npm >/dev/null 2>&1 || { err "npm not found."; exit 1; }

if [ ! -w "${HOME:-/nonexistent}" ]; then
  export npm_config_cache="${ROOT}/.cache/npm"
  warn "HOME is not writable; using local npm cache at .cache/npm."
fi

run_laravel() {
  if command -v laravel >/dev/null 2>&1; then
    laravel "$@"
  else
    go run . "$@"
  fi
}

# --- env -------------------------------------------------------------------

if [ ! -f "$ENV_FILE" ]; then
  log ".env missing, copying from .env.example"
  cp "$ROOT/.env.example" "$ENV_FILE"
fi

get_env() {
  local key="$1" default="${2:-}" value
  value=$(grep -E "^${key}=" "$ENV_FILE" | tail -1 | cut -d '=' -f2- || true)
  value="${value%\"}"; value="${value#\"}"
  [ -z "$value" ] && echo "$default" || echo "$value"
}

DB_NAME="$(get_env DB_DATABASE velodrive)"
DB_USER="$(get_env DB_USERNAME velodrive)"
DB_PORT="$(get_env FORWARD_DB_PORT 5433)"
APP_PORT="$(get_env SERVER_PORT "$(get_env APP_PORT 8100)")"
MAILPIT_PORT="$(get_env FORWARD_MAILPIT_DASHBOARD_PORT 8026)"

# --- command proxying ------------------------------------------------------

if [ "$#" -gt 0 ]; then
  case "$1" in
    laravel|artisan|go|npm|psql|test)
      CMD="$1"; shift
      case "$CMD" in
        laravel|artisan) run_laravel "$@"; exit $? ;;
        go)              exec go "$@" ;;
        npm)             exec npm "$@" ;;
        test)            exec go test ./... "$@" ;;
        psql)
          [ -n "$COMPOSE_CMD" ] || { err "No container runtime available."; exit 1; }
          dc exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" "$@"
          exit $?
          ;;
      esac
      ;;
  esac
fi

# --- flags -----------------------------------------------------------------

INIT=false
NO_INFRA=false
WITH_QUEUE=false
KEEP_INFRA=false
STOP_ONLY=false
INFRA_STARTED=false

for arg in "$@"; do
  case "$arg" in
    --init) INIT=true ;;
    --no-infra) NO_INFRA=true ;;
    --with-queue) WITH_QUEUE=true ;;
    --keep-infra) KEEP_INFRA=true ;;
    --stop) STOP_ONLY=true ;;
    -h|--help) usage; exit 0 ;;
    *) err "Unknown option: $arg"; usage; exit 1 ;;
  esac
done

# --- process tracking ------------------------------------------------------

PID_FILE="$ROOT/.cache/dev-local.pids"

record_pid() {
  mkdir -p "$ROOT/.cache"
  echo "$1 $2" >> "$PID_FILE"
}

kill_recorded() {
  [ -f "$PID_FILE" ] || return 0
  while read -r pid name; do
    [ -n "${pid:-}" ] || continue
    if kill -0 "$pid" 2>/dev/null; then
      warn "Stopping ${name} (${pid}) ..."
      pkill -P "$pid" 2>/dev/null || true
      kill "$pid" 2>/dev/null || true
    fi
  done < "$PID_FILE"
  rm -f "$PID_FILE"
}

if [ "$STOP_ONLY" = true ]; then
  kill_recorded
  if [ -n "$COMPOSE_CMD" ]; then
    log "Stopping containers..."
    dc stop postgres redis mailpit >/dev/null 2>&1 || true
    dc down --remove-orphans >/dev/null 2>&1 || true
  fi
  log "Stopped."
  exit 0
fi

# --- infrastructure --------------------------------------------------------

wait_for_postgres() {
  local tries="${1:-60}"
  for _ in $(seq 1 "$tries"); do
    if dc exec -T postgres pg_isready -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1 \
      && dc exec -T postgres psql -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1" >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  return 1
}

if [ "$NO_INFRA" = false ]; then
  if [ -z "$COMPOSE_CMD" ]; then
    err "Neither podman nor docker found/reachable. Use --no-infra with your own Postgres."
    exit 1
  fi

  log "Starting Postgres, Redis, and Mailpit with ${RUNTIME} ..."
  dc up -d postgres redis mailpit
  INFRA_STARTED=true

  log "Waiting for PostgreSQL on 127.0.0.1:${DB_PORT} ..."
  if ! wait_for_postgres; then
    err "PostgreSQL did not become healthy. Check: ${COMPOSE_CMD} -f docker-compose.yml logs postgres"
    exit 1
  fi
else
  warn "Skipping containers (--no-infra). Using external services configured in .env."
fi

# --- init ------------------------------------------------------------------

if [ "$INIT" = true ]; then
  log "Downloading Go modules ..."
  go mod download

  log "Installing frontend dependencies ..."
  [ -d "$ROOT/node_modules" ] || npm install

  if ! grep -q '^APP_KEY=base64:' "$ENV_FILE"; then
    log "Generating application key ..."
    run_laravel key:generate
  fi

  log "Running migrations and seeders ..."
  run_laravel migrate --force
  run_laravel db:seed --force
fi

[ -d "$ROOT/node_modules" ] || { err "node_modules missing. Run: ./dev-local.sh --init"; exit 1; }

# --- run -------------------------------------------------------------------

cleanup() {
  warn "Stopping app processes ..."
  kill_recorded
  wait 2>/dev/null || true

  if [ "$INFRA_STARTED" = true ] && [ "$KEEP_INFRA" = false ]; then
    log "Stopping containers ..."
    dc stop postgres redis mailpit >/dev/null 2>&1 || true
  fi
  log "Stopped."
}

trap cleanup INT TERM EXIT

: > "$PID_FILE"

log "Starting Go server on http://localhost:${APP_PORT} ..."
npm run dev:server &
SERVER_PID=$!
record_pid "$SERVER_PID" "server"

log "Starting Vite dev server ..."
npm run dev:vite &
VITE_PID=$!
record_pid "$VITE_PID" "vite"

if [ "$WITH_QUEUE" = true ]; then
  log "Starting queue worker ..."
  npm run dev:queue &
  QUEUE_PID=$!
  record_pid "$QUEUE_PID" "queue"
fi

echo -e "${CYAN}----------------------------------------------${NC}"
echo -e "${CYAN}VeloDrive : http://localhost:${APP_PORT}${NC}"
echo -e "${CYAN}Health    : http://localhost:${APP_PORT}/up${NC}"
echo -e "${CYAN}Mailpit   : http://localhost:${MAILPIT_PORT}${NC}"
[ "$WITH_QUEUE" = true ] && echo -e "${CYAN}Queue     : worker running${NC}"
echo -e "${CYAN}Press Ctrl+C to stop${NC}"
echo -e "${CYAN}----------------------------------------------${NC}"

wait -n "$SERVER_PID" "$VITE_PID"
