#!/usr/bin/env bash
# Full local validation: formatting, vet, OpenAPI contract, unit and integration tests.
# Requires PostgreSQL from `make bootstrap` (127.0.0.1:55432) for integration tests.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "==> gofmt check"
UNFORMATTED="$(find . -path ./references -prune -o -name '*.go' -print0 | xargs -0 gofmt -l)"
if [[ -n "${UNFORMATTED}" ]]; then
  echo "gofmt required for:" >&2
  echo "${UNFORMATTED}" >&2
  exit 1
fi

echo "==> go vet"
go vet ./...
go vet -tags=integration ./...

echo "==> OpenAPI validation and compatibility"
go run ./cmd/openapi-check

echo "==> Unit tests"
go test -count=1 ./...

echo "==> Integration + contract tests (real PostgreSQL, -p 1 to serialize cluster-wide role changes)"
if ! docker ps --format '{{.Names}}' 2>/dev/null | grep -qx 'samba-media-dev-postgres'; then
  echo "PostgreSQL dev container samba-media-dev-postgres is not running; run 'make bootstrap' first." >&2
  exit 1
fi
go test -tags=integration -p 1 -count=1 ./...

# The integration suite creates temporary databases and re-keys the cluster-wide
# samba_app role with random passwords. Restore the dev login so `make api` and
# `make smoke` keep working right after validation.
echo "==> Restoring dev samba_app login (role is cluster-wide)"
POSTGRES_USER="${POSTGRES_USER:-postgres}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-postgres}"
POSTGRES_DB="${POSTGRES_DB:-samba_media}"
POSTGRES_DEV_PORT="${POSTGRES_DEV_PORT:-55432}"
APP_DB_PASSWORD="${APP_DB_PASSWORD:-samba_app_dev_password}"
ADMIN_DSN="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@127.0.0.1:${POSTGRES_DEV_PORT}/${POSTGRES_DB}?sslmode=disable"
go run ./cmd/migrate -dsn "${ADMIN_DSN}" -ensure-app-login -app-password "${APP_DB_PASSWORD}" >/dev/null

echo "==> Validation OK"
