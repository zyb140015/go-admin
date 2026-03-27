#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
FRONTEND_ROOT="$(cd "$PROJECT_ROOT/../go-admin-web" && pwd)"
COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yml"
ENV_FILE="$SCRIPT_DIR/.env"
ENV_EXAMPLE_FILE="$SCRIPT_DIR/docker-config.example"

usage() {
  cat <<'EOF'
Usage: ./deploy/docker-deploy.sh [command]

Commands:
  deploy   Build and start all services, then initialize admin data
  up       Build and start all services
  init     Run backend init-admin once
  logs     Show compose logs
  ps       Show compose status
  down     Stop compose services
EOF
}

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing required command: $1" >&2
    exit 1
  fi
}

require_file() {
  if [[ ! -f "$1" ]]; then
    echo "Missing required file: $1" >&2
    exit 1
  fi
}

compose() {
  docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" "$@"
}

require_command docker
require_file "$COMPOSE_FILE"
require_file "$ENV_EXAMPLE_FILE"

if [[ ! -d "$FRONTEND_ROOT" ]]; then
  echo "Missing frontend project directory: $FRONTEND_ROOT" >&2
  exit 1
fi

COMMAND="${1:-deploy}"

case "$COMMAND" in
  -h|--help|help)
    usage
    exit 0
    ;;
esac

if [[ ! -f "$ENV_FILE" ]]; then
  cp "$ENV_EXAMPLE_FILE" "$ENV_FILE"
  echo "Created $ENV_FILE from template. Please edit it and rerun." >&2
  exit 1
fi

case "$COMMAND" in
  deploy)
    compose up -d --build
    compose run --rm backend /app/init-admin
    compose ps
    ;;
  up)
    compose up -d --build
    compose ps
    ;;
  init)
    compose run --rm backend /app/init-admin
    ;;
  logs)
    compose logs -f
    ;;
  ps)
    compose ps
    ;;
  down)
    compose down
    ;;
  *)
    echo "Unknown command: $COMMAND" >&2
    usage >&2
    exit 1
    ;;
esac
