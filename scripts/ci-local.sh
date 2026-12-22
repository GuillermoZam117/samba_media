#!/usr/bin/env bash
# CI/CD local: orquesta el pipeline completo (gofmt, vet, OpenAPI, unit, integration, smoke).
# Requiere PostgreSQL dev de `make bootstrap` (127.0.0.1:55432).
# Uso: ./scripts/ci-local.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "==> CI local: lint, vet, OpenAPI, unit y integration"
./scripts/validate.sh
echo "==> CI local: smoke"
./scripts/smoke.sh
echo "CI local: PASS (lint, vet, OpenAPI, unit, integration, smoke)"
