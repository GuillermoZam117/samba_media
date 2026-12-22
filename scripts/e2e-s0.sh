#!/usr/bin/env bash
# E2E del Sprint S0: 4 casos.
# Requiere PostgreSQL dev (make bootstrap) y la API en 127.0.0.1:18081 (o corre 'make api').
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

API_URL="${API_URL:-http://127.0.0.1:18081}"
if ! curl -fsS -o /dev/null --max-time 2 "${API_URL}/healthz" 2>/dev/null; then
  echo "API no responde en ${API_URL}; levanta el entorno con 'make api' (o 'make bootstrap' + 'make api')." >&2
  exit 1
fi
TMP_DIR="$(mktemp -d)"
PASS=0
FAIL=0
ok() { PASS=$((PASS+1)); echo "PASS $1"; }
ko() { FAIL=$((FAIL+1)); echo "FAIL $1: $2" >&2; }
check() { if [[ "$2" == "$3" ]]; then ok "$1"; else ko "$1" "got=$2 want=$3"; fi; }

req() { # req METHOD PATH [TOKEN] [JSON_BODY]
  local method="$1" path="$2" token="${3:-}" data="${4:-}"
  local args=(-sS -o "${TMP_DIR}/body" -w '%{http_code}' -X "$method" "${API_URL}${path}")
  if [[ -n "$token" ]]; then args+=(-H "Authorization: Bearer ${token}"); fi
  if [[ -n "$data" ]]; then args+=(-H "Content-Type: application/json" --data "$data"); fi
  curl "${args[@]}"
}

# ---------- E2E-S0-001-01: un "PR" de prueba recrea lint, unit, integration y smoke ----------
echo "==> E2E-S0-001-01: pipeline completo (ci-local)"
if ./scripts/ci-local.sh >/dev/null 2>&1; then ok "E2E-S0-001-01 pipeline completo en verde"; else ko "E2E-S0-001-01" "ci-local.sh falló"; fi

# ---------- E2E-S0-002-01: usuario del tenant A no ve recursos de tenant B ----------
echo "==> E2E-S0-002-01: aislamiento entre tenants"
status="$(req POST /v1/auth/login "" "{\"email\":\"operator-a@samba.test\",\"password\":\"${SEED_PASSWORD:-DemoPass123!}\"}")"
check "E2E-S0-002-01 login operator-a (200)" "$status" "200"
TOKEN="$(jq -r '.accessToken // empty' "${TMP_DIR}/body")"
if [[ -z "${TOKEN}" ]]; then ko "E2E-S0-002-01" "login sin accessToken"; fi
status="$(req GET /v1/projects "${TOKEN}")"
IDS="$(jq -r '.projects[].id' "${TMP_DIR}/body")"
if echo "$IDS" | grep -qx "22222222-2222-4222-8222-222222222222" || echo "$IDS" | grep -qx "aaaaaaaa-3333-4333-8333-333333333333"; then
  ko "E2E-S0-002-01" "proyectos de otro tenant visibles: $(echo "$IDS" | tr '\n' ' ')"
else
  ok "E2E-S0-002-01 solo proyectos del tenant A"
fi
status="$(req GET /v1/projects/22222222-2222-4222-8222-222222222222 "${TOKEN}")"
check "E2E-S0-002-01 acceso cross-tenant bloqueado (404)" "$status" "404"

# ---------- E2E-S0-003-01: login, cambio de contexto, logout sin filtrar token ----------
echo "==> E2E-S0-003-01: login -> me -> context -> me -> logout -> me con token revocado"
status="$(req POST /v1/auth/login "" "{\"email\":\"operator-a@samba.test\",\"password\":\"${SEED_PASSWORD:-DemoPass123!}\"}")"
check "E2E-S0-003-01 login (200)" "$status" "200"
TOKEN="$(jq -r '.accessToken // empty' "${TMP_DIR}/body")"
status="$(req GET /v1/auth/me "${TOKEN}")"
check "E2E-S0-003-01 me con token (200)" "$status" "200"
status="$(req POST /v1/auth/context "${TOKEN}" '{"clientId":"11111111-1111-4111-8111-111111111111"}')"
check "E2E-S0-003-01 context switch (200)" "$status" "200"
TOKEN="$(jq -r '.accessToken // empty' "${TMP_DIR}/body")"
if [[ -z "${TOKEN}" ]]; then ko "E2E-S0-003-01" "context switch sin accessToken"; fi
status="$(req GET /v1/auth/me "${TOKEN}")"
check "E2E-S0-003-01 me tras context switch (200)" "$status" "200"
status="$(req POST /v1/auth/logout "${TOKEN}")"
check "E2E-S0-003-01 logout (204)" "$status" "204"
if grep -qF "${TOKEN}" "${TMP_DIR}/body"; then ko "E2E-S0-003-01" "respuesta de logout filtra el token"; else ok "E2E-S0-003-01 logout no filtra token"; fi
status="$(req GET /v1/auth/me "${TOKEN}")"
check "E2E-S0-003-01 me con token revocado (401)" "$status" "401"

# ---------- E2E-S0-004-01: cambio incompatible en un campo requerido se rechaza ----------
echo "==> E2E-S0-004-01: spec con campo requerido eliminado debe fallar"
BROKEN="$(mktemp /tmp/e2e-broken-XXXXXX.yaml)"
grep -v '^\s*- password$' openapi/v1.yaml > "$BROKEN"
if ! go run ./cmd/openapi-check -spec "$BROKEN" >"${TMP_DIR}/e2e-broken.log" 2>&1; then
  if grep -q "required property became optional" "${TMP_DIR}/e2e-broken.log"; then
    ok "E2E-S0-004-01 spec incompatible rechazado con explicación"
  else
    ko "E2E-S0-004-01" "falló pero sin explicar la incompatibilidad: $(head -c 300 "${TMP_DIR}/e2e-broken.log")"
  fi
else
  ko "E2E-S0-004-01" "openapi-check aceptó el spec roto"
fi
rm -f "$BROKEN"

echo "==> E2E summary: PASS=$PASS FAIL=$FAIL"
[[ $FAIL -eq 0 ]]
