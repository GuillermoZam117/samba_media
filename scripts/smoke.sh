#!/usr/bin/env bash
# Smoke test for the Samba Media API. Uses a running API at API_URL or starts
# the local binary against the dev database (requires `make bootstrap`).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

API_URL="${API_URL:-http://127.0.0.1:18081}"
TMP_DIR="$(mktemp -d)"
API_PID=""
cleanup() {
  if [[ -n "${API_PID}" ]]; then
    kill "${API_PID}" 2>/dev/null || true
    wait "${API_PID}" 2>/dev/null || true
  fi
  rm -rf "${TMP_DIR}"
}
trap cleanup EXIT

if ! curl -fsS -o /dev/null --max-time 2 "${API_URL}/healthz" 2>/dev/null; then
  if [[ "${SMOKE_START_API:-1}" != "1" ]]; then
    echo "API is not reachable at ${API_URL} and SMOKE_START_API != 1" >&2
    exit 1
  fi
  echo "==> Starting local API for smoke on ${API_URL}"
  HTTP_ADDR="${API_URL#http://}" go build -o "${TMP_DIR}/api" ./cmd/api
  POSTGRES_DEV_PORT="${POSTGRES_DEV_PORT:-55432}"
  POSTGRES_DB="${POSTGRES_DB:-samba_media}"
  APP_DB_PASSWORD="${APP_DB_PASSWORD:-samba_app_dev_password}"
  APP_ENV="${APP_ENV:-development}" \
  HTTP_ADDR="${API_URL#http://}" \
  DATABASE_URL="${DATABASE_URL:-postgres://samba_app:${APP_DB_PASSWORD}@127.0.0.1:${POSTGRES_DEV_PORT}/${POSTGRES_DB}?sslmode=disable}" \
  JWT_SIGNING_KEY="${JWT_SIGNING_KEY:-dev-only-jwt-signing-key-change-me-0123456789}" \
  REQUIRE_ADMIN_MFA="${REQUIRE_ADMIN_MFA:-true}" \
  "${TMP_DIR}/api" >"${TMP_DIR}/api.log" 2>&1 &
  API_PID=$!
  for _ in $(seq 1 50); do
    if curl -fsS -o /dev/null --max-time 1 "${API_URL}/healthz" 2>/dev/null; then
      break
    fi
    if ! kill -0 "${API_PID}" 2>/dev/null; then
      echo "API exited during startup:" >&2
      cat "${TMP_DIR}/api.log" >&2
      exit 1
    fi
    sleep 0.2
  done
  if ! curl -fsS -o /dev/null --max-time 2 "${API_URL}/healthz" 2>/dev/null; then
    echo "API did not become healthy; log:" >&2
    cat "${TMP_DIR}/api.log" >&2
    exit 1
  fi
fi

PASS=0
FAIL=0
ok() { PASS=$((PASS + 1)); echo "PASS $1"; }
ko() { FAIL=$((FAIL + 1)); echo "FAIL $1: $2" >&2; }

# request METHOD PATH [TOKEN] [JSON_BODY] -> writes body to $TMP_DIR/body and echoes status
request() {
  local method="$1" path="$2" token="${3:-}" data="${4:-}"
  local args=(-sS -o "${TMP_DIR}/body" -w '%{http_code}' -X "${method}" "${API_URL}${path}")
  if [[ -n "${token}" ]]; then
    args+=(-H "Authorization: Bearer ${token}")
  fi
  if [[ -n "${data}" ]]; then
    args+=(-H "Content-Type: application/json" --data "${data}")
  fi
  curl "${args[@]}"
}

expect_status() {
  local label="$1" got="$2" want="$3"
  if [[ "${got}" == "${want}" ]]; then ok "${label}"; else ko "${label}" "status=${got} want=${want} body=$(head -c 300 "${TMP_DIR}/body" 2>/dev/null || true)"; fi
}

expect_jq() {
  local label="$1" expr="$2" want="$3"
  local got
  got="$(jq -r "${expr}" "${TMP_DIR}/body" 2>/dev/null || echo "__jq_error__")"
  if [[ "${got}" == "${want}" ]]; then ok "${label}"; else ko "${label}" "jq ${expr} = ${got}, want ${want}"; fi
}

status="$(request GET /healthz)"
expect_status "SMK healthz 200" "${status}" "200"
expect_jq "SMK healthz payload" '.status + ":" + .service' "ok:samba-media-api"

status="$(request GET /readyz)"
expect_status "SMK readyz 200" "${status}" "200"
expect_jq "SMK readyz database/role" '.status + ":" + .database + ":" + .role' "ready:ok:samba_app"

status="$(request GET /v1/auth/me)"
expect_status "SMK me without token 401" "${status}" "401"
expect_jq "SMK me without token code" '.error.code' "unauthorized"

status="$(request POST /v1/auth/login "" "{\"email\":\"operator-a@samba.test\",\"password\":\"${SEED_PASSWORD:-DemoPass123!}\"}")"
expect_status "SMK login operator-a 200" "${status}" "200"
expect_jq "SMK login active client" '.activeClientId' "11111111-1111-4111-8111-111111111111"
expect_jq "SMK login role" '.role' "operator"
expect_jq "SMK login permissions" '(.permissions | index("projects:read") != null) and (.permissions | index("clients:write") == null)' "true"
TOKEN="$(jq -r '.accessToken // empty' "${TMP_DIR}/body")"
if [[ -n "${TOKEN}" ]]; then ok "SMK login issued access token"; else ko "SMK login issued access token" "empty token"; fi

status="$(request GET /v1/auth/me "${TOKEN}")"
expect_status "SMK me with token 200" "${status}" "200"
expect_jq "SMK me identity" '.user.email + ":" + .activeClientId' "operator-a@samba.test:11111111-1111-4111-8111-111111111111"

status="$(request GET /v1/projects "${TOKEN}")"
expect_status "SMK list projects 200" "${status}" "200"
expect_jq "SMK list projects tenant A" '(.projects | length == 2) and ([.projects[].clientId] | unique == ["11111111-1111-4111-8111-111111111111"])' "true"

status="$(request GET /v1/projects/aaaaaaaa-1111-4111-8111-111111111111 "${TOKEN}")"
expect_status "SMK get project A1 200" "${status}" "200"
expect_jq "SMK get project A1 name" '.name' "Proyecto Norte"

status="$(request GET /v1/projects/aaaaaaaa-3333-4333-8333-333333333333 "${TOKEN}")"
expect_status "SMK cross-tenant project 403" "${status}" "403"
expect_jq "SMK cross-tenant project code" '.error.code' "forbidden"

status="$(request GET /v1/projects/00000000-0000-4000-8000-0000000000ff "${TOKEN}")"
expect_status "SMK unknown project 404" "${status}" "404"
expect_jq "SMK unknown project code" '.error.code' "not_found"

status="$(request GET /v1/devices "${TOKEN}")"
expect_status "SMK list devices 200" "${status}" "200"
expect_jq "SMK list devices tenant A" '([.devices[].id] | index("dddddddd-1111-4111-8111-111111111111") != null) and (.devices | all(.clientId == "11111111-1111-4111-8111-111111111111"))' "true"

status="$(request POST /v1/auth/logout "${TOKEN}")"
expect_status "SMK logout 204" "${status}" "204"

status="$(request GET /v1/auth/me "${TOKEN}")"
expect_status "SMK me after logout 401" "${status}" "401"

status="$(request POST /v1/auth/login "" "{\"email\":\"admin-a@samba.test\",\"password\":\"${SEED_PASSWORD:-DemoPass123!}\"}")"
expect_status "SMK admin-a login 200" "${status}" "200"
expect_jq "SMK admin-a MFA challenge" '.mfaRequired == true and (.mfaToken | length > 20) and (.accessToken == null)' "true"

if go run ./cmd/openapi-check >"${TMP_DIR}/openapi.log" 2>&1; then
  ok "SMK OpenAPI validation + baseline compatibility"
else
  ko "SMK OpenAPI validation + baseline compatibility" "$(cat "${TMP_DIR}/openapi.log")"
fi

echo "==> Smoke summary: PASS=${PASS} FAIL=${FAIL}"
if [[ "${FAIL}" -ne 0 ]]; then
  exit 1
fi
