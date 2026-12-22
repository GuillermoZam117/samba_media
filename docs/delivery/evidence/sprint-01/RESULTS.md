# Evidencia de verificación — Sprint S1 (en curso)

- **Rama:** `main`
- **Fecha:** 2026-12-22 (UTC)
- **Responsable ejecución:** agente IA (OpenCode) en entorno local del owner
- **Entorno:** Linux, Go 1.27.5 (repo fija `go 1.26.0`), PostgreSQL 16 en `127.0.0.1:55432` (contenedor dev), API local
  `127.0.0.1:18081`/`18082`/`18083`, Chrome 158 + Playwright para UI smoke
- **Estado:** **PARCIAL / S1 EN CURSO** — gate S1 **NO APROBADO**; ninguna historia `Done`
- **Aprobación:** pendiente de UAT de piloto 1–2 equipos y firmas PO/Tech Lead/QA

## Commits de código verificados

| Historia | Commit | Alcance |
|---|---|---|
| US-007 | `bea4ad21e47c93d685267be890268647a32c91da` | Firma Ed25519/JSON canónico, migración `0004_commands.sql`, outbox con lease/TTL/idempotencia, endpoints de comandos/auditoría, filtros+paginación de dispositivos, RBAC, OpenAPI 32 paths/57 schemas y cliente generado, tests. |
| US-008 | `f6320e3d9be020cea71e10a1924dd7bbc7dc1804` | Polling y verificación de comandos en el agente, ejecución allowlisted screenshot (Linux X11/Wayland/headless) y reboot (Linux/Windows), ACK/resultado, estado local `commands.json` (`0600`), `PRE_REBOOT` y reconciliación, tests. |
| US-009 | `c9a78983c5da2c58871d93ccc573956c88ff5b44` | Consola admin embebida en `/admin/` con CSP, login/MFA, lista/detalle, filtros/paginación, consola de comandos/auditoría, tests de handler y scripts `scripts/e2e-s1.sh`, `scripts/ui-smoke.cjs`, fix `scripts/smoke.sh`. |
| US-008 (fix) | `eb57a079581499c516bcb3071216e2401b39d2b3` | No anunciar `screenshot.supported=true` en Windows hasta implementar el broker Session 1. |

> El commit de documentación de S1 es posterior a `eb57a07`; la verificación final se ejecutó
> sobre el árbol de código de `eb57a07` y la documentación solo actualiza docs/READMEs.

## Comandos y resultados (código `eb57a07`)

| Check | Comando | Resultado |
|---|---|---|
| Formato | `find . -path ./references -prune -o -name '*.go' -print0 \| xargs -0 gofmt -l` | sin salida (OK) |
| Vet | `go vet ./... && go vet -tags=integration ./...` | exit 0 |
| OpenAPI | `go run ./cmd/openapi-check` | OK (`openapi=3.1.0, paths=32, schemas=57, examples=valid, breaking_changes=0`) |
| Unit | `go test -count=1 ./...` | `16` paquetes `ok`, `3` sin tests (`agent/cmd/samba-agent`, `cmd/seed`, `pkg/openapiclient`) |
| Integration + contract | `go test -tags=integration -p 1 -count=1 ./...` | `16` paquetes `ok`, `3` sin tests; PostgreSQL real |
| Migración dev | `make migrate` | `applied through version 4 (latest=4)`; `samba_app login enabled` |
| Smoke | `./scripts/smoke.sh` | `PASS=28 FAIL=0` |
| E2E S0 (regresión) | `./scripts/e2e-s0.sh` | `PASS=12 FAIL=0` (4 casos) |
| E2E S1 | `./scripts/e2e-s1.sh` | `PASS=61 FAIL=0` |
| UI smoke | `NODE_PATH=… UI_BASE=http://127.0.0.1:18083 node scripts/ui-smoke.cjs` | `PASS=35 FAIL=0` |
| Cross build agente | `GOOS=linux GOARCH=amd64 go build ./agent/cmd/samba-agent` | OK |
| Cross build agente | `GOOS=windows GOARCH=amd64 go build ./agent/cmd/samba-agent` | OK |

## Cobertura funcional por historia (local)

- **US-005 (en progreso):** enrolamiento one-time con hash de código/token, TTL, `max_attempts`,
  rate limit, canje atómico, auditoría; e2e real con agente y replay del código `401`. Pendiente:
  rotación/revocación de token de dispositivo (scope) y UAT piloto.
- **US-006 (en progreso):** agente con enrolamiento, `state.json` `0600`, `journal.jsonl` `0600`
  sin token, heartbeat con `bootId`/uptime/versión/protocolo/capabilities, backoff+jitter,
  reanudación sin re-enrolar (e2e: un solo evento `enrolled`, heartbeat tras reinicio). Pendiente:
  servicio systemd/Windows Service, SQLite local (se usa JSON/JSONL documentado), VM reales y
  corte de red real.
- **US-007 (en progreso):** comandos firmados Ed25519 sobre JSON canónico, allowlist, TTL
  1–3600 s, idempotencia `(tenant_id, idempotency_key)`, outbox con lease 30 s/5 intentos,
  estados auditados, cancelación, `GET /commands/{id}/audit`, filtros/paginación de dispositivos.
  Integration cubre ciclo completo, concurrencia (1 de 4 claims), vencido/cancelado, duplicados
  `409`, aislamiento cross-tenant `403`; e2e cubre replay idempotente y auditoría del ciclo real.
- **US-008 (en progreso):** executor Linux X11/Wayland/headless con validación PNG/SHA-256 y
  fallo limpio `FAILED`; reboot Linux/Windows con `delaySeconds`/`reason`; estado local
  `RUNNING`/`PRE_REBOOT`, reconciliación `SUCCEEDED` tras reinicio y conflictos `409` ignorados.
  E2E real headless termina `FAILED` sin colgar el agente (`attempts=1`). Pendiente: broker
  Windows Session 1 (capability `screenshot=false` en Windows), captura real X11/Wayland,
  reboot real en VM y subida de imagen al panel.
- **US-009 (en progreso):** consola embebida `/admin/` (vanilla JS, CSP `default-src 'self'`,
  headers de seguridad, `sessionStorage`, login/MFA, filtros server-side, detalle, consola de
  comandos con idempotencia UUID, cancelación, resultados y auditoría); API de dispositivos con
  filtros/paginación y sweeper liveness; UI smoke 35/35 y e2e 61/61. Pendiente: piloto real
  1–2 equipos, flujo navegador con resultado terminal de agente real y UAT firmada.

## Reproducción

```bash
make bootstrap
make lint
make openapi
make test
make test-integration
make migrate          # restaura login dev de samba_app tras integration
make smoke
# Con la API levantada en otra terminal (make api):
./scripts/e2e-s0.sh
./scripts/e2e-s1.sh    # autocontenido (compila y arranca API/agente en 18082)
# UI smoke opcional:
NODE_PATH=/ruta/a/node_modules UI_BASE=http://127.0.0.1:18081 \
  UI_CHROME=/usr/bin/google-chrome node scripts/ui-smoke.cjs
```

## Pendientes que bloquean el gate S1

- Pruebas reales en VM Windows con sesión interactiva (Session 1) y Linux X11/Wayland:
  screenshot válido y reboot real con offline→online.
- Instalación del agente como servicio (systemd/Windows Service) y smoke en VM.
- UAT de piloto 1–2 equipos (`docs/delivery/uat/sprint-01.md`): 10/10 casos sin ejecutar ni firmar.
- Code review por alguien distinto del implementador y aprobaciones PO/Tech Lead/QA.
- Deploy en staging y evidencia de rollback; cobertura formal/escaneo de dependencias si el
  gate lo exige.
- Rotación/revocación de token de dispositivo (scope US-005) y subida/visualización de imagen de
  screenshot (US-008/US-009).

## Notas

- `smoke.sh` se ajustó para no asumir un único dispositivo en el tenant A (los E2E enrolan
  dispositivos reales en la DB dev) y verificar en su lugar la presencia del dispositivo seed y
  el aislamiento de tenant.
- La ejecución real de GitHub Actions ocurre al subir la rama/PR al remoto; el pipeline local
  equivalente (`scripts/ci-local.sh`) quedó verde.
- No se añadieron pruebas masivas ni se ejecutó `make test-cover` en esta iteración.
