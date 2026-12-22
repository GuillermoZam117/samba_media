# Changelog

## [0.1.0] — Sprint S0 cerrado (2026-12-22)

- Repositorio, CI de GitHub Actions (lint/vet, OpenAPI, unit, integration+smoke) y harness local (`scripts/ci-local.sh`).
- PostgreSQL con esquema multi-tenant, RLS, migraciones versionadas y seed determinista.
- Autenticación con sesiones, refresh, MFA admin, RBAC por memberships y cambio de contexto auditado.
- Contratos OpenAPI v1 validados con baseline y contract tests; cliente Go generado.
- Set de pruebas S0 completo (smoke/unit/integration/e2e) con evidencia reproducible; UAT local aprobada por sponsor.
- Commit de verificación S0: `390ec4dddbfab5951f245f15563f336adf323e60`.
