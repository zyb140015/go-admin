#!/usr/bin/env bash

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
readonly COMPOSE_FILE="$SCRIPT_DIR/docker-compose.yml"
readonly ENV_FILE="$SCRIPT_DIR/.env"
readonly DEFAULT_BACKUP_DIR="/opt/backups/go-admin/mysql"
readonly DEFAULT_RETENTION_DAYS=7
readonly TIMESTAMP="$(date +%F-%H%M%S)"

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Missing env file: $ENV_FILE" >&2
  exit 1
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "Missing required command: docker" >&2
  exit 1
fi

set -a
source "$ENV_FILE"
set +a

readonly BACKUP_DIR="${BACKUP_DIR:-$DEFAULT_BACKUP_DIR}"
readonly BACKUP_RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-$DEFAULT_RETENTION_DAYS}"
readonly BACKUP_FILE="$BACKUP_DIR/${MYSQL_DATABASE}-${TIMESTAMP}.sql.gz"

mkdir -p "$BACKUP_DIR"

cd "$PROJECT_ROOT"

docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" exec -T mysql \
  sh -c 'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction --quick --databases "$MYSQL_DATABASE"' \
  | gzip > "$BACKUP_FILE"

find "$BACKUP_DIR" -type f -name '*.sql.gz' -mtime +"$BACKUP_RETENTION_DAYS" -delete

echo "Backup created: $BACKUP_FILE"
