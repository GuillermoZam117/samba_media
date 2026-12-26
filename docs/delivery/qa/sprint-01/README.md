# Set de pruebas — Sprint S1

> **Estado de ejecución:** **PARCIAL — automatización local en verde; pruebas reales VM/Windows
> y UAT de piloto pendientes.**
> **Gate S1:** **NO APROBADO / EN CURSO** — no se marca ninguna historia `Done` ni se pasa a S2.

- **Sprint plan:** [sprint-01.md](../../sprints/sprint-01.md)
- **Gate:** [sprint-01-gate.md](../../sprints/sprint-01-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-01.md](../../uat/sprint-01.md)
- **Evidencia canónica:** [evidence/sprint-01/RESULTS.md](../../evidence/sprint-01/RESULTS.md)
- **Commits de código verificados:** `2722e8e` (capturas + ciclo de tokens) y `2ce3d83`
  (servicio/empaquetado + tooling) en `main`, 2026-12-23; `4db1fd6` solo tests/cobertura, 2026-12-26

## 1. Resumen por set

| Set | Planificados | Ejecutados | PASS | PARCIAL | NO EJECUTADO | FAIL | Evidencia |
|---|---|---|---|---|---|---|---|
| Smoke | 5 | 4 | 3 | 1 | 1 | 0 | `scripts/smoke.sh` (`28/28`), `scripts/e2e-s1.sh` (`78/78`), `scripts/ui-smoke.cjs` (`38/38`) |
| Unit | 5 | 5 | 5 | 0 | 0 | 0 | `go test -count=1 ./...` (`17` paquetes `ok`) |
| Integration | 6 | 6 | 6 | 0 | 0 | 0 | `go test -tags=integration -p 1 -count=1 ./...` (`17` paquetes `ok`, incluye contract tests) |
| E2E | 5 | 4 | 2 | 2 | 1 | 0 | `./scripts/e2e-s1.sh` (`PASS=78 FAIL=0`), `./scripts/e2e-s0.sh` (`PASS=12 FAIL=0`), `scripts/ui-smoke.cjs` (`PASS=38 FAIL=0`) |

> Los casos marcados **PARCIAL** o **NO EJECUTADO** son los que requieren VM Windows/Linux reales,
> servicio instalado, captura gráfica Windows/Session 1, Wayland o reboot real; no se cuentan
> como verdes para el gate. La captura X11 real local con Xvfb+ffmpeg, la subida/descarga PNG y
> el render autenticado en la consola ya están cubiertos localmente (`S1-DEBT-03` parcial).
> Cobertura y vulnerabilidades se midieron en esta iteración (ver §3 y §5).

## 2. Casos planificados y resultado

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S1-005-01 | [US-005](../../user-stories/US-005.md) | smoke | Crear enrolamiento y canjearlo con un cliente de prueba devuelve token y dispositivo. | PASS | `scripts/e2e-s1.sh` E2E-S1-005: crear enrolamiento, agente real recibe `deviceId`/`token`; replay 401 `invalid_enrollment` |
| UNIT-S1-005-01 | [US-005](../../user-stories/US-005.md) | unit | Generador de códigos usa entropía suficiente; hash y comparación en tiempo constante. | PASS | `internal/store/helpers_test.go` (`TestHashSecret` SHA-256), `internal/httpapi/device_handlers_test.go` (rate limit); código 16 bytes aleatorios (256 bits, base32) y verificación por hash de BD sin comparar secreto en claro |
| INT-S1-005-01 | [US-005](../../user-stories/US-005.md) | integration | Código vencido, reutilizado y con intentos agotados devuelve 4xx; el dispositivo no se duplica. | PASS | `TestIntegrationStoreEnrollmentAndDeviceLifecycle`, `TestStoreGapEnrollAndDevice` (vencido, `max_attempts`, reuso, token vencido), `TestIntegrationPlatformAdminContextSwitchEnrollmentAndHeartbeat` (reuso 401) |
| E2E-S1-005-01 | [US-005](../../user-stories/US-005.md) | e2e | Admin crea código, dispositivo se enrola y el heartbeat inicial autentica con el token emitido. | PASS | `scripts/e2e-s1.sh`: login operator con `enrollments:write`, enrolamiento one-time, agente real persiste `state.json` (`0600`) y heartbeat autenticado; replay del código `401` |
| SMK-S1-006-01 | [US-006](../../user-stories/US-006.md) | smoke | Agente instalado en VM Windows/Linux arranca como servicio y el heartbeat es aceptado por la API. | NO EJECUTADO | Empaquetado systemd/polkit/scripts Linux y Windows Service/scripts PowerShell implementados y verificados localmente (unit, `systemd-analyze verify`, sintaxis Bash/PowerShell, cross-build/vet Windows); instalación en VM y heartbeat como servicio pendientes (`S1-DEBT-02`) |
| UNIT-S1-006-01 | [US-006](../../user-stories/US-006.md) | unit | Backoff exponencial con tope, jitter dentro de rango y parseo de configuración. | PASS | `agent/internal/agent/agent_test.go` (`TestLoadConfig`, `TestBackoff`, `TestCapabilitiesReportOnlyImplementedCommands`), `config_test.go` (`ParseEnvFile`, `LoadConfigWithFile`, precedencia env/archivo y errores), `agent/cmd/samba-agent/service_test.go` (`serviceArgs`, sin enrollment code embebido), `service_other_test.go` |
| INT-S1-006-01 | [US-006](../../user-stories/US-006.md) | integration | Heartbeat actualiza last_seen y estado online; sin heartbeat pasa a stale/offline según umbral. | PASS | `internal/store/integration_test.go` (`RecordHeartbeat`), `TestIntegrationSweepDeviceLivenessAcrossTenants`, `internal/httpapi/integration_test.go` (heartbeat/capabilities) |
| E2E-S1-006-01 | [US-006](../../user-stories/US-006.md) | e2e | Enrolar agente, cortar red, reconectar y reiniciar el equipo: la identidad se conserva y el heartbeat se reanuda. | PARCIAL | `scripts/e2e-s1.sh` reinicia el proceso agente con el mismo `state.json`: `enrolled`=1, heartbeat reanudado, identidad conservada; corte de red/equipo real no ejecutado (backoff cubierto en unit) |
| SMK-S1-007-01 | [US-007](../../user-stories/US-007.md) | smoke | Crear comando permitido, el agente lo recibe, ackea y reporta SUCCEEDED. | PASS (local) | Backend + agente: `TestIntegrationSignedCommandLifecycleAuditAndIsolation` (ciclo hasta `SUCCEEDED` con dispositivo simulado), `TestAgentProcessesSignedScreenshotAndDeduplicates` (executor stub `SUCCEEDED`), `scripts/e2e-s1.sh` (agente real recibe/ackea/reporta `FAILED` limpio por headless y `SUCCEEDED` con captura real Xvfb+ffmpeg); captura Windows/VM pendiente en SMK-S1-008-01 |
| UNIT-S1-007-01 | [US-007](../../user-stories/US-007.md) | unit | JSON canónico estable; firma válida aceptada y firma alterada rechazada; idempotencia por command_id. | PASS | `internal/commands/sign_test.go` (`TestCanonicalJSONStable`, `TestNormalizePayloadAllowlist`, `TestSignVerifyAndTamper`), `agent/internal/agent/commands_test.go` (firma/TTL/tenant/dispositivo/allowlist, dedupe, subida de screenshot y fallo de subida) |
| INT-S1-007-01 | [US-007](../../user-stories/US-007.md) | integration | Dos workers/agentes compiten por el mismo comando: solo uno lo ejecuta y el otro recibe DUPLICADO/EN_PROCESO. | PASS | `TestIntegrationCommandExpiryCancelAndConcurrentClaim`: 4 heartbeats concurrentes → exactamente 1 recibe el comando; ACKs concurrentes → 1 OK y 1 `409`; duplicados `409 duplicate/in_progress` |
| INT-S1-007-02 | [US-007](../../user-stories/US-007.md) | integration | Comando vencido o cancelado no se despacha y queda auditado. | PASS | `TestIntegrationCommandExpiryCancelAndConcurrentClaim` (vencido no despachado, `EXPIRED` + auditoría `command.expired`; cancelado no despachado; cancelar terminal `409`) |
| E2E-S1-007-01 | [US-007](../../user-stories/US-007.md) | e2e | Operador envía screenshot firmado, el agente lo ejecuta, el resultado aparece en el panel y en auditoría. | PASS (local) | `scripts/e2e-s1.sh` (`PASS=78 FAIL=0`): firma `dev-1`, replay idempotente, agente real con headless `FAILED` limpio y con Xvfb+ffmpeg `SUCCEEDED` + PNG subido/descargado/verificado, auditoría completa; `scripts/ui-smoke.cjs` (`PASS=38 FAIL=0`) muestra captura autenticada; falta piloto real/Windows |
| SMK-S1-008-01 | [US-008](../../user-stories/US-008.md) | smoke | Screenshot en VM Windows con sesión y en Linux X11 devuelve imagen válida. | PARCIAL | Linux X11 real local con `Xvfb` + `ffmpeg -f x11grab`: `scripts/e2e-s1.sh` E2E-S1-008/009 `SUCCEEDED` (`tool=ffmpeg`), PNG mágico `89504e470d0a1a0a`, bytes y SHA-256 verificados contra metadata, descarga `image/png` OK; pendiente VM Windows/Session 1 (broker `S1-DEBT-01`) y VM Linux/Wayland (`S1-DEBT-03`) |
| UNIT-S1-008-01 | [US-008](../../user-stories/US-008.md) | unit | Detección de capability screenshot/reboot y validación de parámetros. | PASS | `TestCapabilitiesReportOnlyImplementedCommands`, `agent/internal/agent/executor_test.go` (headless/Wayland/X11 con fallback ffmpeg/PNG inválido/reboot Linux/Windows/payload inválido, timeout, salida ausente/vacía/oversize, fallback `shutdown`), `commands_test.go` (`UploadScreenshot` y metadata) |
| INT-S1-008-01 | [US-008](../../user-stories/US-008.md) | integration | Comando screenshot sin display devuelve FAILED con error claro y no deja el comando colgado. | PASS | `scripts/e2e-s1.sh` agente real headless: comando termina `FAILED`, `attempts=1`, `errorText` menciona `screenshot`, agente sigue activo; `screenshots_integration_test.go`: upload/descarga PNG, commandId, validaciones, 413 oversize, cross-tenant 403 auditado, missing 404, scope de sitio (200 en proyecto/sitio, 403 auditado en client-level); `TestScreenshotHeadlessFailsClean` |
| E2E-S1-008-01 | [US-008](../../user-stories/US-008.md) | e2e | Reboot en VM: comando pasa a RUNNING, dispositivo queda offline y al volver reporta SUCCEEDED/VERIFIED. | NO EJECUTADO | Reboot real en VM no ejecutado; cubierto con comandos inyectados en `TestRebootLinuxDelayAndImmediate`, `TestRebootWindowsAndFailure` y `TestAgentRebootPersistsPreRebootAndReconcilesAfterBoot` |
| SMK-S1-009-01 | [US-009](../../user-stories/US-009.md) | smoke | Login, abrir lista de dispositivos y ver el dispositivo del piloto en estado online. | PASS (local) | `scripts/ui-smoke.cjs` `PASS=38 FAIL=0` (login, lista, filtros, detalle, captura); `scripts/e2e-s1.sh` dispositivo real `online` en lista/detalle API. Piloto real pendiente de UAT |
| UNIT-S1-009-01 | [US-009](../../user-stories/US-009.md) | unit | Cálculo de estado con umbrales normal/crítico e histéresis. | PASS | `internal/liveness/liveness_test.go`, `internal/config/config_test.go` |
| INT-S1-009-01 | [US-009](../../user-stories/US-009.md) | integration | Heartbeat actualiza last_seen; al dejar de recibir pasa a stale y luego offline según configuración. | PASS | `TestIntegrationSweepDeviceLivenessAcrossTenants`, `TestIntegrationDeviceListFiltersPaginationAndValidation` (filtros/paginación/validación 400), `tokens_integration_test.go` (rotación/revocación/auditoría/cross-tenant/scope por proyecto-sitio) |
| E2E-S1-009-01 | [US-009](../../user-stories/US-009.md) | e2e | Flujo operador: login → dispositivo → detalle → enviar screenshot → ver resultado y auditoría. | PARCIAL | `scripts/ui-smoke.cjs` cubre login → lista → detalle → envío screenshot (QUEUED) → auditoría → cancelación y render de captura como data URL PNG; `scripts/e2e-s1.sh` cubre dispositivo real → comando screenshot Xvfb → resultado `SUCCEEDED` + subida/descarga + auditoría. Falta flujo completo en navegador con captura de agente real y piloto 1–2 equipos |

## 3. Ejecución y evidencia (commits `2722e8e` + `2ce3d83`, 2026-12-23; tests/cobertura `4db1fd6`, 2026-12-26)

| Set / check | Comando | Commit | Entorno | Resultado | Conteo |
|---|---|---|---|---|---|
| Lint/vet | `gofmt -l` + `go vet ./...` + `go vet -tags=integration ./...` | `2ce3d83` | Linux local | PASS | sin salida / exit 0 |
| OpenAPI | `./scripts/generate.sh` / `go run ./cmd/openapi-check` | `2ce3d83` | Linux local | PASS | `paths=35, schemas=60, examples=valid, breaking_changes=0` |
| Unit | `go test -count=1 ./...` | `2ce3d83` | Linux local | PASS | `17` paquetes `ok`, `2` sin tests (`cmd/seed`, `pkg/openapiclient`) |
| Integration + contract | `go test -tags=integration -p 1 -count=1 ./...` | `2ce3d83` | PostgreSQL 16 dev `127.0.0.1:55432` | PASS | `17` paquetes `ok`, `2` sin tests |
| Smoke | `./scripts/smoke.sh` | `2ce3d83` | API local `127.0.0.1:18081` + PostgreSQL dev | PASS | `PASS=28 FAIL=0` |
| E2E S0 (regresión) | `./scripts/e2e-s0.sh` | `2ce3d83` | API local + PostgreSQL dev | PASS | `PASS=12 FAIL=0` |
| E2E S1 | `./scripts/e2e-s1.sh` | `2ce3d83` | API+agente local, PostgreSQL dev, Xvfb `:90` + ffmpeg | PASS | `PASS=78 FAIL=0` |
| UI smoke (opcional) | `scripts/ui-smoke.cjs` (Chromium headless vía Playwright) | `2ce3d83` | API local `127.0.0.1:18081` + Chrome 158 | PASS | `PASS=38 FAIL=0` |
| Cross build/vet | `GOOS=linux/windows GOARCH=amd64 go build ./agent/cmd/samba-agent` + `go vet` Windows | `2ce3d83` | Linux local | PASS | 2/2 binarios, vet Windows OK |
| Empaquetado | `systemd-analyze verify` (ruta local) + `bash -n` + parser PowerShell | `2ce3d83` | Linux local | PASS | unit OK, scripts OK |
| Cobertura | `make test-cover` + medición cruzada de archivos modificados | `4db1fd6` | Linux local + PostgreSQL | PASS (umbral) | global `39.1%`; archivos nuevos/modificados no generados `82.9%` (787/949); umbral ≥80% alcanzado |
| Vulnerabilidades | `make vuln` (`govulncheck ./...`) | `2ce3d83` | Linux local | PASS | `No vulnerabilities found.` |

Logs reproducibles en [`evidence/sprint-01/`](../../evidence/sprint-01/RESULTS.md).

## 4. Criterios de aceptación del set (`docs/delivery/README.md` §6)

- [ ] Smoke 100% verde en el entorno objetivo: automatización local verde (`smoke.sh` 28/28),
      pero faltan smoke en VM Windows/Linux con servicio instalado y captura Windows/Wayland real.
- [x] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% o umbral acordado: unit verde
      (`17` paquetes); cobertura medida en `4db1fd6` (`39.1%` global con cliente generado;
      **`82.9%`** — 787/949 — en archivos nuevos/modificados no generados); umbral ≥80% alcanzado
      y `S1-DEBT-06` cerrado localmente.
- [x] Integration 100% verde contra PostgreSQL real, sin mocks de DB en rutas críticas.
- [ ] E2E de flujos críticos verde con evidencia: automatizado local verde (`e2e-s1.sh` 78/78
      con captura X11 real, `e2e-s0.sh` 12/12, UI `38/38`); faltan reboot real en VM,
      captura Windows Session 1, Wayland real y flujo navegador con captura de agente real.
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
  - La unidad systemd incluía `SupplementaryGroups=video render`, que impediría arrancar si
    algún grupo no existe; se eliminó y la pertenencia se gestiona en `install-linux.sh` solo
    cuando el grupo existe (commit `2ce3d83`).
- [x] Evidencia con commit, entorno, fecha y responsable registrada en
      [`evidence/sprint-01/RESULTS.md`](../../evidence/sprint-01/RESULTS.md).

## 5. Defectos / pendientes abiertos

| ID | Severidad propuesta | Descripción | Impacto en gate | Dueño |
|---|---|---|---|---|
| S1-DEBT-01 | P1 | Broker Windows Session 1 + captura Windows no implementados; `screenshot.supported=false` en Windows. | Bloquea AC de US-008 y UAT piloto Windows. | Agent |
| S1-DEBT-02 | P1 (parcial) | Empaquetado systemd endurecido + polkit + scripts Linux y Windows Service (`-install-service`/`-uninstall-service`, recuperación, Event Log) implementados y verificados localmente en `2ce3d83`; falta instalación/operación real en VMs Windows/Linux y SQLite local sigue diferida a JSON/JSONL documentado. | Bloquea AC1 de US-006 y smoke VM hasta la prueba real en VM. | Agent |
| S1-DEBT-03 | P1 (parcial) | Captura X11 real local con Xvfb+ffmpeg, subida `POST /v1/screenshots` (RLS, SHA-256, 25 MiB), descarga autenticada `GET /v1/screenshots/{id}` y render en consola implementados y verdes en `2722e8e` (`e2e-s1` 78/78, UI 38/38). Pendientes: reboot real en VM, Wayland real y flujo navegador con captura de agente real. | Bloquea AC de US-008 / E2E-008 y cierre de US-009 hasta VM/Wayland real. | Agent + Backend |
| S1-DEBT-04 | P1 | UAT en 1–2 equipos piloto sin ejecutar ni firmar; 10/10 casos pendientes. | Bloquea gate S1. | PO/QA |
| S1-DEBT-05 | P2 (resuelto localmente) | Rotación/revocación de token de dispositivo implementada en `2722e8e` (`POST /v1/devices/{deviceId}/tokens/rotate\|revoke`, scope, cross-tenant auditado, integración verde). Pendiente code review/UAT como parte de US-005. | Ya no bloquea alcance funcional local; se cierra con revisión y UAT. | Backend |
| S1-DEBT-06 | P2 (resuelto localmente) | Cobertura medida en `4db1fd6`: `39.1%` global (incluye cliente OpenAPI generado) y **`82.9%`** (787/949) en archivos nuevos/modificados no generados, sobre el umbral ≥80%, con pruebas de fallos del ejecutor y autorización por scope. `make vuln`/`govulncheck` sin vulnerabilidades conocidas (2026-12-23; dependencias sin cambios). | Ya no bloquea por umbral de cobertura; se cierra con revisión independiente como parte del gate. | QA/Security |

No se declara "sin defectos": los pendientes P1 anteriores bloquean el cierre del gate.

## 6. Conclusión para el gate

- Automatización local S1 en verde tras `2722e8e` + `2ce3d83` (y tests/cobertura `4db1fd6`):
  `unit` (17 paquetes `ok`), `integration/contract` (17 paquetes `ok`), OpenAPI 35 paths/60
  schemas, `smoke` 28/28, `e2e-s1` 78/78 (incluye captura Xvfb+ffmpeg y subida/descarga PNG),
  `e2e-s0` 12/12, UI smoke 38/38, cross builds Linux/Windows, `systemd-analyze verify`, sintaxis
  de scripts Bash/PowerShell, `govulncheck` sin vulnerabilidades y cobertura medida (39.1%
  global; 82.9% en código nuevo/modificado, umbral ≥80% cumplido).
- Persisten pruebas reales VM/Windows/Session 1, servicio instalado y en operación, reboot real
  en VM, Wayland real, UAT de piloto firmada, code review y aprobaciones.
- **Resultado:** **PARCIAL — GATE S1 NO APROBADO.** Ninguna historia de S1 se marca `Done` y no
  se inicia S2.
