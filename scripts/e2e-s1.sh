#!/usr/bin/env bash
# E2E del Sprint S1: consola admin, enrolamiento, agente real sin display,
# reanudación de identidad, comando screenshot firmado/idempotente y auditoría.
# Autocontenido: compila API/agente y levanta la API en E2E_API_URL (default 18082).
# Requiere PostgreSQL dev migrado y sembrado (make bootstrap / make migrate).
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

API_URL="${E2E_API_URL:-http://127.0.0.1:18082}"
POSTGRES_DEV_PORT="${POSTGRES_DEV_PORT:-55432}"
POSTGRES_DB="${POSTGRES_DB:-samba_media}"
APP_DB_PASSWORD="${APP_DB_PASSWORD:-samba_app_dev_password}"
SEED_PASSWORD="${SEED_PASSWORD:-DemoPass123!}"
CLIENT_A="11111111-1111-4111-8111-111111111111"
PROJECT_A1="aaaaaaaa-1111-4111-8111-111111111111"
SITE_A1="bbbbbbbb-1111-4111-8111-111111111111"

TMP_DIR="$(mktemp -d)"
API_PID=""
AGENT_PID=""
XVFB_PID=""
cleanup() {
  if [[ -n "${AGENT_PID}" ]]; then
    kill "${AGENT_PID}" 2>/dev/null || true
    wait "${AGENT_PID}" 2>/dev/null || true
  fi
  if [[ -n "${API_PID}" ]]; then
    kill "${API_PID}" 2>/dev/null || true
    wait "${API_PID}" 2>/dev/null || true
  fi
  if [[ -n "${XVFB_PID}" ]]; then
    kill "${XVFB_PID}" 2>/dev/null || true
    wait "${XVFB_PID}" 2>/dev/null || true
  fi
  rm -rf "${TMP_DIR}"
}
trap cleanup EXIT

PASS=0
FAIL=0
ok() { PASS=$((PASS + 1)); echo "PASS $1"; }
ko() { FAIL=$((FAIL + 1)); echo "FAIL $1: $2" >&2; }
check() {
  local label="$1" got="$2" want="$3"
  if [[ "${got}" == "${want}" ]]; then ok "${label}"; else ko "${label}" "got=${got} want=${want}"; fi
}

# request METHOD PATH [TOKEN] [JSON_BODY] -> writes body to TMP_DIR/body, echoes status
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
  if [[ "${got}" == "${want}" ]]; then
    ok "${label}"
  else
    ko "${label}" "status=${got} want=${want} body=$(head -c 300 "${TMP_DIR}/body" 2>/dev/null || true)"
  fi
}

expect_jq() {
  local label="$1" expr="$2" want="$3"
  local got
  got="$(jq -r "${expr}" "${TMP_DIR}/body" 2>/dev/null || echo "__jq_error__")"
  if [[ "${got}" == "${want}" ]]; then ok "${label}"; else ko "${label}" "jq ${expr} = ${got}, want ${want}"; fi
}

echo "==> Building API and agent"
if ! go build -o "${TMP_DIR}/api" ./cmd/api; then
  echo "no se pudo compilar la API" >&2
  exit 1
fi
if ! go build -o "${TMP_DIR}/samba-agent" ./agent/cmd/samba-agent; then
  echo "no se pudo compilar el agente" >&2
  exit 1
fi
if ! command -v Xvfb >/dev/null 2>&1; then
  echo "E2E-S1 requiere Xvfb para la captura real (instala xvfb)" >&2
  exit 1
fi
if ! command -v ffmpeg >/dev/null 2>&1 && ! command -v import >/dev/null 2>&1 && ! command -v scrot >/dev/null 2>&1 && ! command -v gnome-screenshot >/dev/null 2>&1; then
  echo "E2E-S1 requiere ffmpeg o una herramienta de captura X11 (import/scrot/gnome-screenshot)" >&2
  exit 1
fi

echo "==> Starting local API at ${API_URL}"
APP_ENV=development \
HTTP_ADDR="${API_URL#http://}" \
DATABASE_URL="postgres://samba_app:${APP_DB_PASSWORD}@127.0.0.1:${POSTGRES_DEV_PORT}/${POSTGRES_DB}?sslmode=disable" \
JWT_SIGNING_KEY="${JWT_SIGNING_KEY:-dev-only-jwt-signing-key-change-me-0123456789}" \
REQUIRE_ADMIN_MFA="${REQUIRE_ADMIN_MFA:-true}" \
COMMAND_KEY_ID="dev-1" \
COMMAND_SIGNING_KEY="" \
DEVICE_STALE_AFTER="2m" \
DEVICE_OFFLINE_AFTER="10m" \
DEVICE_HYSTERESIS="5s" \
DEVICE_SWEEP_INTERVAL="30s" \
"${TMP_DIR}/api" >"${TMP_DIR}/api.log" 2>&1 &
API_PID=$!
for _ in $(seq 1 60); do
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
status="$(request GET /healthz)"
expect_status "E2E-S1-000 healthz 200" "${status}" "200"
status="$(request GET /readyz)"
expect_status "E2E-S1-000 readyz 200" "${status}" "200"

# ---------- Panel admin embebido (/admin/) ----------
echo "==> E2E-S1-009: panel admin servido con CSP restrictiva"
status="$(curl -sS -D "${TMP_DIR}/headers" -o "${TMP_DIR}/body" -w '%{http_code}' "${API_URL}/admin" || true)"
expect_status "E2E-S1-009 GET /admin redirige 301" "${status}" "301"
if tr -d '\r' < "${TMP_DIR}/headers" | grep -qi '^location: /admin/$'; then ok "E2E-S1-009 Location /admin/"; else ko "E2E-S1-009 Location /admin/" "headers=$(tr '\n' ' ' < "${TMP_DIR}/headers" | head -c 300)"; fi

for asset in "/admin/:text/html:Acceso de operador" \
             "/admin/app.js:text/javascript:commandIdempotencyKey" \
             "/admin/styles.css:text/css:.status-online"; do
  IFS=':' read -r path content_type marker <<<"${asset}"
  status="$(curl -sS -D "${TMP_DIR}/headers" -o "${TMP_DIR}/body" -w '%{http_code}' "${API_URL}${path}" || true)"
  expect_status "E2E-S1-009 GET ${path} 200" "${status}" "200"
  if grep -qi "^content-type: .*${content_type}" "${TMP_DIR}/headers"; then
    ok "E2E-S1-009 ${path} content-type ${content_type}"
  else
    ko "E2E-S1-009 ${path} content-type" "$(grep -i '^content-type:' "${TMP_DIR}/headers" || true)"
  fi
  if grep -qF "${marker}" "${TMP_DIR}/body"; then
    ok "E2E-S1-009 ${path} contiene ${marker}"
  else
    ko "E2E-S1-009 ${path} contenido" "no contiene ${marker}"
  fi
  if grep -qi "^content-security-policy: .*default-src 'self'" "${TMP_DIR}/headers" && grep -qi "frame-ancestors 'none'" "${TMP_DIR}/headers"; then
    ok "E2E-S1-009 ${path} CSP restrictiva"
  else
    ko "E2E-S1-009 ${path} CSP" "headers=$(tr '\n' ' ' < "${TMP_DIR}/headers" | head -c 300)"
  fi
done

# ---------- Login operador y enrolamiento ----------
echo "==> E2E-S1-005: login operador, enrolamiento one-time y heartbeat"
status="$(request POST /v1/auth/login "" "{\"email\":\"operator-a@samba.test\",\"password\":\"${SEED_PASSWORD}\"}")"
expect_status "E2E-S1-005 login operator-a 200" "${status}" "200"
TOKEN="$(jq -r '.accessToken // empty' "${TMP_DIR}/body")"
if [[ -n "${TOKEN}" ]]; then ok "E2E-S1-005 login entrega accessToken"; else ko "E2E-S1-005 login" "sin accessToken"; fi
expect_jq "E2E-S1-007 login incluye commands:write" '.permissions | index("commands:write") != null' "true"
expect_jq "E2E-S1-007 login incluye commands:read" '.permissions | index("commands:read") != null' "true"

status="$(request POST /v1/enrollments "${TOKEN}" "{\"clientId\":\"${CLIENT_A}\",\"projectId\":\"${PROJECT_A1}\",\"siteId\":\"${SITE_A1}\",\"ttlSeconds\":600}")"
expect_status "E2E-S1-005 crear enrolamiento 201" "${status}" "201"
ENROLL_CODE="$(jq -r '.enrollmentCode // empty' "${TMP_DIR}/body")"
if [[ -n "${ENROLL_CODE}" ]]; then ok "E2E-S1-005 código de enrolamiento emitido"; else ko "E2E-S1-005" "respuesta=$(cat "${TMP_DIR}/body")"; fi

STATE_DIR="${TMP_DIR}/agent-state"
JOURNAL="${STATE_DIR}/journal.jsonl"
COMMANDS_FILE="${STATE_DIR}/commands.json"

echo "==> Starting real agent headless (DISPLAY/WAYLAND_DISPLAY unset)"
env -u DISPLAY -u WAYLAND_DISPLAY \
  SAMBA_API_URL="${API_URL}" \
  SAMBA_AGENT_STATE_DIR="${STATE_DIR}" \
  SAMBA_ENROLLMENT_CODE="${ENROLL_CODE}" \
  SAMBA_AGENT_INTERVAL="500ms" \
  SAMBA_AGENT_VERSION="0.1.0" \
  "${TMP_DIR}/samba-agent" >"${TMP_DIR}/agent-1.log" 2>&1 &
AGENT_PID=$!

for _ in $(seq 1 100); do
  if [[ -s "${STATE_DIR}/state.json" ]] && grep -q '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null; then
    break
  fi
  if ! kill -0 "${AGENT_PID}" 2>/dev/null; then
    echo "agente terminó durante enrolamiento:" >&2
    cat "${TMP_DIR}/agent-1.log" >&2
    break
  fi
  sleep 0.1
done
if [[ ! -s "${STATE_DIR}/state.json" ]]; then
  ko "E2E-S1-005 agente enrolado" "sin state.json; log=$(head -c 500 "${TMP_DIR}/agent-1.log" 2>/dev/null || true)"
  DEVICE_ID=""
else
  ok "E2E-S1-005 agente enrolado y con heartbeat"
  DEVICE_ID="$(jq -r '.deviceId // empty' "${STATE_DIR}/state.json")"
  TENANT_ID="$(jq -r '.tenantId // empty' "${STATE_DIR}/state.json")"
  check "E2E-S1-005 tenant del agente" "${TENANT_ID}" "${CLIENT_A}"
  DEVICE_TOKEN="$(jq -r '.token // empty' "${STATE_DIR}/state.json")"
  check "E2E-S1-006 state.json 0600" "$(stat -c '%a' "${STATE_DIR}/state.json" 2>/dev/null || echo missing)" "600"
  check "E2E-S1-006 journal.jsonl 0600" "$(stat -c '%a' "${JOURNAL}" 2>/dev/null || echo missing)" "600"
  check "E2E-S1-006 state dir 0700" "$(stat -c '%a' "${STATE_DIR}" 2>/dev/null || echo missing)" "700"
  if [[ -n "${DEVICE_TOKEN}" ]] && grep -qF "${DEVICE_TOKEN}" "${JOURNAL}" 2>/dev/null; then
    ko "E2E-S1-006 journal sin token" "token encontrado en journal"
  else
    ok "E2E-S1-006 journal sin token"
  fi
fi

if [[ -n "${DEVICE_ID:-}" ]]; then
  status="$(request GET "/v1/devices/${DEVICE_ID}" "${TOKEN}")"
  expect_status "E2E-S1-009 detalle de dispositivo enrolado 200" "${status}" "200"
  expect_jq "E2E-S1-006 heartbeat deja dispositivo online" '.status' "online"
  expect_jq "E2E-S1-006 dispositivo reporta OS/arquitectura" '.os + "/" + .arch' "linux/amd64"
  expect_jq "E2E-S1-009 device capabilities screenshot false sin display" '.capabilities.screenshot.supported' "false"
  expect_jq "E2E-S1-008 device capability reboot true" '.capabilities.reboot.supported' "true"
fi

# El código de enrolamiento es de un solo uso.
status="$(request POST /v1/device/enroll "" "{\"enrollmentCode\":\"${ENROLL_CODE}\",\"hostname\":\"replay-e2e\",\"os\":\"linux\",\"arch\":\"amd64\",\"agentVersion\":\"0.1.0\"}")"
expect_status "E2E-S1-005 reutilizar código devuelve 401" "${status}" "401"
expect_jq "E2E-S1-005 error uniforme invalid_enrollment" '.error.code' "invalid_enrollment"

# ---------- Reinicio del agente: conserva identidad y actualiza capabilities ----------
if [[ -n "${DEVICE_ID:-}" ]]; then
  echo "==> E2E-S1-006: reinicio conserva identidad y reanuda heartbeat sin re-enrolar"
  kill "${AGENT_PID}" 2>/dev/null || true
  wait "${AGENT_PID}" 2>/dev/null || true
  AGENT_PID=""
  HB_BEFORE="$(grep -c '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null || true)"

  # DISPLAY no vacío simula una sesión gráfica reportada; sin servidor X real
  # el ejecutor debe fallar limpio al capturar (no debe colgar el comando).
  DISPLAY=":987" \
    SAMBA_API_URL="${API_URL}" \
    SAMBA_AGENT_STATE_DIR="${STATE_DIR}" \
    SAMBA_AGENT_INTERVAL="300ms" \
    SAMBA_AGENT_VERSION="0.1.0" \
    "${TMP_DIR}/samba-agent" >"${TMP_DIR}/agent-2.log" 2>&1 &
  AGENT_PID=$!

  for _ in $(seq 1 100); do
    HB_NOW="$(grep -c '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null || true)"
    if [[ "${HB_NOW:-0}" -gt "${HB_BEFORE:-0}" ]]; then
      break
    fi
    if ! kill -0 "${AGENT_PID}" 2>/dev/null; then
      echo "agente terminó tras reinicio:" >&2
      cat "${TMP_DIR}/agent-2.log" >&2
      break
    fi
    sleep 0.1
  done
  HB_NOW="$(grep -c '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null || true)"
  if [[ "${HB_NOW:-0}" -gt "${HB_BEFORE:-0}" ]]; then
    ok "E2E-S1-006 heartbeat reanudado tras reinicio"
  else
    ko "E2E-S1-006 heartbeat reanudado" "heartbeats before=${HB_BEFORE} now=${HB_NOW}"
  fi
  check "E2E-S1-006 un solo evento enrolled" "$(grep -c '"event":"enrolled"' "${JOURNAL}" 2>/dev/null || true)" "1"
  check "E2E-S1-006 state deviceId conservado" "$(jq -r '.deviceId // empty' "${STATE_DIR}/state.json")" "${DEVICE_ID}"

  status="$(request GET "/v1/devices/${DEVICE_ID}" "${TOKEN}")"
  expect_status "E2E-S1-006 detalle tras reinicio 200" "${status}" "200"
  expect_jq "E2E-S1-006 capability screenshot true con DISPLAY" '.capabilities.screenshot.supported' "true"

  # ---------- Comando screenshot firmado, idempotente y fallo limpio ----------
  echo "==> E2E-S1-007/008: comando screenshot firmado, idempotencia y resultado FAILED limpio"
  IDEM="e2e-s1-$(date +%s)-${RANDOM}"
  CMD_BODY="{\"type\":\"screenshot\",\"deviceId\":\"${DEVICE_ID}\",\"payload\":{\"format\":\"png\"},\"ttlSeconds\":120,\"idempotencyKey\":\"${IDEM}\"}"
  status="$(request POST /v1/commands "${TOKEN}" "${CMD_BODY}")"
  expect_status "E2E-S1-007 crear comando screenshot 201" "${status}" "201"
  expect_jq "E2E-S1-007 comando no duplicado" '.duplicate' "false"
  expect_jq "E2E-S1-007 comando en cola" '.command.status' "QUEUED"
  expect_jq "E2E-S1-007 comando firmado con keyId" '.command.keyId' "dev-1"
  expect_jq "E2E-S1-007 comando incluye firma/nonce/TTL" '(.command.signature | length > 20) and (.command.nonce | length > 10) and (.command.expiresAt != null)' "true"
  COMMAND_ID="$(jq -r '.command.id // empty' "${TMP_DIR}/body")"
  if [[ -n "${COMMAND_ID}" ]]; then ok "E2E-S1-007 commandId emitido"; else ko "E2E-S1-007" "sin commandId: $(cat "${TMP_DIR}/body")"; fi

  status="$(request POST /v1/commands "${TOKEN}" "${CMD_BODY}")"
  expect_status "E2E-S1-007 replay idempotente 200" "${status}" "200"
  expect_jq "E2E-S1-007 replay marca duplicate" '.duplicate' "true"
  expect_jq "E2E-S1-007 replay conserva commandId" '.command.id' "${COMMAND_ID}"

  FINAL_STATUS=""
  for _ in $(seq 1 100); do
    status="$(request GET "/v1/commands/${COMMAND_ID}" "${TOKEN}")"
    FINAL_STATUS="$(jq -r '.status // empty' "${TMP_DIR}/body" 2>/dev/null || true)"
    if [[ "${FINAL_STATUS}" == "FAILED" || "${FINAL_STATUS}" == "SUCCEEDED" || "${FINAL_STATUS}" == "EXPIRED" || "${FINAL_STATUS}" == "CANCELLED" ]]; then
      break
    fi
    sleep 0.2
  done
  check "E2E-S1-008 comando termina en FAILED limpio" "${FINAL_STATUS}" "FAILED"
  expect_jq "E2E-S1-008 un solo target ejecutado" '(.targets | length) == 1 and .targets[0].attempts == 1' "true"
  expect_jq "E2E-S1-008 resultado FAILED con error claro" '(.results | length) == 1 and .results[0].status == "FAILED" and (.results[0].errorText | length > 10) and (.results[0].errorText | test("screenshot"; "i"))' "true"
  if [[ -f "${COMMANDS_FILE}" ]]; then
    check "E2E-S1-008 commands.json 0600" "$(stat -c '%a' "${COMMANDS_FILE}")" "600"
    check "E2E-S1-008 registro local terminal" "$(jq -r --arg id "${COMMAND_ID}" '.[$id].state // empty' "${COMMANDS_FILE}")" "FAILED"
  else
    ko "E2E-S1-008 commands.json" "no existe ${COMMANDS_FILE}"
  fi
  if grep -q "\"commandId\":\"${COMMAND_ID}\"" "${JOURNAL}" && grep -q '"event":"command_finished"' "${JOURNAL}"; then
    ok "E2E-S1-008 journal registra command_finished"
  else
    ko "E2E-S1-008 journal" "sin command_finished para ${COMMAND_ID}"
  fi
  if grep -qF "${DEVICE_TOKEN}" "${JOURNAL}" 2>/dev/null || grep -qF "${DEVICE_TOKEN}" "${COMMANDS_FILE}" 2>/dev/null; then
    ko "E2E-S1-008 archivos locales sin token" "token encontrado"
  else
    ok "E2E-S1-008 journal/commands sin token"
  fi

  status="$(request GET "/v1/commands/${COMMAND_ID}/audit" "${TOKEN}")"
  expect_status "E2E-S1-007 auditoría de comando 200" "${status}" "200"
  expect_jq "E2E-S1-007 auditoría cubre ciclo completo" '[.events[].action] as $a | (["command.created","command.validated","command.signed","command.queued","command.dispatched","command.acked","command.running","command.failed"] | all(. as $x | $a | index($x) != null))' "true"

  status="$(request GET "/v1/commands?deviceId=${DEVICE_ID}" "${TOKEN}")"
  expect_status "E2E-S1-009 lista de comandos del dispositivo 200" "${status}" "200"
  expect_jq "E2E-S1-009 comando visible para el dispositivo" '.commands | map(.id) | index("'"${COMMAND_ID}"'") != null' "true"

  # El agente sigue vivo y sigue enviando heartbeats tras el fallo del comando.
  if kill -0 "${AGENT_PID}" 2>/dev/null; then ok "E2E-S1-008 agente sigue activo tras fallo"; else ko "E2E-S1-008 agente activo" "proceso terminó; log=$(head -c 300 "${TMP_DIR}/agent-2.log" 2>/dev/null || true)"; fi

  # ---------- Captura real con Xvfb + herramienta X11, subida y descarga ----------
  echo "==> E2E-S1-008/009: captura real Xvfb, subida PNG y descarga autenticada"
  kill "${AGENT_PID}" 2>/dev/null || true
  wait "${AGENT_PID}" 2>/dev/null || true
  AGENT_PID=""

  XVFB_DISPLAY=""
  for n in $(seq 90 99); do
    if [[ ! -e "/tmp/.X${n}-lock" && ! -e "/tmp/.X11-unix/X${n}" ]]; then
      XVFB_DISPLAY=":${n}"
      break
    fi
  done
  if [[ -z "${XVFB_DISPLAY}" ]]; then
    ko "E2E-S1-008 Xvfb display libre" "sin display libre en :90-:99"
  else
    Xvfb "${XVFB_DISPLAY}" -screen 0 800x600x24 -nolisten tcp >"${TMP_DIR}/xvfb.log" 2>&1 &
    XVFB_PID=$!
    DISPLAY_NUM="${XVFB_DISPLAY#:}"
    for _ in $(seq 1 50); do
      if [[ -S "/tmp/.X11-unix/X${DISPLAY_NUM}" ]]; then break; fi
      if ! kill -0 "${XVFB_PID}" 2>/dev/null; then break; fi
      sleep 0.1
    done
    if [[ -S "/tmp/.X11-unix/X${DISPLAY_NUM}" ]]; then
      ok "E2E-S1-008 Xvfb activo en ${XVFB_DISPLAY}"
    else
      ko "E2E-S1-008 Xvfb activo" "log=$(head -c 300 "${TMP_DIR}/xvfb.log" 2>/dev/null || true)"
    fi

    HB_BEFORE="$(grep -c '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null || true)"
    DISPLAY="${XVFB_DISPLAY}" \
      SAMBA_API_URL="${API_URL}" \
      SAMBA_AGENT_STATE_DIR="${STATE_DIR}" \
      SAMBA_AGENT_INTERVAL="300ms" \
      SAMBA_AGENT_VERSION="0.1.0" \
      "${TMP_DIR}/samba-agent" >"${TMP_DIR}/agent-3.log" 2>&1 &
    AGENT_PID=$!
    for _ in $(seq 1 100); do
      HB_NOW="$(grep -c '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null || true)"
      if [[ "${HB_NOW:-0}" -gt "${HB_BEFORE:-0}" ]]; then break; fi
      if ! kill -0 "${AGENT_PID}" 2>/dev/null; then break; fi
      sleep 0.1
    done
    HB_NOW="$(grep -c '"event":"heartbeat"' "${JOURNAL}" 2>/dev/null || true)"
    if [[ "${HB_NOW:-0}" -gt "${HB_BEFORE:-0}" ]]; then
      ok "E2E-S1-008 agente reanuda heartbeat con display X real"
    else
      ko "E2E-S1-008 heartbeat con Xvfb" "before=${HB_BEFORE} now=${HB_NOW} log=$(head -c 300 "${TMP_DIR}/agent-3.log" 2>/dev/null || true)"
    fi

    status="$(request GET "/v1/devices/${DEVICE_ID}" "${TOKEN}")"
    expect_status "E2E-S1-008 detalle con Xvfb 200" "${status}" "200"
    expect_jq "E2E-S1-008 capability screenshot true con Xvfb" '.capabilities.screenshot.supported' "true"

    IDEM_SHOT="e2e-s1-shot-$(date +%s)-${RANDOM}"
    SHOT_CMD_BODY="{\"type\":\"screenshot\",\"deviceId\":\"${DEVICE_ID}\",\"payload\":{\"format\":\"png\"},\"ttlSeconds\":120,\"idempotencyKey\":\"${IDEM_SHOT}\"}"
    status="$(request POST /v1/commands "${TOKEN}" "${SHOT_CMD_BODY}")"
    expect_status "E2E-S1-008 crear comando screenshot real 201" "${status}" "201"
    SHOT_COMMAND_ID="$(jq -r '.command.id // empty' "${TMP_DIR}/body")"
    if [[ -n "${SHOT_COMMAND_ID}" ]]; then
      ok "E2E-S1-008 commandId screenshot real emitido"

      FINAL_STATUS=""
      for _ in $(seq 1 150); do
        status="$(request GET "/v1/commands/${SHOT_COMMAND_ID}" "${TOKEN}")"
        FINAL_STATUS="$(jq -r '.status // empty' "${TMP_DIR}/body" 2>/dev/null || true)"
        if [[ "${FINAL_STATUS}" == "SUCCEEDED" || "${FINAL_STATUS}" == "FAILED" || "${FINAL_STATUS}" == "EXPIRED" || "${FINAL_STATUS}" == "CANCELLED" ]]; then break; fi
        sleep 0.2
      done
      check "E2E-S1-008 comando screenshot real SUCCEEDED" "${FINAL_STATUS}" "SUCCEEDED"
      cp "${TMP_DIR}/body" "${TMP_DIR}/shot-command.json"
      if [[ "${FINAL_STATUS}" == "SUCCEEDED" ]]; then
        expect_jq "E2E-S1-008 resultado incluye screenshotId/url/sha256/bytes/tool" '(.results | length) == 1 and .results[0].status == "SUCCEEDED" and (.results[0].outputText | fromjson | (.screenshotId | length == 36) and (.url | startswith("/v1/screenshots/")) and (.sha256 | length == 64) and (.bytes > 0) and ((.tool // "") | length > 0))' "true"
        SHOT_ID="$(jq -r '(.results[0].outputText | fromjson | .screenshotId) // empty' "${TMP_DIR}/shot-command.json")"
        SHOT_URL="$(jq -r '(.results[0].outputText | fromjson | .url) // empty' "${TMP_DIR}/shot-command.json")"
        SHOT_SHA="$(jq -r '(.results[0].outputText | fromjson | .sha256) // empty' "${TMP_DIR}/shot-command.json")"
        SHOT_BYTES="$(jq -r '(.results[0].outputText | fromjson | .bytes) // 0' "${TMP_DIR}/shot-command.json")"
        SHOT_TOOL="$(jq -r '(.results[0].outputText | fromjson | .tool) // empty' "${TMP_DIR}/shot-command.json")"
        echo "    captura ${SHOT_ID} tool=${SHOT_TOOL} bytes=${SHOT_BYTES} sha256=${SHOT_SHA}"
        if [[ -n "${SHOT_ID}" && -n "${SHOT_URL}" && -n "${SHOT_SHA}" ]]; then
          status="$(curl -sS -D "${TMP_DIR}/shot-headers" -o "${TMP_DIR}/shot.png" -w '%{http_code}' -H "Authorization: Bearer ${TOKEN}" "${API_URL}${SHOT_URL}" || true)"
          expect_status "E2E-S1-009 GET /v1/screenshots/{id} 200" "${status}" "200"
          if tr -d '\r' < "${TMP_DIR}/shot-headers" | grep -qi '^content-type: image/png'; then
            ok "E2E-S1-009 captura responde image/png"
          else
            ko "E2E-S1-009 captura content-type" "$(tr '\n' ' ' < "${TMP_DIR}/shot-headers" | head -c 200)"
          fi
          GOT_SHA="$(sha256sum "${TMP_DIR}/shot.png" 2>/dev/null | awk '{print $1}')"
          check "E2E-S1-009 SHA-256 de captura descargada coincide" "${GOT_SHA}" "${SHOT_SHA}"
          GOT_BYTES="$(stat -c '%s' "${TMP_DIR}/shot.png" 2>/dev/null || echo 0)"
          check "E2E-S1-009 bytes descargados coinciden" "${GOT_BYTES}" "${SHOT_BYTES}"
          MAGIC="$(head -c 8 "${TMP_DIR}/shot.png" 2>/dev/null | od -An -tx1 | tr -d ' \n')"
          check "E2E-S1-009 captura descargada es PNG" "${MAGIC}" "89504e470d0a1a0a"
          # El detalle del comando expone la referencia que consume el panel admin.
          status="$(request GET "/v1/commands/${SHOT_COMMAND_ID}" "${TOKEN}")"
          expect_status "E2E-S1-009 detalle comando con captura 200" "${status}" "200"
          expect_jq "E2E-S1-009 panel puede extraer screenshotId del resultado" '(.results[0].outputText | fromjson | .screenshotId) == "'"${SHOT_ID}"'"' "true"
        else
          ko "E2E-S1-008 metadata de captura completa" "id=${SHOT_ID} url=${SHOT_URL} sha=${SHOT_SHA}"
        fi
      fi
      if grep -q '"event":"screenshot_uploaded"' "${JOURNAL}" 2>/dev/null; then
        ok "E2E-S1-008 journal registra screenshot_uploaded"
      else
        ko "E2E-S1-008 journal screenshot_uploaded" "evento ausente"
      fi
      if grep -qF "${DEVICE_TOKEN}" "${JOURNAL}" 2>/dev/null || grep -qF "${DEVICE_TOKEN}" "${COMMANDS_FILE}" 2>/dev/null; then
        ko "E2E-S1-008 archivos locales sin token tras captura" "token encontrado"
      else
        ok "E2E-S1-008 journal/commands sin token tras captura"
      fi
    else
      ko "E2E-S1-008 commandId screenshot real" "respuesta=$(cat "${TMP_DIR}/body")"
    fi
  fi
fi

echo "==> E2E-S1 summary: PASS=${PASS} FAIL=${FAIL}"
[[ ${FAIL} -eq 0 ]]
