# Sprint S0 — Fundación, contratos y CI

> **Estado:** **CERRADO — Gate APROBADO** (2026-12-22, sponsor/owner; equipo unipersonal, `docs/delivery/README.md` §7).  
> **Commit de verificación:** `390ec4dddbfab5951f245f15563f336adf323e60` · **Rama:** `main`  
> **Checklist del gate:** [sprint-00-gate.md](sprint-00-gate.md) · **Evidencia:** [QA S0](../qa/sprint-00/README.md) · [RESULTS.md](../evidence/sprint-00/RESULTS.md)

## 1. Datos del sprint

- **ID:** S0
- **Calendario:** Semana 1 (5 días hábiles)
- **Capacidad:** 24 SP · **Comprometido:** 24 SP · **Buffer:** 0 SP
- **Dependencias:** Ninguna
- **Estado:** Cerrado con gate aprobado; historias `Done` (UAT local aprobada por sponsor).
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-00.yaml) · [Set de pruebas](../qa/sprint-00/README.md) · [UAT](../uat/sprint-00.md) · [Gate](sprint-00-gate.md)

## 2. Objetivo

Dejar repositorio, esquema PostgreSQL con RLS, autenticación/RBAC y contratos OpenAPI listos para construir agente y panel.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-001](../user-stories/US-001.md) | Monorepo, CI y harness de pruebas | E1 | P0 | 5 | Ninguna | `Done` |
| [US-002](../user-stories/US-002.md) | Esquema PostgreSQL base, RLS multi-tenant y migraciones | E1 | P0 | 8 | US-001 | `Done` |
| [US-003](../user-stories/US-003.md) | Autenticación, sesiones y RBAC con memberships | E1 | P0 | 5 | US-002 | `Done` |
| [US-004](../user-stories/US-004.md) | Contratos OpenAPI v1, validación y contract tests | E1 | P0 | 6 | US-001 | `Done` |

**Total:** 24 SP de 24 SP de capacidad.

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog.
- Cualquier ítem marcado como `scope_out` en las historias del sprint.
- Cambios no relacionados con las historias comprometidas.

## 5. Capacidad y calendario

- Calendario: Semana 1 (5 días hábiles); capacidad 24 SP; comprometido 24 SP; buffer 0 SP.
- Composición del equipo: owner/sponsor único; aprobación explícita del sponsor al cierre (regla de equipo unipersonal).

## 6. Dependencias

- Dependencias de sprint: ninguna.
- US-001: ninguna · US-002: US-001 · US-003: US-002 · US-004: US-001.

## 7. Riesgos y mitigaciones

- Stack definido Go + PostgreSQL + OpenAPI (ADR_STACK).
- Fuga entre tenants por RLS: cubierta con tests de aislamiento reales y e2e; sin hallazgos abiertos.
- **Secuencia:** gate S0 aprobado el 2026-12-22; habilita inicio de S1.

## 8. Plan de pruebas

- Enfoque: smoke de arranque, unit de RLS/RBAC/OpenAPI, integration de migraciones/API con PostgreSQL real, contract tests OpenAPI, e2e S0.
- Resultado final (commit `390ec4d`, 2026-12-22): smoke 28/28, unit 12 paquetes ok, integration/contract 12 paquetes ok, e2e 4/4 casos (12 aserciones), OpenAPI OK, gofmt/vet OK.
- Detalle: [qa/sprint-00/README.md](../qa/sprint-00/README.md) · [evidence/sprint-00/RESULTS.md](../evidence/sprint-00/RESULTS.md).

## 9. UAT

- Enfoque: validación local de bootstrap, aislamiento entre tenants, auth/RBAC y contratos.
- Casos: 8; estado: **EJECUTADA — APROBADA** (local, 2026-12-22, sponsor/owner).
- Lista y firmas: [uat/sprint-00.md](../uat/sprint-00.md).

## 10. Estado DoR / DoD

- **DoR:** firmada por PO + Tech Lead (aprobación explícita del sponsor/owner, 2026-12-22).
- **DoD:** cumplida por US-001..US-004; code review/validación por sponsor sobre implementación y evidencia reproducible; UAT local aprobada.
- Todas las historias en `Done`; el gate S0 quedó aprobado antes del cierre.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA (equipo unipersonal con aprobación explícita del sponsor).
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada; sin P0/P1 abiertos.
- Checklist completo: [sprint-00-gate.md](sprint-00-gate.md) — **APROBADO (2026-12-22)**.
- **Siguiente sprint habilitado:** [Sprint S1](sprint-01.md).
