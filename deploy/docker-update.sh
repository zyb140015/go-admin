#!/usr/bin/env bash

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly BACKEND_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
readonly FRONTEND_ROOT="$(cd "$BACKEND_ROOT/../go-admin-web" && pwd)"
readonly DEFAULT_DEPLOY_USER="ubuntu"
readonly DEFAULT_DEPLOY_ROOT="/opt"
readonly REMOTE_TMP_DIR="/tmp/go-admin-update"

usage() {
  cat <<'EOF'
Usage: DEPLOY_HOST=<server-ip-or-domain> [DEPLOY_USER=ubuntu] [DEPLOY_ROOT=/opt] ./deploy/docker-update.sh

Required environment:
  DEPLOY_HOST   Remote server IP or domain

Optional environment:
  DEPLOY_USER   Remote SSH user, default: ubuntu
  DEPLOY_ROOT   Remote deploy root, default: /opt

This script uploads go-admin and go-admin-web, preserves deploy/.env on the server,
and runs ./deploy/docker-deploy.sh up remotely.
EOF
}

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing required command: $1" >&2
    exit 1
  fi
}

require_dir() {
  if [[ ! -d "$1" ]]; then
    echo "Missing required directory: $1" >&2
    exit 1
  fi
}

require_command ssh
require_command scp
require_command tar
require_dir "$BACKEND_ROOT"
require_dir "$FRONTEND_ROOT"

if [[ "${1:-}" =~ ^(-h|--help|help)$ ]]; then
  usage
  exit 0
fi

readonly DEPLOY_HOST="${DEPLOY_HOST:-}"
readonly DEPLOY_USER="${DEPLOY_USER:-$DEFAULT_DEPLOY_USER}"
readonly DEPLOY_ROOT="${DEPLOY_ROOT:-$DEFAULT_DEPLOY_ROOT}"
readonly SSH_TARGET="$DEPLOY_USER@$DEPLOY_HOST"
readonly BACKEND_ARCHIVE="/tmp/go-admin-update-backend.tar.gz"
readonly FRONTEND_ARCHIVE="/tmp/go-admin-update-frontend.tar.gz"
readonly REMOTE_BACKEND_ARCHIVE="$REMOTE_TMP_DIR/go-admin.tar.gz"
readonly REMOTE_FRONTEND_ARCHIVE="$REMOTE_TMP_DIR/go-admin-web.tar.gz"

if [[ -z "$DEPLOY_HOST" ]]; then
  usage >&2
  exit 1
fi

COPYFILE_DISABLE=1 tar --exclude='.DS_Store' --exclude='go-admin/uploads' --exclude='go-admin/deploy/.env' --exclude='._*' -czf "$BACKEND_ARCHIVE" -C "$(dirname "$BACKEND_ROOT")" "$(basename "$BACKEND_ROOT")"
COPYFILE_DISABLE=1 tar --exclude='.DS_Store' --exclude='go-admin-web/node_modules' --exclude='go-admin-web/dist' --exclude='go-admin-web/._*' --exclude='._*' -czf "$FRONTEND_ARCHIVE" -C "$(dirname "$FRONTEND_ROOT")" "$(basename "$FRONTEND_ROOT")"

ssh "$SSH_TARGET" "mkdir -p '$REMOTE_TMP_DIR'"
scp "$BACKEND_ARCHIVE" "$SSH_TARGET:$REMOTE_BACKEND_ARCHIVE"
scp "$FRONTEND_ARCHIVE" "$SSH_TARGET:$REMOTE_FRONTEND_ARCHIVE"

ssh "$SSH_TARGET" "set -euo pipefail; ENV_BACKUP='$REMOTE_TMP_DIR/deploy.env.bak'; if [ -f '$DEPLOY_ROOT/go-admin/deploy/.env' ]; then cp '$DEPLOY_ROOT/go-admin/deploy/.env' \"$ENV_BACKUP\"; fi; rm -rf '$DEPLOY_ROOT/go-admin' '$DEPLOY_ROOT/go-admin-web'; tar -xzf '$REMOTE_BACKEND_ARCHIVE' -C '$DEPLOY_ROOT'; tar -xzf '$REMOTE_FRONTEND_ARCHIVE' -C '$DEPLOY_ROOT'; if [ -f \"$ENV_BACKUP\" ]; then cp \"$ENV_BACKUP\" '$DEPLOY_ROOT/go-admin/deploy/.env'; fi; chmod +x '$DEPLOY_ROOT/go-admin/deploy/docker-deploy.sh'; cd '$DEPLOY_ROOT/go-admin' && ./deploy/docker-deploy.sh up"

echo "Update finished: https://$DEPLOY_HOST"
