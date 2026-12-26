# Evidencia de verificación — Sprint S1 (cerrado)

- **Rama:** `main`
- **Fecha:** 2026-12-23 (UTC) ejecución runtime inicial; re-ejecución local 2026-12-26; actualización de pruebas/cobertura y cierre 2026-12-26 (UTC)
- **Responsable ejecución:** agente IA (OpenCode) en entorno local del owner
- **Entorno:** Linux, Go 1.27.5 (repo fija `go 1.26.0`), PostgreSQL 16 en `127.0.0.1:55432` (contenedor dev), API local
  `127.0.0.1:18081`/`18082`, Xvfb + ffmpeg para captura X11 real, Chrome 158 + Playwright para UI smoke
- **Estado:** **CERRADO — GATE S1 APROBADO (2026-12-26)** en alcance revisado; US-005..US-009 `Done`
- **Alcance revisado:** aprobado por el PO/sponsor el 2026-12-26 ([sprint-01-scope-change.md](../../sprints/sprint-01-scope-change.md)):
  S1 valida el flujo local/demo; matriz OS real (Windows Session 1, Wayland, servicio/reboot en VM) y
  piloto de campo se trasladan a **US-037** (8 SP) y **US-038** (6 SP) en S8 (no es waiver).
- **Aprobación:** UAT local 10/10 firmada por el sponsor/owner (equipo unipersonal, `docs/delivery/README.md` §7);
  aprobación explícita del sponsor registrada en [sprint-01-gate.md](../../sprints/sprint-01-gate.md).

## Commits de código verificados

| Historia / deuda | Commit | Alcance |
|---|---|---|
| US-007 | `bea4ad21e47c93d685267be890268647a32c91da` | Firma Ed25519/JSON canónico, migración `0004_commands.sql`, outbox con lease/TTL/idempotencia, endpoints de comandos/auditoría, filtros+paginación de dispositivos, RBAC, OpenAPI 32 paths/57 schemas y cliente generado, tests. |
| US-008 | `f6320e3d9be020cea71e10a1924dd7bbc7dc1804` | Polling y verificación de comandos en el agente, ejecución allowlisted screenshot (Linux X11/Wayland/headless) y reboot (Linux/Windows), ACK/resultado, estado local `commands.json` (`0600`), `PRE_REBOOT` y reconciliación, tests. |
| US-009 | `c9a78983c5da2c58871d93ccc573956c88ff5b44` | Consola admin embebida en `/admin/` con CSP, login/MFA, lista/detalle, filtros/paginación, consola de comandos/auditoría, tests de handler y scripts `scripts/e2e-s1.sh`, `scripts/ui-smoke.cjs`, fix `scripts/smoke.sh`. |
| US-008 (fix) | `eb57a079581499c516bcb3071216e2401b39d2b3` | No anunciar `screenshot.supported=true` en Windows hasta implementar el broker Session 1 (diferido a US-037). |
| S1-DEBT-03 / S1-DEBT-05 | `2722e8e4a1f4a2dd02585ec1515afd85092296c0` | Migración `0005_screenshots.sql` + RLS; endpoints `POST /v1/screenshots`, `GET /v1/screenshots/{id}`; rotación/revocación de token de dispositivo (`POST /v1/devices/{deviceId}/tokens/rotate\|revoke`) con scope/cross-tenant/auditoría; agente sube PNG tras `SUCCEEDED`, enriquece `outputText` y usa fallback `ffmpeg` X11; consola admin renderiza la captura autenticada (data URL compatible con CSP); `e2e-s1.sh` con Xvfb+ffmpeg real y `ui-smoke.cjs` con captura; OpenAPI 35 paths/60 schemas y cliente regenerado. |
| S1-DEBT-02 / S1-DEBT-06 | `2ce3d83ed22c0e6918fd0a5c4d7884760e5ba89e` | Empaquetado de servicio systemd endurecido + polkit + scripts Linux; Windows Service (`-install-service`/`-uninstall-service`, recuperación y Event Log); config `--env-file`/`SAMBA_AGENT_ENV_FILE`; target `make vuln` y job CI `govulncheck`; tests de config/servicio. |
| S1-DEBT-06 (cierre local) | `4db1fd663736eb1e256e2d660b8634da32cc11ee` | Solo pruebas: ramas de fallo del ejecutor del agente y autorización con scope en tokens/screenshots (técnico de sitio, dispositivo con proyecto/sitio y dispositivo client-level, 403 auditado). Eleva cobertura de archivos nuevos/modificados no generados a **82.9%** (787/949) y cobertura global a **39.1%**. |

> `4db1fd6` solo modifica tests; el código de producción es el de `2722e8e` + `2ce3d83`.
> El cierre documental y la replanificación de alcance se registran en commits posteriores de docs.

## Comandos y resultados (2026-12-26 y 2026-12-23)

| Check | Comando | Resultado |
|---|---|---|
| Formato | `find . -path ./references -prune -o -name '*.go' -print0 \| xargs -0 gofmt -l` | sin salida (OK) |
| Vet | `go vet ./... && go vet -tags=integration ./...` | exit 0 |
| OpenAPI | `./scripts/generate.sh` / `go run ./cmd/openapi-check` | OK (`openapi=3.1.0, paths=35, schemas=60, examples=valid, breaking_changes=0`) |
| Unit | `go test -count=1 ./...` | `17` paquetes `ok`, `2` sin tests (`cmd/seed`, `pkg/openapiclient`) |
| Integration + contract | `go test -tags=integration -p 1 -count=1 ./...` | `17` paquetes `ok`, `2` sin tests; PostgreSQL real; incluye `screenshots_integration_test.go`, `tokens_integration_test.go`, migraciones fresh/partial/idempotente |
| Migración dev | `make migrate` | `applied through version 5 (latest=5)`; `samba_app login enabled` |
| Smoke | `./scripts/smoke.sh` (2026-12-26, API local 18081) | `PASS=28 FAIL=0` |
| E2E S0 (regresión) | `./scripts/e2e-s0.sh` (2026-12-26, API local 18081) | `PASS=12 FAIL=0` |
| E2E S1 | `./scripts/e2e-s1.sh` (2026-12-26) | `PASS=78 FAIL=0` (captura Xvfb+ffmpeg `tool=ffmpeg`, `bytes=1581`, `sha256=4e56bfddbdea6e0c95f2e3569d7888f191ec0936bac356d8a365068d43ec63d9`; headless `FAILED` limpio; subida/descarga PNG y auditoría) |
| UI smoke | `NODE_PATH=… UI_BASE=http://127.0.0.1:18081 node scripts/ui-smoke.cjs` (2026-12-26) | `PASS=38 FAIL=0` (incluye login/MFA, dispositivo enrolado, render de captura como data URL PNG) |
| Reboot/reconciliación | `go test ./agent/internal/agent -run Reboot -count=1 -v` (2026-12-26) | 5 tests PASS (`TestRebootLinuxDelayAndImmediate`, `TestRebootWindowsAndFailure`, `TestRebootRejectsInvalidPayloadAndUnknownType`, `TestRebootValidationFallbackAndUnavailable`, `TestAgentRebootPersistsPreRebootAndReconcilesAfterBoot`) |
| Validación final | `./scripts/validate.sh` (2026-12-26) | PASS: `gofmt`, `go vet` (incl. integration), OpenAPI, unit `17` paquetes `ok`, integration+contract `17` paquetes `ok`, login dev `samba_app` restaurado |
| Cobertura global | `make test-cover` (2026-12-26) | OK; cobertura global `39.1%` |
| Cobertura cambiada | `go test -tags=integration -p 1 -coverpkg=./internal/httpapi,./internal/store,./agent/... -coverprofile=… ./internal/httpapi ./internal/store ./agent/...` | **82.9%** (787/949) en los 8 archivos nuevos/modificados no generados |
| Vulnerabilidades | `make vuln` (`govulncheck ./...`) (2026-12-23; dependencias sin cambios) | `No vulnerabilities found.` |
| Cross build agente | `GOOS=linux GOARCH=amd64 go build ./agent/cmd/samba-agent` | OK |
| Cross build agente | `GOOS=windows GOARCH=amd64 go build ./agent/cmd/samba-agent` y `go vet` Windows | OK |
| systemd unit | `systemd-analyze verify` (con `ExecStart` ruta local del binario) | exit 0 |
| Scripts Linux | `bash -n agent/packaging/scripts/*.sh` | OK |
| Scripts Windows | parseo PowerShell (`System.Management.Automation.Language.Parser`) | sintaxis OK en `install-service.ps1` y `uninstall-service.ps1` |

> Los logs crudos de esta ejecución quedaron en `/tmp/opencode/uat-s1-*.log` del entorno local y
> no se versionan (`*.log` está en `.gitignore`, igual que en S0). La tabla y los comandos
> indicados son la evidencia canónica versionada.

## Cobertura (nota honesta)

- `make test-cover` sobre todo el repo (2026-12-26, `4db1fd6`): **39.1%** de statements; el
  denominador incluye el cliente OpenAPI generado (`pkg/openapiclient`, ~9k líneas, 0% en tests
  unitarios).
- Cobertura cruzada de archivos nuevos/modificados no generados (medida con
  `-coverpkg=./internal/httpapi,./internal/store,./agent/...` sobre los tests de esos paquetes,
  2026-12-26, `4db1fd6`): **82.9%** (787/949 statements) — `store/screenshots.go` 91.7%
  (44/48), `store/devices.go` 84.0% (199/237), `agent/config.go` 84.7% (72/85),
  `agent/client.go` 78.4% (76/97), `agent/commands.go` 74.2% (121/163),
  `agent/executor.go` 94.7% (162/171), `httpapi/screenshot_handlers.go` 76.2% (64/84),
  `httpapi/token_handlers.go` 76.6% (49/64). `agent/cmd/samba-agent/serviceArgs` 100%.
- El umbral de ≥80% para código nuevo/modificado de `sprint-01-gate.md` §E **se cumple**
  (82.9% ≥ 80%); `S1-DEBT-06` se cierra localmente en `4db1fd6` sin waiver. La cobertura mide el
  estado local; no sustituye revisión independiente (equipo unipersonal: aprobación explícita
  del sponsor, §7).
- `govulncheck` no reporta vulnerabilidades conocidas en el grafo de dependencias al 2026-12-23
  (sin cambios de dependencias en `4db1fd6` ni en el cierre docs).

## Cobertura funcional por historia (alcance revisado)

- **US-005 (Done):** enrolamiento one-time con hash de código/token, TTL, `max_attempts`,
  rate limit, canje atómico, auditoría; rotación/revocación de token implementada con
  `POST /v1/devices/{deviceId}/tokens/rotate` (revoca activos, devuelve token nuevo una sola vez,
  `ttlSeconds` 300–31536000) y `POST /v1/devices/{deviceId}/tokens/revoke` (`revokedCount`),
  permiso `devices:write`, scope/cross-tenant (403 auditado `authz.denied`, 404 inexistente),
  auditoría `device.token.rotate`/`device.token.revoke`; integration verifica token viejo 401,
  token nuevo 200, operator 403, validaciones 400, técnico de sitio permitido en dispositivo de
  su proyecto/sitio y `403` auditado fuera de scope. UAT local 2/2 PASS y firmada.
- **US-006 (Done en base local/demo):** agente con enrolamiento, `state.json` `0600`,
  `journal.jsonl` `0600` sin token, heartbeat con `bootId`/uptime/versión/protocolo/capabilities,
  backoff+jitter, reanudación sin re-enrolar; configuración `--env-file`/`SAMBA_AGENT_ENV_FILE`
  con precedencia flags > env > archivo; empaquetado systemd hardened + polkit + scripts
  install/uninstall Linux; Windows Service con `-install-service`/`-uninstall-service`,
  recuperación automática y Event Log; unit tests de `ParseEnvFile`/`LoadConfigWithFile`/
  `serviceArgs` y cross-build/vet Windows OK. UAT local 2/2 PASS. Instalación/operación real en
  VM y SQLite local (JSON/JSONL documentado en S1) trasladados a US-037 (S8) y US-024 (S5).
- **US-007 (Done):** comandos firmados Ed25519 sobre JSON canónico, allowlist, TTL
  1–3600 s, idempotencia `(tenant_id, idempotency_key)`, outbox con lease 30 s/5 intentos,
  estados auditados, cancelación, `GET /commands/{id}/audit`, filtros/paginación de dispositivos.
  Integration cubre ciclo completo, concurrencia (1 de 4 claims), vencido/cancelado, duplicados
  `409`, aislamiento cross-tenant `403`; e2e cubre replay idempotente y auditoría del ciclo real.
  UAT local 2/2 PASS.
- **US-008 (Done en base local/demo):** executor Linux X11/Wayland/headless con validación
  PNG/SHA-256 y fallo limpio `FAILED`; X11 con fallback `ffmpeg -f x11grab`; subida de PNG a
  `POST /v1/screenshots` (deviceBearer, máx 25 MiB, `commandId` debe ser comando screenshot del
  dispositivo) y metadata enriquecida (`screenshotId`/`url`/`bytes`/`sha256`/`tool`); si falla la
  subida el comando queda `FAILED` con `screenshot upload failed: ...`; reboot Linux/Windows con
  `delaySeconds`/`reason`; estado local `RUNNING`/`PRE_REBOOT`, reconciliación `SUCCEEDED`;
  adaptador Windows base (comando/capability) compilado y validado, `screenshot.supported=false`
  en Windows hasta broker Session 1 (US-037). E2E real: caso headless termina `FAILED` limpio
  (`attempts=1`) y caso Xvfb real captura con `tool=ffmpeg`, sube, descarga
  `GET /v1/screenshots/{id}` con `image/png`, SHA-256/bytes/PNG coincidentes y journal
  `screenshot_uploaded`; integration cubre descarga permitida en proyecto/sitio del técnico y
  `403` auditado en dispositivo client-level; tests de reboot/reconciliación 5/5 PASS. UAT local
  2/2 PASS. Broker Windows Session 1, captura Windows real, Wayland real y reboot real en VM
  trasladados a US-037 (S8).
- **US-009 (Done en local/demo):** consola embebida `/admin/` (vanilla JS, CSP `default-src 'self'`,
  `img-src 'self' data:`, headers de seguridad, `sessionStorage`, login/MFA, filtros
  server-side, detalle, consola de comandos con idempotencia UUID, cancelación, resultados y
  auditoría); visualización de captura autenticada con `fetchBinary` (refresh/retry), `FileReader`
  a data URL y cache `state.screenshots`; API de dispositivos con filtros/paginación y sweeper
  liveness; UI smoke 38/38 (incluye captura renderizada) y e2e 78/78. UAT local 2/2 PASS.
  Piloto real 1–2 equipos y UAT de campo trasladados a US-038 (S8).

## Reproducción

```bash
make bootstrap
make lint
make openapi
make test
make test-integration
make migrate          # restaura login dev de samba_app tras integration
make test-cover
make vuln
make smoke
# Con la API levantada en otra terminal (make api):
./scripts/e2e-s0.sh
./scripts/e2e-s1.sh    # autocontenido (compila y arranca API/agente en 18082; requiere Xvfb y ffmpeg o herramienta X11)
go test ./agent/internal/agent -run Reboot -count=1
# UI smoke opcional:
NODE_PATH=/ruta/a/node_modules UI_BASE=http://127.0.0.1:18081 \
  UI_CHROME=/usr/bin/google-chrome node scripts/ui-smoke.cjs
```

## Pendientes y seguimiento (fuera del alcance revisado de S1)

No quedan P0/P1 abiertos en el alcance revisado de S1. Lo diferido quedó registrado en S8 con
criterios, pruebas y UAT propias:

- **US-037 (S8, 8 SP):** matriz OS real — broker Windows Session 1 con IPC autenticado, captura
  Windows real, Wayland real, instalación/operación real del servicio systemd/Windows Service en
  VMs, reboot real con offline→online y reconciliación.
- **US-038 (S8, 6 SP):** piloto real 1–2 equipos y UAT de campo firmada.
- **US-024 (S5):** persistencia SQLite local del agente (S1 usa JSON/JSONL `0600` documentado).
- **US-036 (S8):** release candidate, despliegue a producción, staging/monitoreo y rollback
  operativo; depende de US-037 y US-038.
- Code review independiente: no hay segundo revisor humano; se aplicó la aprobación explícita
  del sponsor conforme a `docs/delivery/README.md` §7 (equipo unipersonal).

## Notas

- `smoke.sh` se ajustó para no asumir un único dispositivo en el tenant A (los E2E enrolan
  dispositivos reales en la DB dev) y verificar en su lugar la presencia del dispositivo seed y
  el aislamiento de tenant.
- `scripts/e2e-s1.sh` usa un display Xvfb libre en `:90–:99`, lo libera en el trap de limpieza y
  exige `Xvfb` + `ffmpeg` o una herramienta X11; sin display mantiene el caso `FAILED` limpio.
- La ejecución real de GitHub Actions ocurre al subir la rama/PR al remoto; el pipeline local
  equivalente (`scripts/ci-local.sh`) quedó verde y el workflow añade job `vuln`.
- Los tests integration re-clavean el rol global `samba_app`; ejecutar `make migrate` antes de
  `make smoke`/`make api` (lo hace `validate.sh` al final).
- `setup`/`systemd-analyze` y scripts PowerShell se validaron localmente; la instalación real en
  VM Windows/Linux se valida en US-037 (S8) y no se declara verificada en S1.
