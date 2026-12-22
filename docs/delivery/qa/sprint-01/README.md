# Set de pruebas — Sprint S1

> **Estado de ejecución:** **PARCIAL — automatización local en verde; pruebas reales VM/Windows
> y UAT de piloto pendientes.**
> **Gate S1:** **NO APROBADO / EN CURSO** — no se marca ninguna historia `Done` ni se pasa a S2.

- **Sprint plan:** [sprint-01.md](../../sprints/sprint-01.md)
- **Gate:** [sprint-01-gate.md](../../sprints/sprint-01-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-01.md](../../uat/sprint-01.md)
- **Evidencia canónica:** [evidence/sprint-01/RESULTS.md](../../evidence/sprint-01/RESULTS.md)
- **Commit de código verificado:** `eb57a079581499c516bcb3071216e2401b39d2b3` (`main`, 2026-12-22)

## 1. Resumen por set

| Set | Planificados | Ejecutados | PASS | PARCIAL | NO EJECUTADO | FAIL | Evidencia |
|---|---|---|---|---|---|---|---|
| Smoke | 5 | 3 | 3 | 0 | 2 | 0 | `scripts/smoke.sh` (`28/28`), `scripts/e2e-s1.sh` (`61/61`), `scripts/ui-smoke.cjs` (`35/35`) |
| Unit | 5 | 5 | 5 | 0 | 0 | 0 | `go test -count=1 ./...` (`16` paquetes `ok`) |
| Integration | 6 | 6 | 6 | 0 | 0 | 0 | `go test -tags=integration -p 1 -count=1 ./...` (`16` paquetes `ok`, incluye contract tests) |
| E2E | 5 | 4 | 2 | 2 | 1 | 0 | `./scripts/e2e-s1.sh` (`PASS=61 FAIL=0`), `./scripts/e2e-s0.sh` (`PASS=12 FAIL=0`), `scripts/ui-smoke.cjs` (`PASS=35 FAIL=0`) |

> Los casos marcados **PARCIAL** o **NO EJECUTADO** son los que requieren VM Windows/Linux reales,
> servicio instalado, captura gráfica real o reboot real; no se cuentan como verdes para el gate.
> No se añadieron pruebas masivas ni se persiguió un umbral de cobertura en esta iteración
> (ver `sprint-01-gate.md` §E).

## 2. Casos planificados y resultado

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S1-005-01 | [US-005](../../user-stories/US-005.md) | smoke | Crear enrolamiento y canjearlo con un cliente de prueba devuelve token y dispositivo. | PASS | `scripts/e2e-s1.sh` E2E-S1-005: crear enrolamiento, agente real recibe `deviceId`/`token`; replay 401 `invalid_enrollment` |
| UNIT-S1-005-01 | [US-005](../../user-stories/US-005.md) | unit | Generador de códigos usa entropía suficiente; hash y comparación en tiempo constante. | PASS | `internal/store/helpers_test.go` (`TestHashSecret` SHA-256), `internal/httpapi/device_handlers_test.go` (rate limit); código 16 bytes aleatorios (256 bits, base32) y verificación por hash de BD sin comparar secreto en claro |
| INT-S1-005-01 | [US-005](../../user-stories/US-005.md) | integration | Código vencido, reutilizado y con intentos agotados devuelve 4xx; el dispositivo no se duplica. | PASS | `TestIntegrationStoreEnrollmentAndDeviceLifecycle`, `TestStoreGapEnrollAndDevice` (vencido, `max_attempts`, reuso, token vencido), `TestIntegrationPlatformAdminContextSwitchEnrollmentAndHeartbeat` (reuso 401) |
| E2E-S1-005-01 | [US-005](../../user-stories/US-005.md) | e2e | Admin crea código, dispositivo se enrola y el heartbeat inicial autentica con el token emitido. | PASS | `scripts/e2e-s1.sh`: login operator con `enrollments:write`, enrolamiento one-time, agente real persiste `state.json` (`0600`) y heartbeat autenticado; replay del código `401` |
| SMK-S1-006-01 | [US-006](../../user-stories/US-006.md) | smoke | Agente instalado en VM Windows/Linux arranca como servicio y el heartbeat es aceptado por la API. | NO EJECUTADO | Solo binario local en Linux (`e2e-s1.sh`); servicio systemd/Windows Service y VM reales pendientes (US-006) |
| UNIT-S1-006-01 | [US-006](../../user-stories/US-006.md) | unit | Backoff exponencial con tope, jitter dentro de rango y parseo de configuración. | PASS | `agent/internal/agent/agent_test.go` (`TestLoadConfig`, `TestBackoff`, `TestCapabilitiesReportOnlyImplementedCommands`) |
| INT-S1-006-01 | [US-006](../../user-stories/US-006.md) | integration | Heartbeat actualiza last_seen y estado online; sin heartbeat pasa a stale/offline según umbral. | PASS | `internal/store/integration_test.go` (`RecordHeartbeat`), `TestIntegrationSweepDeviceLivenessAcrossTenants`, `internal/httpapi/integration_test.go` (heartbeat/capabilities) |
| E2E-S1-006-01 | [US-006](../../user-stories/US-006.md) | e2e | Enrolar agente, cortar red, reconectar y reiniciar el equipo: la identidad se conserva y el heartbeat se reanuda. | PARCIAL | `scripts/e2e-s1.sh` reinicia el proceso agente con el mismo `state.json`: `enrolled`=1, heartbeat reanudado, identidad conservada; corte de red/equipo real no ejecutado (backoff cubierto en unit) |
| SMK-S1-007-01 | [US-007](../../user-stories/US-007.md) | smoke | Crear comando permitido, el agente lo recibe, ackea y reporta SUCCEEDED. | PASS (local) | Backend + agente: `TestIntegrationSignedCommandLifecycleAuditAndIsolation` (ciclo hasta `SUCCEEDED` con dispositivo simulado), `TestAgentProcessesSignedScreenshotAndDeduplicates` (executor stub `SUCCEEDED`), `scripts/e2e-s1.sh` (agente real recibe/ackea/reporta `FAILED` limpio por headless); captura real VM pendiente en SMK-S1-008-01 |
| UNIT-S1-007-01 | [US-007](../../user-stories/US-007.md) | unit | JSON canónico estable; firma válida aceptada y firma alterada rechazada; idempotencia por command_id. | PASS | `internal/commands/sign_test.go` (`TestCanonicalJSONStable`, `TestNormalizePayloadAllowlist`, `TestSignVerifyAndTamper`), `agent/internal/agent/commands_test.go` (firma/TTL/tenant/dispositivo/allowlist, dedupe) |
| INT-S1-007-01 | [US-007](../../user-stories/US-007.md) | integration | Dos workers/agentes compiten por el mismo comando: solo uno lo ejecuta y el otro recibe DUPLICADO/EN_PROCESO. | PASS | `TestIntegrationCommandExpiryCancelAndConcurrentClaim`: 4 heartbeats concurrentes → exactamente 1 recibe el comando; ACKs concurrentes → 1 OK y 1 `409`; duplicados `409 duplicate/in_progress` |
| INT-S1-007-02 | [US-007](../../user-stories/US-007.md) | integration | Comando vencido o cancelado no se despacha y queda auditado. | PASS | `TestIntegrationCommandExpiryCancelAndConcurrentClaim` (vencido no despachado, `EXPIRED` + auditoría `command.expired`; cancelado no despachado; cancelar terminal `409`) |
| E2E-S1-007-01 | [US-007](../../user-stories/US-007.md) | e2e | Operador envía screenshot firmado, el agente lo ejecuta, el resultado aparece en el panel y en auditoría. | PASS (resultado `FAILED` headless) | `scripts/e2e-s1.sh` (firma `dev-1`, idempotencia replay `200 duplicate=true`, agente verifica y reporta `FAILED` limpio, auditoría completa `created/validated/signed/queued/dispatched/acked/running/failed`), `scripts/ui-smoke.cjs` (lista/detalle/comando/auditoría/cancelación) |
| SMK-S1-008-01 | [US-008](../../user-stories/US-008.md) | smoke | Screenshot en VM Windows con sesión y en Linux X11 devuelve imagen válida. | NO EJECUTADO | Captura válida solo con proceso simulado en `TestScreenshotX11CapturesPNGMetadata`; sin VM Windows/Session 1 ni X11 real. Windows Session 1 broker pendiente |
| UNIT-S1-008-01 | [US-008](../../user-stories/US-008.md) | unit | Detección de capability screenshot/reboot y validación de parámetros. | PASS | `TestCapabilitiesReportOnlyImplementedCommands`, `agent/internal/agent/executor_test.go` (headless/Wayland/X11/PNG inválido/reboot Linux/Windows/payload inválido) |
| INT-S1-008-01 | [US-008](../../user-stories/US-008.md) | integration | Comando screenshot sin display devuelve FAILED con error claro y no deja el comando colgado. | PASS | `scripts/e2e-s1.sh` agente real con `DISPLAY` no vacío sin servidor X: comando termina `FAILED`, `attempts=1`, `errorText` menciona `screenshot`, agente sigue activo; `TestScreenshotHeadlessFailsClean`/`TestAgentRejects...` |
| E2E-S1-008-01 | [US-008](../../user-stories/US-008.md) | e2e | Reboot en VM: comando pasa a RUNNING, dispositivo queda offline y al volver reporta SUCCEEDED/VERIFIED. | NO EJECUTADO | Reboot real en VM no ejecutado; cubierto con comandos inyectados en `TestRebootLinuxDelayAndImmediate`, `TestRebootWindowsAndFailure` y `TestAgentRebootPersistsPreRebootAndReconcilesAfterBoot` |
| SMK-S1-009-01 | [US-009](../../user-stories/US-009.md) | smoke | Login, abrir lista de dispositivos y ver el dispositivo del piloto en estado online. | PASS (local) | `scripts/ui-smoke.cjs` `PASS=35 FAIL=0` (login, lista, filtros, detalle); `scripts/e2e-s1.sh` dispositivo real `online` en lista/detalle API. Piloto real pendiente de UAT |
| UNIT-S1-009-01 | [US-009](../../user-stories/US-009.md) | unit | Cálculo de estado con umbrales normal/crítico e histéresis. | PASS | `internal/liveness/liveness_test.go`, `internal/config/config_test.go` |
| INT-S1-009-01 | [US-009](../../user-stories/US-009.md) | integration | Heartbeat actualiza last_seen; al dejar de recibir pasa a stale y luego offline según configuración. | PASS | `TestIntegrationSweepDeviceLivenessAcrossTenants`, `TestIntegrationDeviceListFiltersPaginationAndValidation` (filtros/paginación/validación 400) |
| E2E-S1-009-01 | [US-009](../../user-stories/US-009.md) | e2e | Flujo operador: login → dispositivo → detalle → enviar screenshot → ver resultado y auditoría. | PARCIAL | `scripts/ui-smoke.cjs` cubre login → lista → detalle → envío screenshot (QUEUED) → auditoría → cancelación; `scripts/e2e-s1.sh` cubre dispositivo real online → comando → resultado `FAILED` → auditoría por API. Falta flujo completo en navegador con resultado terminal de agente real y piloto 1–2 equipos |

## 3. Ejecución y evidencia (commit `eb57a07`, 2026-12-22)

| Set / check | Comando | Commit | Entorno | Resultado | Conteo |
|---|---|---|---|---|---|
| Lint/vet | `gofmt -l` + `go vet ./...` + `go vet -tags=integration ./...` | `eb57a07` | Linux local | PASS | sin salida / exit 0 |
| OpenAPI | `go run ./cmd/openapi-check` | `eb57a07` | Linux local | PASS | `paths=32, schemas=57, examples=valid, breaking_changes=0` |
| Unit | `go test -count=1 ./...` | `eb57a07` | Linux local | PASS | `16` paquetes `ok`, `3` sin tests |
| Integration + contract | `go test -tags=integration -p 1 -count=1 ./...` | `eb57a07` | PostgreSQL 16 dev `127.0.0.1:55432` | PASS | `16` paquetes `ok`, `3` sin tests |
| Smoke | `./scripts/smoke.sh` | `eb57a07` | API local `127.0.0.1:18081` + PostgreSQL dev | PASS | `PASS=28 FAIL=0` |
| E2E S0 (regresión) | `./scripts/e2e-s0.sh` | `eb57a07` | API local + PostgreSQL dev | PASS | `PASS=12 FAIL=0` |
| E2E S1 | `./scripts/e2e-s1.sh` | `eb57a07` | API+agente local, PostgreSQL dev | PASS | `PASS=61 FAIL=0` |
| UI smoke (opcional) | `scripts/ui-smoke.cjs` (Chromium headless vía Playwright) | `eb57a07` | API local `127.0.0.1:18083` + Chrome 158 | PASS | `PASS=35 FAIL=0` |
| Cross build | `GOOS=linux/windows GOARCH=amd64 go build ./agent/cmd/samba-agent` | `eb57a07` | Linux local | PASS | 2/2 binarios |
| Cobertura | `make test-cover` | — | — | NO EJECUTADO | no bloquea la iteración actual; pendiente para cierre de gate |

## 4. Criterios de aceptación del set (`docs/delivery/README.md` §6)

- [ ] Smoke 100% verde en el entorno objetivo: automatización local verde (`smoke.sh` 28/28),
      pero faltan smoke en VM Windows/Linux con servicio instalado y captura real.
- [ ] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% o umbral acordado: unit verde
      (`16` paquetes); cobertura formal no medida en esta iteración.
- [x] Integration 100% verde contra PostgreSQL real, sin mocks de DB en rutas críticas.
- [ ] E2E de flujos críticos verde con evidencia: automatizado local verde (`e2e-s1.sh` 61/61,
      `e2e-s0.sh` 12/12, UI `35/35`); faltan reboot real en VM, captura Windows/Linux real y
      flujo completo de resultado terminal en navegador.
- [x] Fallos intermitentes/defectos de la iteración registrados y corregidos:
  - `smoke.sh` asumía exactamente 1 dispositivo y fallaba tras ejecutar E2E S1 (que enrola un
    dispositivo real en dev); se cambió a verificar presencia del dispositivo seed y pertenencia
    al tenant A (commit `c9a7898`).
  - `e2e-s1.sh` comparaba header `Location` con `\r` de curl; corregido con `tr -d '\r'`
    (commit `c9a7898`).
  - El panel pedía `/favicon.ico` (404 en consola del navegador); se añadió `<link rel="icon"
    href="data:,">` (commit `c9a7898`).
  - El agente reportaba `screenshot.supported=true` en Windows sin broker implementado; se
    corrigió a `false` hasta implementar Session 1 (commit `eb57a07`).
- [x] Evidencia con commit, entorno, fecha y responsable registrada en
      [`evidence/sprint-01/RESULTS.md`](../../evidence/sprint-01/RESULTS.md).

## 5. Defectos / pendientes abiertos

| ID | Severidad propuesta | Descripción | Impacto en gate | Dueño |
|---|---|---|---|---|
| S1-DEBT-01 | P1 | Broker Windows Session 1 + captura Windows no implementados; `screenshot.supported=false` en Windows. | Bloquea AC de US-008 y UAT piloto Windows. | Agent |
| S1-DEBT-02 | P1 | Instalación como servicio systemd/Windows Service no implementada ni probada en VM; SQLite local diferida a JSON/JSONL documentado. | Bloquea AC1 de US-006 y smoke VM. | Agent |
| S1-DEBT-03 | P1 | Reboot real en VM y captura Linux X11/Wayland real no ejecutados; screenshot S1 solo devuelve metadata y no sube imagen al panel. | Bloquea AC de US-008 / E2E-008 y flujo completo US-009. | Agent + Backend |
| S1-DEBT-04 | P1 | UAT en 1–2 equipos piloto sin ejecutar ni firmar; 10/10 casos pendientes. | Bloquea gate S1. | PO/QA |
| S1-DEBT-05 | P2 | Rotación/revocación de token de dispositivo (scope US-005) no expuesta por API. | No bloquea AC verdes locales; completar antes de cerrar US-005. | Backend |
| S1-DEBT-06 | P2 | Cobertura formal de S1 no medida; sin escaneo CVE de dependencias en esta iteración. | No bloquea funcionalidad; deuda de calidad para cierre de gate. | QA/Security |

No se declara "sin defectos": los pendientes anteriores bloquean el cierre del gate.

## 6. Conclusión para el gate

- Automatización local S1 en verde (`unit`, `integration/contract`, `smoke`, `e2e-s1`, `e2e-s0`,
  UI smoke y cross builds).
- Persisten pruebas reales VM/Windows/Session 1, servicio instalado, reboot real, UAT de piloto
  firmada, code review y aprobaciones.
- **Resultado:** **PARCIAL — GATE S1 NO APROBADO.** Ninguna historia de S1 se marca `Done` y no
  se inicia S2.
