#!/usr/bin/env bash
# Rebuild the PurpleSpider images from this checkout and redeploy the stack.
#
# Usage:
#   scripts/rebuild-deploy.sh [--no-cache] [--wipe-db [--yes]] [--timeout SECONDS]
#
#   --no-cache   rebuild every image layer and pull newer base images
#   --wipe-db    DELETE the PostgreSQL volume, so the stack starts on an empty
#                database (the data, keys and skills volumes are kept)
#   --yes        skip the --wipe-db confirmation (required without a terminal)
#   --timeout    seconds to wait for the app to become healthy (default: 180)
#   -h, --help   show this help
#
# All volumes are kept by default. The running stack is left alone if the build fails.
set -euo pipefail
cd "$(dirname "$0")/.."

usage() { sed -n '2,14p' scripts/rebuild-deploy.sh | sed -E 's/^# ?//'; }
die() { echo "error: $*" >&2; exit 1; }

NO_CACHE=0
WIPE_DB=0
YES=0
TIMEOUT=180
while [ $# -gt 0 ]; do
  case "$1" in
    --no-cache) NO_CACHE=1; shift ;;
    --wipe-db) WIPE_DB=1; shift ;;
    --yes) YES=1; shift ;;
    --timeout) [ $# -ge 2 ] || die "--timeout needs a value"; TIMEOUT=$2; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done
case "$TIMEOUT" in ''|*[!0-9]*) die "--timeout must be a whole number of seconds" ;; esac

docker info >/dev/null 2>&1 || die "Docker is not running"
CONFIG=$(docker compose config) || die "invalid Compose configuration (check .env)"
PROJECT=$(printf '%s\n' "$CONFIG" | sed -n 's/^name: //p')
[ -n "$PROJECT" ] || die "could not determine the Compose project name"
echo "==> Compose project: $PROJECT"

# Volume names follow the project name, so look the volume up by its labels.
DB_VOLUME=$(docker volume ls -q \
  --filter "label=com.docker.compose.project=$PROJECT" \
  --filter "label=com.docker.compose.volume=pgdata")

if [ "$WIPE_DB" -eq 1 ] && [ -n "$DB_VOLUME" ] && [ "$YES" -eq 0 ]; then
  [ -t 0 ] || die "--wipe-db would delete volume $DB_VOLUME; add --yes to confirm"
  printf 'Permanently delete database volume %s? Type its name to confirm: ' "$DB_VOLUME"
  read -r answer
  [ "$answer" = "$DB_VOLUME" ] || die "not confirmed, nothing changed"
fi

echo "==> Building images"
if [ "$NO_CACHE" -eq 1 ]; then
  docker compose build --no-cache --pull
else
  docker compose build
fi

if [ "$WIPE_DB" -eq 1 ]; then
  echo "==> Stopping the stack"
  docker compose down
  if [ -n "$DB_VOLUME" ]; then
    echo "==> Deleting database volume $DB_VOLUME"
    docker volume rm "$DB_VOLUME"
  fi
fi

echo "==> Deploying"
docker compose up -d --force-recreate

echo "==> Waiting up to ${TIMEOUT}s for the app to become healthy"
deadline=$((SECONDS + TIMEOUT))
status=unknown
while :; do
  id=$(docker compose ps -aq purplespider)
  [ -z "$id" ] || status=$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$id" 2>/dev/null || echo unknown)
  [ "$status" != healthy ] || break
  if [ "$SECONDS" -ge "$deadline" ]; then
    docker compose ps -a >&2
    # The setup token claims the instance: keep it out of captured output.
    docker compose logs --tail 40 purplespider 2>&1 | sed -E 's/(etup token[^:]*: ).*/\1<redacted>/' >&2
    die "the app is not healthy after ${TIMEOUT}s (status: $status)"
  fi
  sleep 3
done

docker compose ps
echo "==> Healthy: http://127.0.0.1:8787"
if docker compose logs purplespider 2>&1 | grep -q 'Setup token for the /setup page'; then
  echo "==> No admin password is set. Get the setup token with:"
  echo "    docker compose logs purplespider | grep 'Setup token'"
fi
