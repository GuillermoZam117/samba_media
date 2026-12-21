# Sprint S8 — Seguridad, escala, handover y release

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-08-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S8
- **Calendario:** Semanas 16–17 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 24 SP
- **Comprometido:** 24 SP
- **Buffer:** 0 SP
- **Dependencias:** S7
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-08.yaml) · [Set de pruebas](../qa/sprint-08/README.md) · [UAT](../uat/sprint-08.md) · [Gate](sprint-08-gate.md)

## 2. Objetivo

Cerrar el MVP con hardening de seguridad, pruebas de carga/escala, documentación operativa y un release candidate desplegable con verificación post-release y rollback.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-033](../user-stories/US-033.md) | Hardening de seguridad, revisión de dependencias y pentest interno | E10 | P0 | 6 | US-003, US-007, US-024, US-030 | Backlog |
| [US-034](../user-stories/US-034.md) | Pruebas de carga, escala multi-sitio y presupuesto de rendimiento | E10 | P0 | 6 | US-009, US-019, US-031 | Backlog |
| [US-035](../user-stories/US-035.md) | Documentación operativa, capacitación y handover | E10 | P0 | 4 | US-028, US-031, US-032 | Backlog |
| [US-036](../user-stories/US-036.md) | Release candidate, despliegue a producción y verificación post-release | E10 | P0 | 8 | US-033, US-034, US-035 | Backlog |

**Total:** 24 SP de 24 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 16–17 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 24 SP; comprometido 24 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S7.
- US-033: US-003, US-007, US-024, US-030.
- US-034: US-009, US-019, US-031.
- US-035: US-028, US-031, US-032.
- US-036: US-033, US-034, US-035.

## 7. Riesgos y mitigaciones

- El release no debe iniciar sin todos los gates previos aprobados; este sprint está bloqueado hasta entonces.
- Los escaneos pueden encontrar hallazgos P0/P1; no se aceptan waivers de seguridad.
- El despliegue a producción requiere ventana, backup verificado y plan de rollback ensayado.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Escaneos de seguridad/dependencias, pruebas negativas authz/RLS/API local, carga y reconexión masiva, validación de enlaces/docs, smoke post-release y ensayo de migración/rollback.
- Plan detallado y estado de ejecución: [qa/sprint-08/README.md](../qa/sprint-08/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 4
- Casos e2e: 4

## 9. UAT

- Enfoque: PO/cliente firma aceptación final; Tech Lead/QA revisan informe de seguridad, capacidad, handover y evidencia de release.
- Lista de casos y firmas: [uat/sprint-08.md](../uat/sprint-08.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-08-gate.md](sprint-08-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
