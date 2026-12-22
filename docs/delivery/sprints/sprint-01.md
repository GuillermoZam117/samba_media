# Sprint S1 — Enrolamiento, agente mínimo y comandos firmados

> **Estado:** **EN CURSO** (iniciado 2026-12-22 tras aprobar el gate de S0).  
> **Gate S1:** **NO EVALUADO / NO APROBADO** — ver [checklist del gate](sprint-01-gate.md).  
> **Regla:** ninguna historia de S1 se marca `Done` ni se pasa a S2 hasta aprobar el Sprint Gate S1 (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S1
- **Calendario:** Semanas 2–3 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 32 SP
- **Comprometido:** 32 SP
- **Buffer:** 0 SP
- **Dependencias:** S0
- **Estado:** En curso — US-005/US-006 en progreso; US-007/US-008 en `Backlog`; US-009 con base de liveness/API en progreso; ninguna historia `Done`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-01.yaml) · [Set de pruebas](../qa/sprint-01/README.md) · [UAT](../uat/sprint-01.md) · [Gate](sprint-01-gate.md)

## 2. Objetivo

Enrolar dispositivos con código one-time, ejecutar un agente Go mínimo en Windows/Linux y operar comandos firmados screenshot/reboot con auditoría.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-005](../user-stories/US-005.md) | Enrolamiento one-time y tokens de dispositivo | E2 | P0 | 5 | US-002, US-003, US-004 | En progreso |
| [US-006](../user-stories/US-006.md) | Agente Go base multiplataforma con heartbeat y journal | E3 | P0 | 8 | US-004, US-005 | En progreso |
| [US-007](../user-stories/US-007.md) | Comandos firmados, outbox idempotente y auditoría | E4 | P0 | 8 | US-002, US-004, US-006 | Backlog |
| [US-008](../user-stories/US-008.md) | Ejecución screenshot y reboot en Windows/Linux | E3 | P0 | 6 | US-006, US-007 | Backlog |
| [US-009](../user-stories/US-009.md) | Panel de dispositivos, estados y piloto 1–2 equipos | E5 | P0 | 5 | US-003, US-005, US-006, US-008 | En progreso (liveness/API) |

**Total:** 32 SP de 32 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 2–3 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 32 SP; comprometido 32 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S0.
- US-005: US-002, US-003, US-004.
- US-006: US-004, US-005.
- US-007: US-002, US-004, US-006.
- US-008: US-006, US-007.
- US-009: US-003, US-005, US-006, US-008.

## 7. Riesgos y mitigaciones

- Session 0/1 en Windows y Wayland en Linux pueden impedir screenshot; debe fallar limpio y reportar capability.
- Reinicio durante pruebas: usar VMs/equipos de piloto y ventana acordada.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Unit de firma/idempotencia y backoff; integration de enrolamiento, outbox y estados; e2e de enrolar→heartbeat→screenshot/reboot; smoke de agente y panel.
- Plan detallado y estado de ejecución: [qa/sprint-01/README.md](../qa/sprint-01/README.md).
- Estado actual (2026-12-22): **parcial** — unit de agente (config/backoff/estado/cliente) y liveness, integration de enrolamiento/código vencido-reutilizado-agotado, heartbeat y sweeper stale/offline; smoke/E2E completos y UAT siguen pendientes. Evidencia en [`evidence/sprint-01/RESULTS.md`](../evidence/sprint-01/RESULTS.md).
- Casos smoke: 5
- Casos unit: 5
- Casos integration: 6
- Casos e2e: 5

## 9. UAT

- Enfoque: Piloto en 1–2 equipos: enrolar, ver estado online, ejecutar screenshot/reboot y revisar auditoría; código inválido/vencido falla limpio.
- Lista de casos y firmas: [uat/sprint-01.md](../uat/sprint-01.md).
- Casos: 10; estado: **NO EJECUTADA / SIN FIRMA** (pendiente piloto 1–2 equipos y comandos `screenshot`/`reboot`).

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada; firmas PO + Tech Lead pendientes de registro para el arranque formal de S1 (el bloqueo de secuencia de S0 quedó resuelto).
- **DoD:** **no cumplida** en ninguna historia; US-005/US-006 tienen implementación + pruebas parciales, pero faltan AC completos (servicio instalado/SQLite, comandos), code review, staging, UAT y firma.
- Ninguna historia está `Done`; el gate S1 no se solicita hasta completar el alcance y UAT.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-01-gate.md](sprint-01-gate.md).
- Resultado actual del gate: **EN CURSO — NO EVALUADO** (auditoría previa 2026-12-20 rechazada por ausencia de implementación; ver checklist actualizado).
