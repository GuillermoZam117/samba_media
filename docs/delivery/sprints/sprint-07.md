# Sprint S7 — Optimización, Shopify y operación

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-07-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S7
- **Calendario:** Semanas 14–15 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 28 SP
- **Comprometido:** 28 SP
- **Buffer:** 0 SP
- **Dependencias:** S6
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-07.yaml) · [Set de pruebas](../qa/sprint-07/README.md) · [UAT](../uat/sprint-07.md) · [Gate](sprint-07-gate.md)

## 2. Objetivo

Entregar perfiles de optimización reversibles, sincronización opcional con Shopify que respete overrides, observabilidad/alertas y respaldo/restore probado.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-029](../user-stories/US-029.md) | Perfiles de optimización con dry-run, aprobación, verificación y rollback | E10 | P0 | 8 | US-007, US-011, US-024 | Backlog |
| [US-030](../user-stories/US-030.md) | Sincronización opcional con Shopify, mapeo y respeto a overrides | E10 | P0 | 8 | US-014, US-015, US-016 | Backlog |
| [US-031](../user-stories/US-031.md) | Observabilidad, alertas, reportes y auditoría operativa | E10 | P0 | 6 | US-009, US-012, US-019, US-027 | Backlog |
| [US-032](../user-stories/US-032.md) | Respaldo, restore, retención y runbook de recuperación | E10 | P0 | 6 | US-002, US-015 | Backlog |

**Total:** 28 SP de 28 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 14–15 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 28 SP; comprometido 28 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S6.
- US-029: US-007, US-011, US-024.
- US-030: US-014, US-015, US-016.
- US-031: US-009, US-012, US-019, US-027.
- US-032: US-002, US-015.

## 7. Riesgos y mitigaciones

- La optimización puede degradar el equipo; dry-run, aprobación, verificación y rollback son obligatorios y las acciones de seguridad están prohibidas.
- Shopify tiene rate limits y webhooks que pueden duplicarse; la sincronización debe ser idempotente y respetar overrides.
- Un restore no probado da falsa confianza; RPO/RTO deben medirse en un entorno limpio.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Unit de allowlist/mapeo/diff/retención; integration de locks/aprobaciones, webhooks/rate limit y restore con RLS; e2e de optimización con rollback, sync Shopify y recuperación de backup.
- Plan detallado y estado de ejecución: [qa/sprint-07/README.md](../qa/sprint-07/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 4
- Casos e2e: 4

## 9. UAT

- Enfoque: Operador valida dry-run/aprobación/rollback de optimización; PO valida sync Shopify sin pisar overrides; Ops valida alertas y restore.
- Lista de casos y firmas: [uat/sprint-07.md](../uat/sprint-07.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-07-gate.md](sprint-07-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
