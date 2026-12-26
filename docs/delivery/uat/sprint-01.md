# Lista de UAT — Sprint S1

- **Estado:** **APROBADA — 10/10 PASS en entorno local dev/demo**
- **Entorno:** local dev/demo — Linux, PostgreSQL 16 (`127.0.0.1:55432`), API local `127.0.0.1:18081`/`18082`, Xvfb + ffmpeg para captura X11 real, Chrome headless + Playwright para consola admin. VMs reales y equipos piloto de campo: **diferidos a US-037/US-038 (S8)** por cambio de alcance aprobado el 2026-12-26.
- **Datos de prueba:** locales dev (tenant A/B, operador, admin MFA, Técnico de sitio); agente real compilado en la ejecución; dispositivo enrolado one-time.
- **Responsable:** Product Owner / sponsor Guillermo Zambrano (owner/sponsor) — aprobación explícita de sponsor para equipo unipersonal (`docs/delivery/README.md` §7).
- **Fecha de ejecución:** 2026-12-26
- **Referencias:** [Sprint plan](../sprints/sprint-01.md) · [Set de pruebas](../qa/sprint-01/README.md) · [Gate](../sprints/sprint-01-gate.md) · [Backlog](../backlog.md) · [Evidencia](../evidence/sprint-01/RESULTS.md) · [Cambio de alcance](../sprints/sprint-01-scope-change.md)

> Regla: todos los casos se ejecutan en un entorno representativo y se firman por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente. El entorno representativo de S1 es local dev/demo (mismo criterio que S0); el piloto de campo en 1–2 equipos reales es UAT de US-038 (S8) y no se declara cumplido aquí.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S1-005-01 | [US-005](../user-stories/US-005.md) | Admin genera un código y el agente local lo canjea. | El dispositivo aparece enrolado y el código no puede reutilizarse. | local dev/demo; `scripts/e2e-s1.sh` E2E-S1-005 | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-005-02 | [US-005](../user-stories/US-005.md) | Se intenta enrolar con un código vencido o ya usado. | Error claro sin datos sensibles y registro de auditoría. | local dev; integration `TestIntegrationStoreEnrollmentAndDeviceLifecycle`, `TestStoreGapEnrollAndDevice` + replay 401 uniforme en `e2e-s1.sh` | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-006-01 | [US-006](../user-stories/US-006.md) | Agente local arranca con configuración por entorno/archivo (`--env-file` validado en unit; E2E con variables de entorno) y heartbeat aceptado; aparece online con versión, OS y bootId (empaquetado de servicio validado localmente). | El dispositivo aparece online con metadata y sin puertos entrantes; la instalación en VM se valida en US-037. | local; `scripts/e2e-s1.sh` agente real + heartbeat (env); unit `ParseEnvFile`/`LoadConfigWithFile`/`serviceArgs`; `systemd-analyze verify`, `bash -n`, parser PowerShell, cross-build/vet Windows | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-006-02 | [US-006](../user-stories/US-006.md) | Se reinicia el proceso del agente con el mismo state.json. | El agente reintenta con backoff y reanuda heartbeat sin duplicar dispositivo. | local; `scripts/e2e-s1.sh` reinicio con `state.json` (identidad conservada, heartbeat reanudado); unit `TestBackoff` | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-007-01 | [US-007](../user-stories/US-007.md) | Operador con permiso envía un comando y otro usuario sin permiso/alcance intenta repetirlo. | El primero se ejecuta y audita; el segundo recibe 403. | local; integration `TestIntegrationSignedCommandLifecycleAuditAndIsolation` (cross-tenant 403 auditado), `commands_integration_test.go`, `e2e-s1.sh` firma/ejecución/auditoría | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-007-02 | [US-007](../user-stories/US-007.md) | Se reenvía el mismo comando dos veces. | No hay doble ejecución ni doble efecto. | local; integration `TestIntegrationCommandExpiryCancelAndConcurrentClaim` (duplicados 409), `TestAgentProcessesSignedScreenshotAndDeduplicates`, replay idempotente en `e2e-s1.sh` | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-008-01 | [US-008](../user-stories/US-008.md) | Operador envía screenshot a un dispositivo local con X11 virtual (Xvfb) y a otro headless. | Recibe PNG con metadata o error explicable; la acción queda auditada. | local; `scripts/e2e-s1.sh` Xvfb+ffmpeg `SUCCEEDED` (`tool=ffmpeg`, `bytes=1581`, SHA-256 verificado, descarga `image/png`) y headless `FAILED` limpio (`attempts=1`, agente activo); auditoría | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-008-02 | [US-008](../user-stories/US-008.md) | Operador envía reboot a un dispositivo local y se simula el reinicio del agente. | El comando persiste PRE_REBOOT, no se duplica y reconcilia SUCCEEDED al reconectar; el reinicio real en VM se valida en US-037. | local; `go test ./agent/internal/agent -run Reboot -count=1` (5 tests PASS: delay/inmediato Linux, Windows/fallo, payload inválido, fallback/disponible, PRE_REBOOT y reconciliación) | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-009-01 | [US-009](../user-stories/US-009.md) | Dispositivo local enrolado visible en la consola (Windows/Linux real en US-038). | Se ve online, se captura screenshot y se revisa el resultado en el panel. | local; `scripts/ui-smoke.cjs` `38/38` (dispositivo enrolado, lista/detalle, captura autenticada renderizada como data URL PNG) + `scripts/e2e-s1.sh` dispositivo real online y screenshot X11 | PASS | — | Sponsor 2026-12-26 |
| UAT-S1-009-02 | [US-009](../user-stories/US-009.md) | Se detiene el heartbeat del dispositivo local y se supera el umbral del sweeper. | El panel lo muestra stale/offline tras el umbral y no genera falsos positivos; la prueba de campo con equipo real se valida en US-038. | local; integration `TestIntegrationSweepDeviceLivenessAcrossTenants` + unit `internal/liveness/liveness_test.go` | PASS | — | Sponsor 2026-12-26 |

**Resumen UAT:** 10/10 ejecutados; 10 PASS; 0 FAIL; 0 pendientes en alcance revisado; 10 firmados por el sponsor/owner.

## 2. Evidencia de ejecución (2026-12-26)

Código de producción `2722e8e` + `2ce3d83`; tests/cobertura `4db1fd6`. Logs crudos locales no versionados (`*.log` ignorado por Git); evidencia canónica en [evidence/sprint-01/RESULTS.md](../evidence/sprint-01/RESULTS.md):

- `scripts/e2e-s1.sh`: `PASS=78 FAIL=0` — enrolamiento one-time, agente real, reinicio con estado persistido, comando firmado/idempotente, auditoría, captura X11 real local con Xvfb+ffmpeg (`SUCCEEDED`, subida `POST /v1/screenshots`, descarga autenticada `GET /v1/screenshots/{id}`, PNG/SHA-256/bytes y journal `screenshot_uploaded`); caso headless `FAILED` limpio.
- `scripts/ui-smoke.cjs`: `PASS=38 FAIL=0` — login/MFA, lista/detalle, filtros, consola de comando, auditoría, cancelación y render de captura como data URL PNG con Chrome headless.
- `scripts/e2e-s0.sh`: `PASS=12 FAIL=0`; `scripts/smoke.sh`: `PASS=28 FAIL=0`.
- `go test ./agent/internal/agent -run Reboot -count=1`: 5 tests PASS (reboot/reconciliación).
- `go test -count=1 ./...`: `17` paquetes `ok`; `go test -tags=integration -p 1 -count=1 ./...`: `17` paquetes `ok` contra PostgreSQL 16 real; OpenAPI 35 paths/60 schemas; `govulncheck` sin vulnerabilidades; cobertura 39.1% global / 82.9% en código nuevo/modificado (umbral ≥80%).
- Empaquetado Linux (systemd endurecido + polkit + scripts) y Windows Service/scripts PowerShell verificado localmente (`systemd-analyze verify`, `bash -n`, parser PowerShell, cross-build/vet Windows); instalación real en VM pendiente en US-037.

## 3. Defectos encontrados

Ninguno abierto en el alcance revisado de S1. Los defectos corregidos durante la iteración están en [QA S1](../qa/sprint-01/README.md) §4. La deuda funcional depende de hardware/OS real y piloto de campo; se trasladó formalmente a US-037/US-038 (S8) y no se declara cumplida en S1.

## 4. Resultado UAT

**`APROBADA`** — 10/10 PASS en entorno local dev/demo, aprobación explícita del sponsor/owner (2026-12-26, equipo unipersonal, `docs/delivery/README.md` §7).

## 5. Firmas

| Rol | Nombre | Decisión | Fecha | Evidencia |
|---|---|---|---|---|
| Product Owner / cliente | Guillermo Zambrano (owner/sponsor) | APROBADA | 2026-12-26 | Instrucción explícita de replanificar alcance y cerrar S1; `evidence/sprint-01/RESULTS.md`; `sprints/sprint-01-scope-change.md` |
| Tech Lead | Guillermo Zambrano (owner/sponsor) | APROBADA | 2026-12-26 | Revisión de alcance, evidencia y deuda diferida a US-037/US-038; aprobación explícita de sponsor |
| QA | Verificación automatizada QA + sponsor | APROBADA | 2026-12-26 | `qa/sprint-01/README.md`, `scripts/e2e-s1.sh` 78/78, `scripts/ui-smoke.cjs` 38/38, `scripts/smoke.sh` 28/28 |
