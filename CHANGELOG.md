# Changelog

## [Unreleased] — Sprint S1 cerrado (2026-12-26)

> Estado: **S1 CERRADO — gate APROBADO (2026-12-26)** tras replanificación de alcance
> aprobada por el PO/sponsor (`docs/delivery/sprints/sprint-01-scope-change.md`, no waiver);
> US-005..US-009 `Done` en el alcance revisado local/demo y UAT local 10/10 PASS firmada por
> el sponsor (equipo unipersonal, `docs/delivery/README.md` §7). No se declara release de
> producto: la matriz OS real y el piloto de campo se trasladaron a US-037/US-038 (S8), y el
> release/staging/rollback operativo queda en US-036 (S8). Los cambios están commiteados en
> `main` (`bea4ad2`, `f6320e3`, `c9a7898`, `eb57a07`, `2722e8e`, `2ce3d83`, `4db1fd6` y
> documentación de cierre); evidencia en `docs/delivery/evidence/sprint-01/RESULTS.md`.

- Enrolamiento one-time con rate limit en emisión/canje, hash de códigos/tokens, TTL,
  `max_attempts` y auditoría; rotación y revocación de token de dispositivo con
  `POST /v1/devices/{deviceId}/tokens/rotate` y `POST /v1/devices/{deviceId}/tokens/revoke`
  (scope, cross-tenant auditado y auditoría `device.token.*`) (US-005, Done).
- Agente Go mínimo (`agent/cmd/samba-agent`): enrolamiento, identidad local `0600`,
  heartbeat con jitter/backoff, journal JSONL append-only, configuración `--env-file` /
  `SAMBA_AGENT_ENV_FILE` y builds Linux/Windows (US-006, Done en base local/demo).
- Empaquetado de servicio: unidad systemd endurecida, regla polkit para reboot, scripts
  `install-linux.sh`/`uninstall-linux.sh`; Windows Service con `-install-service`/
  `-uninstall-service`, recuperación automática y Event Log (US-006; validado localmente;
  instalación/operación real en VM en US-037, S8).
- Comandos firmados Ed25519 sobre JSON canónico, allowlist de payload, outbox con lease,
  TTL, idempotencia por tenant, ACK/resultado/cancelación, auditoría, filtros/paginación de
  dispositivos y migración `0004_commands.sql` (US-007, Done).
- Agente: polling de comandos en heartbeat, verificación de firma/TTL/tenant/dispositivo,
  ejecución allowlisted de `screenshot` (Linux X11 con fallback `ffmpeg`, Wayland/headless
  con fallo limpio) y `reboot` (Linux/Windows, base local), estado local `commands.json`,
  `PRE_REBOOT` y reconciliación; subida de captura `POST /v1/screenshots` tras `SUCCEEDED`
  con SHA-256/límite 25 MiB y metadata enriquecida (US-008, Done en base local/demo).
- Capturas: migración `0005_screenshots.sql` con RLS `FORCE`; `GET /v1/screenshots/{id}` con
  scope/cross-tenant/auditoría; consola admin descarga la captura autenticada y la renderiza
  como data URL compatible con CSP (US-009, Done).
- Consola admin embebida en `/admin/` con `//go:embed`, CSP restrictiva, login/MFA, lista y
  detalle de dispositivos, filtros/paginación, consola de comandos con idempotencia y
  auditoría; scripts `e2e-s1.sh` (incluye Xvfb+ffmpeg real) y `ui-smoke.cjs` (incluye
  render de captura) (US-009, Done en local/demo).
- Calidad: `make test-cover` y `make vuln` (`govulncheck`) + job `vuln` en CI; evidencia local
  S1 (2026-12-26): `gofmt`/`go vet` OK, OpenAPI 3.1.0 con 35 paths/60 schemas sin cambios
  incompatibles, 17 paquetes unit/integration `ok`, smoke `28/28`, E2E S0 `12/12`, E2E S1
  `78/78` (captura X11 real incluida), UI smoke `38/38`, tests de reboot/reconciliación 5/5,
  builds cruzados Linux/Windows OK, `systemd-analyze verify` y scripts Bash/PowerShell OK,
  `govulncheck` sin vulnerabilidades, cobertura 39.1% global / 82.9% en código
  nuevo/modificado (umbral ≥80% cumplido; tests/cobertura en `4db1fd6`). UAT local 10/10 PASS
  firmada por el sponsor el 2026-12-26 (`docs/delivery/uat/sprint-01.md`).
- Cambio de alcance S1 (2026-12-26): la matriz OS real en VMs (Windows Session 1/broker con
  IPC, captura Windows/Wayland real, servicio y reboot real con offline→online) pasa a
  **US-037** (S8, 8 SP); el piloto real 1–2 equipos y UAT de campo pasa a **US-038** (S8,
  6 SP). S8 se replanifica a 38 SP / 15 días hábiles (Semanas 16–18) y US-036 (release)
  depende de US-037 y US-038. SQLite local del agente permanece en US-024 (S5).
- Fuera de este cierre: S2–S8 no iniciados (S2 habilitado para planificación tras gate S1).

## [0.1.0] — Sprint S0 cerrado (2026-12-22)

- Repositorio, CI de GitHub Actions (lint/vet, OpenAPI, unit, integration+smoke) y harness local (`scripts/ci-local.sh`).
- PostgreSQL con esquema multi-tenant, RLS, migraciones versionadas y seed determinista.
- Autenticación con sesiones, refresh, MFA admin, RBAC por memberships y cambio de contexto auditado.
- Contratos OpenAPI v1 validados con baseline y contract tests; cliente Go generado.
- Set de pruebas S0 completo (smoke/unit/integration/e2e) con evidencia reproducible; UAT local aprobada por sponsor.
- Commit de verificación S0: `390ec4dddbfab5951f245f15563f336adf323e60`.
