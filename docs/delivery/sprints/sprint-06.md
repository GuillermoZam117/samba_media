# Sprint S6 — Kiosco satélite SambaPOS: despliegue, diagnóstico y rollback

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-06-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S6
- **Calendario:** Semanas 12–13 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 24 SP
- **Comprometido:** 22 SP
- **Buffer:** 2 SP
- **Dependencias:** S5
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-06.yaml) · [Set de pruebas](../qa/sprint-06/README.md) · [UAT](../uat/sprint-06.md) · [Gate](sprint-06-gate.md)

## 2. Objetivo

Orquestar el despliegue, configuración, salud, diagnóstico de impresión/ticket y rollback del kiosco satélite SambaPOS desde el panel y el agente, sin duplicar el menú ni procesar pagos.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-026](../user-stories/US-026.md) | Despliegue y configuración del kiosco satélite SambaPOS | E9 | P0 | 8 | US-007, US-022 | Backlog |
| [US-027](../user-stories/US-027.md) | Salud, diagnóstico de impresión/ticket y rollback del kiosco | E9 | P0 | 8 | US-026 | Backlog |
| [US-028](../user-stories/US-028.md) | Panel de kiosco SambaPOS y runbook de operación | E9 | P0 | 6 | US-011, US-026, US-027 | Backlog |

**Total:** 22 SP de 24 SP de capacidad (buffer 2 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 12–13 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 24 SP; comprometido 22 SP; buffer 2 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S5.
- US-026: US-007, US-022.
- US-027: US-026.
- US-028: US-011, US-026, US-027.

## 7. Riesgos y mitigaciones

- La versión/API de SambaPOS varía por instalación; el adaptador debe basarse en contrato/configuración documentada y fallar limpio.
- Un diagnóstico mal diseñado podría reenviar órdenes o tickets; las consultas son de solo lectura por defecto.
- Credenciales de SambaPOS deben venir de secretos runtime, nunca del repositorio ni de la UI.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Unit de validación de configuración y allowlist; integration de despliegue, salud y diagnóstico; e2e de desplegar→configurar→diagnosticar→rollback en un entorno SambaPOS de prueba.
- Plan detallado y estado de ejecución: [qa/sprint-06/README.md](../qa/sprint-06/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 3
- Casos unit: 3
- Casos integration: 3
- Casos e2e: 3

## 9. UAT

- Enfoque: Técnico y PO validan despliegue y configuración del kiosco en un equipo de prueba, diagnostican una impresora caída y ejecutan rollback.
- Lista de casos y firmas: [uat/sprint-06.md](../uat/sprint-06.md).
- Casos: 6; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-06-gate.md](sprint-06-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
