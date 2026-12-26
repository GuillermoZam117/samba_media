# Changelog

## [Unreleased] — Sprint S1 en curso (2026-12-23)

> Estado: **S1 EN CURSO — gate NO APROBADO**; ninguna historia S1 está `Done` ni se ha
> declarado release. Los cambios están commiteados en `main` (`bea4ad2`, `f6320e3`, `c9a7898`,
> `eb57a07`, `2722e8e`, `2ce3d83` y documentación posterior) con evidencia local parcial en
> `docs/delivery/evidence/sprint-01/RESULTS.md`.

- Enrolamiento one-time con rate limit en emisión/canje, hash de códigos/tokens, TTL,
  `max_attempts` y auditoría; rotación y revocación de token de dispositivo con
  `POST /v1/devices/{deviceId}/tokens/rotate` y `POST /v1/devices/{deviceId}/tokens/revoke`
  (scope, cross-tenant auditado y auditoría `device.token.*`) (US-005, en progreso).
- Agente Go mínimo (`agent/cmd/samba-agent`): enrolamiento, identidad local `0600`,
  heartbeat con jitter/backoff, journal JSONL append-only, configuración `--env-file` /
  `SAMBA_AGENT_ENV_FILE` y builds Linux/Windows (US-006, en progreso).
- Empaquetado de servicio: unidad systemd endurecida, regla polkit para reboot, scripts
  `install-linux.sh`/`uninstall-linux.sh`; Windows Service con `-install-service`/
  `-uninstall-service`, recuperación automática y Event Log (US-006, en progreso; instalación
  real en VM pendiente).
- Comandos firmados Ed25519 sobre JSON canónico, allowlist de payload, outbox con lease,
  TTL, idempotencia por tenant, ACK/resultado/cancelación, auditoría, filtros/paginación de
  dispositivos y migración `0004_commands.sql` (US-007, en progreso).
- Agente: polling de comandos en heartbeat, verificación de firma/TTL/tenant/dispositivo,
  ejecución allowlisted de `screenshot` (Linux X11 con fallback `ffmpeg`, Wayland, headless)
  y `reboot` (Linux/Windows), estado local `commands.json`, `PRE_REBOOT` y reconciliación;
  subida de captura `POST /v1/screenshots` tras `SUCCEEDED` con SHA-256/límite 25 MiB y
  metadata enriquecida (US-008, en progreso).
- Capturas: migración `0005_screenshots.sql` con RLS `FORCE`; `GET /v1/screenshots/{id}` con
  scope/cross-tenant/auditoría; consola admin descarga la captura autenticada y la renderiza
  como data URL compatible con CSP (US-009, en progreso).
- Consola admin embebida en `/admin/` con `//go:embed`, CSP restrictiva, login/MFA, lista y
  detalle de dispositivos, filtros/paginación, consola de comandos con idempotencia y
  auditoría; scripts `e2e-s1.sh` (incluye Xvfb+ffmpeg real) y `ui-smoke.cjs` (incluye
  render de captura) (US-009, en progreso).
- Calidad: `make test-cover` y `make vuln` (`govulncheck`) + job `vuln` en CI; evidencia local
  S1: `gofmt`/`go vet` OK, OpenAPI 3.1.0 con 35 paths/60 schemas sin cambios incompatibles,
  17 paquetes unit/integration `ok`, smoke `28/28`, E2E S0 `12/12`, E2E S1 `78/78`, UI smoke
  `38/38`, builds cruzados Linux/Windows OK, `govulncheck` sin vulnerabilidades, cobertura
  39.1% global / 82.9% en código nuevo/modificado (umbral ≥80% cumplido; tests/cobertura en
  `4db1fd6`).
- Pendiente para cerrar S1: broker Windows Session 1, instalación/operación del servicio en
  VMs, captura Windows/Wayland real, reboot real en VM, UAT de piloto firmada,
  code review/aprobaciones y staging.

## [0.1.0] — Sprint S0 cerrado (2026-12-22)

- Repositorio, CI de GitHub Actions (lint/vet, OpenAPI, unit, integration+smoke) y harness local (`scripts/ci-local.sh`).
- PostgreSQL con esquema multi-tenant, RLS, migraciones versionadas y seed determinista.
- Autenticación con sesiones, refresh, MFA admin, RBAC por memberships y cambio de contexto auditado.
- Contratos OpenAPI v1 validados con baseline y contract tests; cliente Go generado.
- Set de pruebas S0 completo (smoke/unit/integration/e2e) con evidencia reproducible; UAT local aprobada por sponsor.
- Commit de verificación S0: `390ec4dddbfab5951f245f15563f336adf323e60`.
