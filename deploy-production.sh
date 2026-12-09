#!/usr/bin/env bash
#
# VeloDrive — production deployment.
#
#   ./deploy-production.sh            # build image and deploy
#   ./deploy-production.sh --build    # rebuild image without cache
#   ./deploy-production.sh --status   # containers + health
#   ./deploy-production.sh --logs app # follow logs (app|queue|scheduler|db|redis|edge)
#   ./deploy-production.sh --rollback # return to the previous image
#   ./deploy-production.sh --down     # stop the stack (data is kept)
#
# Design notes:
#  - The single image holds the compiled Go binary, views, and built Vite assets.
#    Rollback is therefore a tag swap, not a file restore.
#  - Every deploy takes a PostgreSQL dump before migrating.
#  - A single deploy runs at a time (flock) so concurrent migrations cannot race.
set -euo pipefail

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
CYAN='\033[0;36m'
NC='\033[0m'

log()     { echo -e "${GREEN}[DEPLOY]${NC} $*"; }
warn()    { echo -e "${YELLOW}[warn]${NC} $*"; }
err()     { echo -e "${RED}[error]${NC} $*"; }
success() { echo -e "${GREEN}[ok]${NC} $*"; }

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

PROJECT_NAME="velodrive-prod"
COMPOSE_FILE="docker-compose.prod.yml"
ENV_FILE=".env.prod"
IMAGE_APP="velodrive-app"
BACKUP_DIR="backups"
LOCK_FILE="/tmp/${PROJECT_NAME}-deploy.lock"

usage() {
  cat <<'EOF'
Usage: ./deploy-production.sh [option]

  (none)        Build image and deploy
  --build       Rebuild image from scratch (no cache)
  --seed        Also run seeders (first deploy only)
  --status      Show containers and health endpoints
  --logs [svc]  Follow logs (app, queue, scheduler, db, redis, edge)
  --rollback    Redeploy the previous image tag
  --down        Stop the stack; database and storage volumes are kept
  --dry-run     Print the plan without changing anything
  -h, --help    Show this help

Requires .env.prod next to this script. Start from .env.prod.example.
EOF
}

# --- arguments -------------------------------------------------------------

ACTION="deploy"
FORCE=false
DRY=false
SEED=false
LOG_SERVICE=""

for arg in "$@"; do
  case "$arg" in
    --build) FORCE=true ;;
    --seed) SEED=true ;;
    --status) ACTION="status" ;;
    --logs) ACTION="logs" ;;
    --rollback) ACTION="rollback" ;;
    --down) ACTION="down" ;;
    --dry-run) DRY=true ;;
    -h|--help) usage; exit 0 ;;
    app|queue|scheduler|db|redis|edge) LOG_SERVICE="$arg" ;;
    *) err "Unknown option: $arg"; usage; exit 1 ;;
  esac
done

# --- runtime ---------------------------------------------------------------

podman_works() { command -v podman >/dev/null 2>&1 && podman info >/dev/null 2>&1; }
docker_works() { command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; }

RUNTIME=""
COMPOSE_CMD=""
if [ "$DRY" != true ]; then
  if [ -n "${CONTAINER_RUNTIME:-}" ]; then
    RUNTIME="$CONTAINER_RUNTIME"
  elif podman_works; then
    RUNTIME="podman"
  elif docker_works; then
    RUNTIME="docker"
  else
    err "No working container runtime found."
    exit 1
  fi

  case "$RUNTIME" in
    podman) COMPOSE_CMD="podman compose" ;;
    docker) COMPOSE_CMD="docker compose" ;;
  esac
fi

if [ ! -w "${HOME:-/nonexistent}" ]; then
  export DOCKER_CONFIG="${ROOT}/.cache/docker"
  mkdir -p "$DOCKER_CONFIG"
fi

dc() {
  ${COMPOSE_CMD} --env-file "$ENV_FILE" -p "$PROJECT_NAME" -f "$COMPOSE_FILE" "$@"
}

get_env() {
  local key="$1" default="${2:-}" value
  [ -f "$ENV_FILE" ] || { echo "$default"; return 0; }
  value=$(grep -E "^${key}=" "$ENV_FILE" | tail -1 | cut -d '=' -f2- || true)
  value="${value%\"}"; value="${value#\"}"
  [ -z "$value" ] && echo "$default" || echo "$value"
}

# --- guards ----------------------------------------------------------------

if [ "$ACTION" != "status" ] && [ "$ACTION" != "logs" ] && [ "$DRY" != true ]; then
  if [ ! -f "$ENV_FILE" ]; then
    err "$ENV_FILE not found. Start from: cp .env.prod.example .env.prod"
    exit 1
  fi

  if [ -z "$(get_env APP_KEY)" ]; then
    err "APP_KEY is empty in $ENV_FILE."
    warn "Generate one with: ./dev-local.sh laravel key:generate --show"
    exit 1
  fi

  if [ "$(get_env APP_DEBUG)" = "true" ]; then
    err "APP_DEBUG=true in production leaks stack traces to users."
    exit 1
  fi

  if [ "$(get_env DB_PASSWORD)" = "change-me" ] || [[ "$(get_env DATABASE_URL)" == *"change-me"* ]]; then
    err "Database password in $ENV_FILE is still the example value."
    exit 1
  fi
fi

acquire_lock() {
  exec 9>"$LOCK_FILE"
  if ! flock -n 9; then
    err "Another deploy is running (lock: $LOCK_FILE)."
    warn "If no deploy is running: rm -f $LOCK_FILE"
    exit 1
  fi
  success "Deploy lock acquired"
}

# --- helpers ---------------------------------------------------------------

EDGE_PORT="$(get_env EDGE_PORT 8095)"
DB_NAME="$(get_env DB_DATABASE velodrive)"
DB_USER="$(get_env DB_USERNAME velodrive)"

db_running() {
  [ -n "$(dc ps -q db 2>/dev/null || true)" ]
}

wait_for_db() {
  log "Waiting for PostgreSQL ..."
  for _ in $(seq 1 60); do
    if dc exec -T db pg_isready -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1 \
      && dc exec -T db psql -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1" >/dev/null 2>&1; then
      success "PostgreSQL ready"
      return 0
    fi
    sleep 2
  done
  err "PostgreSQL did not become ready."
  return 1
}

backup_database() {
  if ! db_running; then
    warn "No database container yet (first deploy?) — skipping backup."
    return 0
  fi

  mkdir -p "$BACKUP_DIR"
  local file="$BACKUP_DIR/${DB_NAME}_$(date +%Y%m%d_%H%M%S).sql.gz"

  log "Backing up the database → $file"
  if dc exec -T db pg_dump -U "$DB_USER" "$DB_NAME" | gzip > "$file"; then
    success "Backup written ($(du -h "$file" | cut -f1))"
  else
    err "Database backup failed — aborting before anything is changed."
    rm -f "$file"
    exit 1
  fi

  # Keep the last ten dumps so the disk does not fill silently.
  ls -1t "$BACKUP_DIR"/*.sql.gz 2>/dev/null | tail -n +11 | xargs -r rm -f
}

tag_previous_images() {
  if ${RUNTIME} image inspect "${IMAGE_APP}:prod" >/dev/null 2>&1; then
    ${RUNTIME} tag "${IMAGE_APP}:prod" "${IMAGE_APP}:prev"
  fi
}

health_check() {
  local url="http://127.0.0.1:${EDGE_PORT}/up"
  log "Health check: $url"

  for _ in $(seq 1 30); do
    if curl -fsS -m 5 "$url" >/dev/null 2>&1; then
      success "VeloDrive healthy through the edge proxy"
      return 0
    fi
    sleep 2
  done

  err "Health check failed."
  warn "Inspect with: ${COMPOSE_CMD} -p ${PROJECT_NAME} -f ${COMPOSE_FILE} logs --tail=50"
  return 1
}

# --- actions ---------------------------------------------------------------

show_status() {
  dc ps
  echo
  for path in /healthz /up; do
    printf '%s → ' "http://127.0.0.1:${EDGE_PORT}${path}"
    curl -fsS -m 5 "http://127.0.0.1:${EDGE_PORT}${path}" >/dev/null 2>&1 && echo "ok" || echo "unreachable"
  done
}

do_deploy() {
  if [ "$DRY" = true ]; then
    [ -f "$ENV_FILE" ] || warn "$ENV_FILE not found yet (create from .env.prod.example before running)."
    cat <<EOF
Plan (dry run):
  1. Tag current ${IMAGE_APP}:prod as :prev
  2. Build ${IMAGE_APP}:prod $( [ "$FORCE" = true ] && echo "(no cache)" )
  3. Start db and redis, wait for PostgreSQL
  4. Dump ${DB_NAME} to ${BACKUP_DIR}/
  5. Run migrations in a one-off container (migrate --force)
  6. Start full stack (db, redis, app, queue, scheduler, edge)
  7. Check http://127.0.0.1:${EDGE_PORT}/up
EOF
    return 0
  fi

  acquire_lock

  local started
  started=$(date +%s)

  tag_previous_images
  backup_database

  log "Building image ..."
  if [ "$FORCE" = true ]; then
    dc build --no-cache app
  else
    dc build app
  fi

  log "Starting database and redis ..."
  dc up -d db redis
  wait_for_db

  log "Running migrations ..."
  dc run --rm --no-deps app migrate --force

  if [ "$SEED" = true ]; then
    log "Running seeders ..."
    dc run --rm --no-deps app db:seed --force
  fi

  log "Starting the stack ..."
  dc up -d --remove-orphans

  health_check

  local elapsed=$(( $(date +%s) - started ))
  echo
  success "Deployed in ${elapsed}s"
  echo "  Status : ./deploy-production.sh --status"
  echo "  Logs   : ./deploy-production.sh --logs app"
  echo "  Undo   : ./deploy-production.sh --rollback"
}

do_rollback() {
  if ! ${RUNTIME} image inspect "${IMAGE_APP}:prev" >/dev/null 2>&1; then
    err "No previous image for ${IMAGE_APP}."
    exit 1
  fi

  acquire_lock
  warn "Rolling back to the previous image ..."

  ${RUNTIME} tag "${IMAGE_APP}:prev" "${IMAGE_APP}:prod"

  dc up -d --no-build --remove-orphans
  health_check

  success "Rolled back"
  warn "The database was NOT rolled back: migrations already applied stay applied."
}

case "$ACTION" in
  deploy)   do_deploy ;;
  rollback) do_rollback ;;
  status)   show_status ;;
  logs)     dc logs -f --tail=100 ${LOG_SERVICE:-} ;;
  down)     dc down ;;
esac
