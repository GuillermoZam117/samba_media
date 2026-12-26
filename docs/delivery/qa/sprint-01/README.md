# Set de pruebas — Sprint S1

> **Estado de ejecución:** **COMPLETO EN ALCANCE REVISADO — 100% PASS local/demo.**
> **Gate S1:** **APROBADO** el 2026-12-26 (alcance revisado aprobado por el PO/sponsor; ver [cambio de alcance](../../sprints/sprint-01-scope-change.md)).
> **Diferido formalmente a S8 (no waiver):** matriz OS real en VMs/Windows Session 1/Wayland/reboot → [US-037](../../user-stories/US-037.md); piloto de campo 1–2 equipos y UAT de campo → [US-038](../../user-stories/US-038.md).

- **Sprint plan:** [sprint-01.md](../../sprints/sprint-01.md)
- **Gate:** [sprint-01-gate.md](../../sprints/sprint-01-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-01.md](../../uat/sprint-01.md)
- **Evidencia canónica:** [evidence/sprint-01/RESULTS.md](../../evidence/sprint-01/RESULTS.md)
- **Commits de código verificados:** `2722e8e` (capturas + ciclo de tokens) y `2ce3d83`
  (servicio/empaquetado + tooling) en `main`; `4db1fd6` solo tests/cobertura.

## 1. Resumen por set

| Set | Planificados | Ejecutados | PASS | PARCIAL | NO EJECUTADO | FAIL | Evidencia |
|---|---|---|---|---|---|---|---|
| Smoke | 5 | 5 | 5 | 0 | 0 | 0 | `scripts/smoke.sh` (`28/28`), `scripts/e2e-s1.sh` (`78/78`), `scripts/ui-smoke.cjs` (`38/38`) |
| Unit | 5 | 5 | 5 | 0 | 0 | 0 | `go test -count=1 ./...` (`17` paquetes `ok`) |
| Integration | 6 | 6 | 6 | 0 | 0 | 0 | `go test -tags=integration -p 1 -count=1 ./...` (`17` paquetes `ok`, incluye contract tests) |
| E2E | 5 | 5 | 5 | 0 | 0 | 0 | `./scripts/e2e-s1.sh` (`PASS=78 FAIL=0`), `./scripts/e2e-s0.sh` (`PASS=12 FAIL=0`), `scripts/ui-smoke.cjs` (`PASS=38 FAIL=0`), tests de reboot del agente |

> Todos los casos se ejecutan en el entorno local/demo definido en el alcance revisado. La matriz
> OS real (Windows Session 1, Wayland, servicio y reboot en VM) y el piloto de campo no son casos
> de S1 tras el cambio de alcance aprobado el 2026-12-26: son US-037 y US-038 (S8) con su propio
> set de pruebas y UAT.

## 2. Casos planificados y resultado

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S1-005-01 | [US-005](../../user-stories/US-005.md) | smoke | Crear enrolamiento y canjearlo con un cliente de prueba devuelve token y dispositivo. | PASS | `scripts/e2e-s1.sh` E2E-S1-005: crear enrolamiento, agente real recibe `deviceId`/`token`; replay 401 `invalid_enrollment` |
| UNIT-S1-005-01 | [US-005](../../user-stories/US-005.md) | unit | Generador de códigos usa entropía suficiente; hash y comparación en tiempo constante. | PASS | `internal/store/helpers_test.go` (`TestHashSecret` SHA-256), `internal/httpapi/device_handlers_test.go` (rate limit); código 16 bytes aleatorios (256 bits, base32) y verificación por hash de BD sin comparar secreto en claro |
| INT-S1-005-01 | [US-005](../../user-stories/US-005.md) | integration | Código vencido, reutilizado y con intentos agotados devuelve 4xx; el dispositivo no se duplica. | PASS | `TestIntegrationStoreEnrollmentAndDeviceLifecycle`, `TestStoreGapEnrollAndDevice` (vencido, `max_attempts`, reuso, token vencido), `TestIntegrationPlatformAdminContextSwitchEnrollmentAndHeartbeat` (reuso 401) |
| E2E-S1-005-01 | [US-005](../../user-stories/US-005.md) | e2e | Admin crea código, dispositivo se enrola y el heartbeat inicial autentica con el token emitido. | PASS | `scripts/e2e-s1.sh`: login operator con `enrollments:write`, enrolamiento one-time, agente real persiste `state.json` (`0600`) y heartbeat autenticado; replay del código `401` |
| SMK-S1-006-01 | [US-006](../../user-stories/US-006.md) | smoke | El agente local arranca con configuración por archivo/env (E2E con variables de entorno; `--env-file` en unit), envía heartbeat aceptado por la API y el empaquetado de servicio valida localmente (systemd-analyze, bash -n, parser PowerShell, cross-build). | PASS | `scripts/e2e-s1.sh` arranca el agente real y valida heartbeat online; unit `ParseEnvFile`/`LoadConfigWithFile`/`serviceArgs`; `systemd-analyze verify`, `bash -n`, parser PowerShell y cross-build/vet Windows OK |
| UNIT-S1-006-01 | [US-006](../../user-stories/US-006.md) | unit | Backoff exponencial con tope, jitter dentro de rango y parseo de configuración. | PASS | `agent/internal/agent/agent_test.go` (`TestLoadConfig`, `TestBackoff`, `TestCapabilitiesReportOnlyImplementedCommands`), `config_test.go` (`ParseEnvFile`, `LoadConfigWithFile`, precedencia env/archivo y errores), `agent/cmd/samba-agent/service_test.go` (`serviceArgs`, sin enrollment code embebido), `service_other_test.go` |
| INT-S1-006-01 | [US-006](../../user-stories/US-006.md) | integration | Heartbeat actualiza last_seen y estado online; sin heartbeat pasa a stale/offline según umbral. | PASS | `internal/store/integration_test.go` (`RecordHeartbeat`), `TestIntegrationSweepDeviceLivenessAcrossTenants`, `internal/httpapi/integration_test.go` (heartbeat/capabilities) |
| E2E-S1-006-01 | [US-006](../../user-stories/US-006.md) | e2e | Enrolar agente local, reiniciar el proceso con el mismo state.json y reconectar heartbeat: la identidad se conserva y el backoff/jitter se valida; corte de red físico/reinicio de VM en US-037. | PASS | `scripts/e2e-s1.sh` reinicia el proceso agente con el mismo `state.json`: `enrolled`=1, heartbeat reanudado, identidad conservada; backoff/jitter cubiertos en unit; corte de red físico/reinicio de VM en US-037 |
| SMK-S1-007-01 | [US-007](../../user-stories/US-007.md) | smoke | Crear comando permitido, el agente lo recibe, ackea y reporta SUCCEEDED. | PASS | `TestIntegrationSignedCommandLifecycleAuditAndIsolation` (ciclo hasta `SUCCEEDED`), `TestAgentProcessesSignedScreenshotAndDeduplicates`, `scripts/e2e-s1.sh` (agente real recibe/ackea/reporta `FAILED` limpio por headless y `SUCCEEDED` con captura real Xvfb+ffmpeg) |
| UNIT-S1-007-01 | [US-007](../../user-stories/US-007.md) | unit | JSON canónico estable; firma válida aceptada y firma alterada rechazada; idempotencia por command_id. | PASS | `internal/commands/sign_test.go` (`TestCanonicalJSONStable`, `TestNormalizePayloadAllowlist`, `TestSignVerifyAndTamper`), `agent/internal/agent/commands_test.go` (firma/TTL/tenant/dispositivo/allowlist, dedupe, subida de screenshot y fallo de subida) |
| INT-S1-007-01 | [US-007](../../user-stories/US-007.md) | integration | Dos workers/agentes compiten por el mismo comando: solo uno lo ejecuta y el otro recibe DUPLICADO/EN_PROCESO. | PASS | `TestIntegrationCommandExpiryCancelAndConcurrentClaim`: 4 heartbeats concurrentes → exactamente 1 recibe el comando; ACKs concurrentes → 1 OK y 1 `409`; duplicados `409 duplicate/in_progress` |
| INT-S1-007-02 | [US-007](../../user-stories/US-007.md) | integration | Comando vencido o cancelado no se despacha y queda auditado. | PASS | `TestIntegrationCommandExpiryCancelAndConcurrentClaim` (vencido no despachado, `EXPIRED` + auditoría `command.expired`; cancelado no despachado; cancelar terminal `409`) |
| E2E-S1-007-01 | [US-007](../../user-stories/US-007.md) | e2e | Operador envía screenshot firmado, el agente lo ejecuta, el resultado aparece en el panel y en auditoría. | PASS | `scripts/e2e-s1.sh` (`PASS=78 FAIL=0`): firma `dev-1`, replay idempotente, agente real con headless `FAILED` limpio y con Xvfb+ffmpeg `SUCCEEDED` + PNG subido/descargado/verificado, auditoría completa; `scripts/ui-smoke.cjs` (`PASS=38 FAIL=0`) muestra captura autenticada |
| SMK-S1-008-01 | [US-008](../../user-stories/US-008.md) | smoke | Screenshot en Linux X11 (Xvfb+ffmpeg) devuelve PNG válido y headless falla limpio; cross-build/parser Windows valida el adaptador base. | PASS | `scripts/e2e-s1.sh`: Linux X11 real con `Xvfb`+`ffmpeg -f x11grab` `SUCCEEDED` (`tool=ffmpeg`), PNG mágico `89504e470d0a1a0a`, bytes/SHA-256 verificados y descarga `image/png`; headless `FAILED` limpio; builds/parser/vet Windows OK |
| UNIT-S1-008-01 | [US-008](../../user-stories/US-008.md) | unit | Detección de capability screenshot/reboot, validación de parámetros y máquina de estados de reboot/reconciliación. | PASS | `TestCapabilitiesReportOnlyImplementedCommands`, `agent/internal/agent/executor_test.go` (headless/Wayland/X11 con fallback ffmpeg/PNG inválido/reboot Linux/Windows/payload inválido, timeout, salida ausente/vacía/oversize, fallback `shutdown`), `commands_test.go` (`UploadScreenshot`, metadata, `TestAgentRebootPersistsPreRebootAndReconcilesAfterBoot`) |
| INT-S1-008-01 | [US-008](../../user-stories/US-008.md) | integration | Comando screenshot sin display devuelve FAILED con error claro y no deja el comando colgado; subida/descarga con scope y cross-tenant. | PASS | `scripts/e2e-s1.sh` agente real headless: comando termina `FAILED`, `attempts=1`, `errorText` menciona `screenshot`, agente sigue activo; `screenshots_integration_test.go`: upload/descarga PNG, commandId, validaciones, 413 oversize, cross-tenant 403 auditado, missing 404, scope de sitio (200 en proyecto/sitio, 403 auditado en client-level); `TestScreenshotHeadlessFailsClean` |
| E2E-S1-008-01 | [US-008](../../user-stories/US-008.md) | e2e | Screenshot real X11 con Xvfb+ffmpeg sube PNG, se descarga autenticado y queda en auditoría; reboot simulado persiste PRE_REBOOT y reconcilia SUCCEEDED (reinicio real en VM en US-037). | PASS | `scripts/e2e-s1.sh` captura/descarga/auditoría reales; `go test ./agent/internal/agent -run Reboot` PASS (`TestRebootLinuxDelayAndImmediate`, `TestRebootWindowsAndFailure`, `TestRebootRejectsInvalidPayloadAndUnknownType`, `TestRebootValidationFallbackAndUnavailable`, `TestAgentRebootPersistsPreRebootAndReconcilesAfterBoot`); reinicio real en VM en US-037 |
| SMK-S1-009-01 | [US-009](../../user-stories/US-009.md) | smoke | Login, abrir lista de dispositivos y ver el dispositivo local en estado online. | PASS | `scripts/ui-smoke.cjs` `PASS=38 FAIL=0` (login, lista, filtros, detalle, captura); `scripts/e2e-s1.sh` dispositivo real `online` en lista/detalle API |
| UNIT-S1-009-01 | [US-009](../../user-stories/US-009.md) | unit | Cálculo de estado con umbrales normal/crítico e histéresis. | PASS | `internal/liveness/liveness_test.go`, `internal/config/config_test.go` |
| INT-S1-009-01 | [US-009](../../user-stories/US-009.md) | integration | Heartbeat actualiza last_seen; al dejar de recibir pasa a stale y luego offline según configuración. | PASS | `TestIntegrationSweepDeviceLivenessAcrossTenants`, `TestIntegrationDeviceListFiltersPaginationAndValidation` (filtros/paginación/validación 400), `tokens_integration_test.go` (rotación/revocación/auditoría/cross-tenant/scope por proyecto-sitio) |
| E2E-S1-009-01 | [US-009](../../user-stories/US-009.md) | e2e | Flujo operador: login → dispositivo → detalle → enviar screenshot → ver resultado y auditoría. | PASS | `scripts/ui-smoke.cjs` cubre login → lista → detalle → envío screenshot (QUEUED) → auditoría → cancelación y render de captura como data URL PNG; `scripts/e2e-s1.sh` cubre dispositivo real → comando screenshot Xvfb → resultado `SUCCEEDED` + subida/descarga + auditoría |

## 3. Ejecución y evidencia (commits `2722e8e` + `2ce3d83`, 2026-12-23; tests/cobertura `4db1fd6`, 2026-12-26)

| Set / check | Comando | Commit | Entorno | Resultado | Conteo |
|---|---|---|---|---|---|
| Lint/vet | `gofmt -l` + `go vet ./...` + `go vet -tags=integration ./...` | `2ce3d83` | Linux local | PASS | sin salida / exit 0 |
| OpenAPI | `./scripts/generate.sh` / `go run ./cmd/openapi-check` | `2ce3d83` | Linux local | PASS | `paths=35, schemas=60, examples=valid, breaking_changes=0` |
| Unit | `go test -count=1 ./...` | `2ce3d83` / `4db1fd6` | Linux local | PASS | `17` paquetes `ok`, `2` sin tests (`cmd/seed`, `pkg/openapiclient`) |
| Integration + contract | `go test -tags=integration -p 1 -count=1 ./...` | `2ce3d83` / `4db1fd6` | PostgreSQL 16 dev `127.0.0.1:55432` | PASS | `17` paquetes `ok`, `2` sin tests; incluye migraciones fresh/partial/idempotente |
| Smoke | `./scripts/smoke.sh` | `2ce3d83` | API local `127.0.0.1:18081` + PostgreSQL dev | PASS | `PASS=28 FAIL=0` |
| E2E S0 (regresión) | `./scripts/e2e-s0.sh` | `2ce3d83` | API local + PostgreSQL dev | PASS | `PASS=12 FAIL=0` |
| E2E S1 | `./scripts/e2e-s1.sh` | `2ce3d83` | API+agente local, PostgreSQL dev, Xvfb `:90` + ffmpeg | PASS | `PASS=78 FAIL=0` |
| UI smoke | `scripts/ui-smoke.cjs` (Chromium headless vía Playwright) | `2ce3d83` | API local `127.0.0.1:18081` + Chrome 158 | PASS | `PASS=38 FAIL=0` |
| Reboot/reconciliación | `go test ./agent/internal/agent -run Reboot -count=1` | `4db1fd6` | Linux local | PASS | 5 tests `PASS` |
| Cross build/vet | `GOOS=linux/windows GOARCH=amd64 go build ./agent/cmd/samba-agent` + `go vet` Windows | `2ce3d83` | Linux local | PASS | 2/2 binarios, vet Windows OK |
| Empaquetado | `systemd-analyze verify` (ruta local) + `bash -n` + parser PowerShell | `2ce3d83` | Linux local | PASS | unit OK, scripts OK |
| Cobertura | `make test-cover` + medición cruzada de archivos modificados | `4db1fd6` | Linux local + PostgreSQL | PASS (umbral) | global `39.1%`; archivos nuevos/modificados no generados `82.9%` (787/949); umbral ≥80% alcanzado |
| Vulnerabilidades | `make vuln` (`govulncheck ./...`) | `2ce3d83` | Linux local | PASS | `No vulnerabilities found.` (dependencias sin cambios) |

Logs reproducibles en [`evidence/sprint-01/RESULTS.md`](../../evidence/sprint-01/RESULTS.md).

## 4. Criterios de aceptación del set (`docs/delivery/README.md` §6)

- [x] Smoke 100% verde en el entorno objetivo del alcance revisado (local/demo), reproducible:
      `smoke.sh` 28/28, `e2e-s1.sh` 78/78, UI smoke 38/38.
- [x] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80%: unit verde (`17` paquetes);
      cobertura medida en `4db1fd6` (`39.1%` global con cliente generado; **`82.9%`** — 787/949 —
      en archivos nuevos/modificados no generados); umbral ≥80% alcanzado (`S1-DEBT-06` cerrado
      localmente).
- [x] Integration 100% verde contra PostgreSQL real, sin mocks de DB en rutas críticas; incluye
      migraciones fresh/partial/idempotente y contract tests.
- [x] E2E de flujos críticos verde con evidencia en el alcance revisado: `e2e-s1.sh` 78/78
      (captura X11 real, subida/descarga PNG, headless `FAILED` limpio), `e2e-s0.sh` 12/12, UI
      smoke 38/38 (render de captura) y tests de reboot/reconciliación 5/5.
- [x] Fallos intermitentes/defectos de la iteración registrados y corregidos:
  - `smoke.sh` asumía exactamente 1 dispositivo y fallaba tras ejecutar E2E S1 (que enrola un
    dispositivo real en dev); se cambió a verificar presencia del dispositivo seed y pertenencia
    al tenant A (commit `c9a7898`).
  - `e2e-s1.sh` comparaba header `Location` con `\r` de curl; corregido con `tr -d '\r'`
    (commit `c9a7898`).
  - El panel pedía `/favicon.ico` (404 en consola del navegador); se añadió `<link rel="icon"
    href="data:,">` (commit `c9a7898`).
  - El agente reportaba `screenshot.supported=true` en Windows sin broker implementado; se
    corrigió a `false` hasta implementar Session 1 (commit `eb57a07`; broker en US-037).
  - La unidad systemd incluía `SupplementaryGroups=video render`, que impediría arrancar si
    algún grupo no existe; se eliminó y la pertenencia se gestiona en `install-linux.sh` solo
    cuando el grupo existe (commit `2ce3d83`).
- [x] Evidencia con commit, entorno, fecha y responsable registrada en
      [`evidence/sprint-01/RESULTS.md`](../../evidence/sprint-01/RESULTS.md).

## 5. Defectos / deuda y seguimiento

| ID | Severidad | Descripción | Disposición | Seguimiento |
|---|---|---|---|---|
| S1-DEBT-01 | P1 (diferido) | Broker Windows Session 1 + captura Windows no implementados; `screenshot.supported=false` en Windows. | Trasladado fuera de S1 por cambio de alcance aprobado (no waiver). | [US-037](../../user-stories/US-037.md) (S8) |
| S1-DEBT-02 | Diferido (parte local cerrada) | Empaquetado systemd/polkit/scripts Linux y Windows Service implementados y verificados localmente en `2ce3d83`; instalación/operación real en VMs y SQLite local (diferida a JSON/JSONL documentado). | Parte local aceptada en S1; instalación/operación en VM y SQLite quedan fuera de S1. | [US-037](../../user-stories/US-037.md) (S8); SQLite en [US-024](../../user-stories/US-024.md) (S5) |
| S1-DEBT-03 | Cerrado local / diferido entorno real | Captura X11 real local con Xvfb+ffmpeg, subida `POST /v1/screenshots`, descarga autenticada `GET /v1/screenshots/{id}`, render en consola y máquina de estados de reboot/reconciliación implementados y verdes en `2722e8e`/`4db1fd6`. Wayland real y reboot real en VM quedan fuera de S1. | Parte local aceptada en S1; Wayland/reboot real diferidos. | [US-037](../../user-stories/US-037.md) (S8) |
| S1-DEBT-04 | Cerrado local / diferido campo | UAT local dev/demo 10/10 PASS ejecutada y firmada por el sponsor el 2026-12-26; piloto de campo con 1–2 equipos reales pendiente. | Parte local aceptada en S1; piloto de campo diferido. | [US-038](../../user-stories/US-038.md) (S8) |
| S1-DEBT-05 | P2 (resuelto localmente) | Rotación/revocación de token de dispositivo implementada en `2722e8e` (`POST /v1/devices/{deviceId}/tokens/rotate\|revoke`, scope, cross-tenant auditado, integración verde). | Resuelto y aceptado por el sponsor. | Cerrado en S1 |
| S1-DEBT-06 | P2 (resuelto localmente) | Cobertura medida en `4db1fd6`: `39.1%` global y **`82.9%`** (787/949) en archivos nuevos/modificados no generados, sobre el umbral ≥80%; `govulncheck` sin vulnerabilidades conocidas (dependencias sin cambios). | Resuelto y aceptado por el sponsor. | Cerrado en S1 |

No quedan P0/P1 abiertos en el alcance revisado de S1. La deuda diferida está registrada como
US-037/US-038 (S8) y bloquea el release US-036.

## 6. Conclusión para el gate

- Automatización local S1 en verde tras `2722e8e` + `2ce3d83` (y tests/cobertura `4db1fd6`):
  `unit` (17 paquetes `ok`), `integration/contract` (17 paquetes `ok`), OpenAPI 35 paths/60
  schemas, `smoke` 28/28, `e2e-s1` 78/78 (incluye captura Xvfb+ffmpeg y subida/descarga PNG),
  `e2e-s0` 12/12, UI smoke 38/38, reboot/reconciliación 5/5, cross builds Linux/Windows,
  `systemd-analyze verify`, sintaxis de scripts Bash/PowerShell, `govulncheck` sin
  vulnerabilidades y cobertura medida (39.1% global; 82.9% en código nuevo/modificado, umbral
  ≥80% cumplido).
- UAT local 10/10 ejecutada y firmada por el sponsor (equipo unipersonal, §7); aprobación
  explícita del sponsor registrada en el gate.
- **Resultado:** **APROBADO** (2026-12-26). US-005..US-009 `Done`; S2 habilitado para
  planificación. La matriz OS real y el piloto de campo siguen en US-037/US-038 (S8) y no se
  declara release de producto.
