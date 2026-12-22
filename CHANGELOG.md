# Changelog

## [Unreleased] — Sprint S1 en curso (2026-12-22)

> Estado: **S1 EN CURSO — gate NO APROBADO**; ninguna historia S1 está `Done` ni se ha
> declarado release. Los cambios están commiteados en `main` (`bea4ad2`, `f6320e3`, `c9a7898`,
> `eb57a07` y documentación posterior) con evidencia local parcial en
> `docs/delivery/evidence/sprint-01/RESULTS.md`.

- Enrolamiento one-time con rate limit en emisión/canje, hash de códigos/tokens, TTL,
  `max_attempts` y auditoría (US-005, en progreso).
- Agente Go mínimo (`agent/cmd/samba-agent`): enrolamiento, identidad local `0600`,
  heartbeat con jitter/backoff, journal JSONL append-only y builds Linux/Windows (US-006, en progreso).
- Comandos firmados Ed25519 sobre JSON canónico, allowlist de payload, outbox con lease,
  TTL, idempotencia por tenant, ACK/resultado/cancelación, auditoría, filtros/paginación de
  dispositivos y migración `0004_commands.sql` (US-007, en progreso).
- Agente: polling de comandos en heartbeat, verificación de firma/TTL/tenant/dispositivo,
  ejecución allowlisted de `screenshot` (Linux X11/Wayland/headless) y `reboot`
  (Linux/Windows), estado local `commands.json`, `PRE_REBOOT` y reconciliación (US-008, en progreso).
- Consola admin embebida en `/admin/` con `//go:embed`, CSP restrictiva, login/MFA, lista y
  detalle de dispositivos, filtros/paginación, consola de comandos con idempotencia y
  auditoría; scripts `e2e-s1.sh` y `ui-smoke.cjs` (US-009, en progreso).
- Evidencia local S1: `gofmt`/`go vet` OK, OpenAPI 3.1.0 con 32 paths/57 schemas sin cambios
  incompatibles, 16 paquetes unit/integration `ok`, smoke `28/28`, E2E S0 `12/12`, E2E S1
  `61/61`, UI smoke `35/35`, builds cruzados Linux/Windows OK.
- Pendiente para cerrar S1: broker Windows Session 1, servicio instalado systemd/Windows
  Service, captura/reboot reales en VM, subida de imagen al panel, rotación/revocación de token,
  UAT de piloto firmada, code review/aprobaciones y staging.

## [0.1.0] — Sprint S0 cerrado (2026-12-22)

- Repositorio, CI de GitHub Actions (lint/vet, OpenAPI, unit, integration+smoke) y harness local (`scripts/ci-local.sh`).
- PostgreSQL con esquema multi-tenant, RLS, migraciones versionadas y seed determinista.
- Autenticación con sesiones, refresh, MFA admin, RBAC por memberships y cambio de contexto auditado.
- Contratos OpenAPI v1 validados con baseline y contract tests; cliente Go generado.
- Set de pruebas S0 completo (smoke/unit/integration/e2e) con evidencia reproducible; UAT local aprobada por sponsor.
- Commit de verificación S0: `390ec4dddbfab5951f245f15563f336adf323e60`.
