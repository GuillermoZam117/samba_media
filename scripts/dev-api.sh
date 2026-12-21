#!/usr/bin/env bash
# Run the API locally against the development PostgreSQL (127.0.0.1:55432).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

export APP_ENV="${APP_ENV:-development}"
export HTTP_ADDR="${HTTP_ADDR:-127.0.0.1:18081}"
export POSTGRES_DEV_PORT="${POSTGRES_DEV_PORT:-55432}"
export POSTGRES_DB="${POSTGRES_DB:-samba_media}"
export APP_DB_PASSWORD="${APP_DB_PASSWORD:-samba_app_dev_password}"
export DATABASE_URL="${DATABASE_URL:-postgres://samba_app:${APP_DB_PASSWORD}@127.0.0.1:${POSTGRES_DEV_PORT}/${POSTGRES_DB}?sslmode=disable}"
export JWT_SIGNING_KEY="${JWT_SIGNING_KEY:-dev-only-jwt-signing-key-change-me-0123456789}"
export REQUIRE_ADMIN_MFA="${REQUIRE_ADMIN_MFA:-true}"

exec go run ./cmd/api "$@"
