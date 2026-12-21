#!/usr/bin/env bash
# Regenerate the typed OpenAPI client and verify contract compatibility.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

OAPI_CODEGEN_VERSION="${OAPI_CODEGEN_VERSION:-v2.9.0}"

echo "==> Generating Go client from openapi/v1.yaml (oapi-codegen ${OAPI_CODEGEN_VERSION})"
go run "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${OAPI_CODEGEN_VERSION}" \
  -config oapi-codegen.yaml openapi/v1.yaml

echo "==> Validating OpenAPI spec, examples and baseline compatibility"
go run ./cmd/openapi-check
