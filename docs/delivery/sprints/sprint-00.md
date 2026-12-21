# Sprint S0 — Fundación, contratos y CI

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-00-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S0
- **Calendario:** Semana 1 (5 días hábiles)
- **Duración:** 5 días hábiles
- **Capacidad:** 24 SP
- **Comprometido:** 24 SP
- **Buffer:** 0 SP
- **Dependencias:** Ninguna
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-00.yaml) · [Set de pruebas](../qa/sprint-00/README.md) · [UAT](../uat/sprint-00.md) · [Gate](sprint-00-gate.md)

## 2. Objetivo

Dejar repositorio, esquema PostgreSQL con RLS, autenticación/RBAC y contratos OpenAPI listos para construir agente y panel.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-001](../user-stories/US-001.md) | Monorepo, CI y harness de pruebas | E1 | P0 | 5 | Ninguna | Backlog |
| [US-002](../user-stories/US-002.md) | Esquema PostgreSQL base, RLS multi-tenant y migraciones | E1 | P0 | 8 | US-001 | Backlog |
| [US-003](../user-stories/US-003.md) | Autenticación, sesiones y RBAC con memberships | E1 | P0 | 5 | US-002 | Backlog |
| [US-004](../user-stories/US-004.md) | Contratos OpenAPI v1, validación y contract tests | E1 | P0 | 6 | US-001 | Backlog |

**Total:** 24 SP de 24 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semana 1 (5 días hábiles); 5 días hábiles.
- Capacidad planificada: 24 SP; comprometido 24 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: Ninguna.
- US-001: Ninguna.
- US-002: US-001.
- US-003: US-002.
- US-004: US-001.

## 7. Riesgos y mitigaciones

- Definir stack definitivo (ADR_STACK) antes de codificar; base propuesta Go + React/TypeScript + PostgreSQL.
- Un error de RLS filtra datos entre tenants; las pruebas de aislamiento son bloqueantes.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Smoke de arranque de servicios, unit de RLS/RBAC, integration de migraciones y contract tests de OpenAPI.
- Plan detallado y estado de ejecución: [qa/sprint-00/README.md](../qa/sprint-00/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 5
- Casos e2e: 4

## 9. UAT

- Enfoque: PO/Tech Lead validan bootstrap local, aislamiento entre tenants y cobertura de contratos del flujo mínimo.
- Lista de casos y firmas: [uat/sprint-00.md](../uat/sprint-00.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-00-gate.md](sprint-00-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
