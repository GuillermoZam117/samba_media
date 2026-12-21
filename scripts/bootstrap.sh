#!/usr/bin/env bash
# Bootstrap local development: PostgreSQL (Compose), migrations, samba_app login and seed.
# Safe to re-run; never touches containers outside project samba-media-dev.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

export POSTGRES_USER="${POSTGRES_USER:-postgres}"
export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-postgres}"
export POSTGRES_DB="${POSTGRES_DB:-samba_media}"
export POSTGRES_DEV_PORT="${POSTGRES_DEV_PORT:-55432}"
export APP_DB_PASSWORD="${APP_DB_PASSWORD:-samba_app_dev_password}"
export APP_ENV="${APP_ENV:-development}"

ADMIN_DSN="${MIGRATE_DATABASE_URL:-postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@127.0.0.1:${POSTGRES_DEV_PORT}/${POSTGRES_DB}?sslmode=disable}"
SEED_DSN="${SEED_DATABASE_URL:-${ADMIN_DSN}}"

echo "==> Starting PostgreSQL (project samba-media-dev, loopback 127.0.0.1:${POSTGRES_DEV_PORT})"
docker compose -p samba-media-dev -f deploy/compose/compose.dev.yml up -d --wait postgres

echo "==> Applying migrations and enabling samba_app login"
go run ./cmd/migrate -dsn "${ADMIN_DSN}" -ensure-app-login -app-password "${APP_DB_PASSWORD}"

echo "==> Applying deterministic dev seed (refuses APP_ENV=production)"
APP_ENV="${APP_ENV}" go run ./cmd/seed -dsn "${SEED_DSN}"

echo "==> Bootstrap OK"
echo "    PostgreSQL: 127.0.0.1:${POSTGRES_DEV_PORT} db=${POSTGRES_DB} user=${POSTGRES_USER}"
echo "    API app role: samba_app (NOSUPERUSER/NOBYPASSRLS)"
echo "    Next: make api  (or make smoke to auto-start API and run smoke checks)"
