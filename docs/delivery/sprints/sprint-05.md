# Sprint S5 — Agente robusto: target-state, locks y self-update A/B

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-05-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S5
- **Calendario:** Semanas 10–11 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 28 SP
- **Comprometido:** 28 SP
- **Buffer:** 0 SP
- **Dependencias:** S4
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-05.yaml) · [Set de pruebas](../qa/sprint-05/README.md) · [UAT](../uat/sprint-05.md) · [Gate](sprint-05-gate.md)

## 2. Objetivo

Convertir el agente Go en un reconciliador de estado deseado firmado, con locks, API local autenticada, self-update A/B con rollback y safe_mode ante boot loop.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-022](../user-stories/US-022.md) | Target-state firmado, reconciliación por diff y reporte por diff | E8 | P0 | 8 | US-006, US-007, US-018 | Backlog |
| [US-023](../user-stories/US-023.md) | Self-update A/B del agente y player con anti-downgrade y safe_mode | E8 | P0 | 8 | US-020, US-022 | Backlog |
| [US-024](../user-stories/US-024.md) | Update locks 423, API local autenticada y persistencia SQLite | E8 | P0 | 6 | US-008, US-022 | Backlog |
| [US-025](../user-stories/US-025.md) | Pruebas de caos, migración y hardening del agente | E8 | P0 | 6 | US-022, US-023, US-024 | Backlog |

**Total:** 28 SP de 28 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 10–11 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 28 SP; comprometido 28 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S4.
- US-022: US-006, US-007, US-018.
- US-023: US-020, US-022.
- US-024: US-008, US-022.
- US-025: US-022, US-023, US-024.

## 7. Riesgos y mitigaciones

- Un error en el reconciliador puede dejar el dispositivo en estado inconsistente; journal antes del efecto y pruebas de caos son bloqueantes.
- El self-update A/B toca el propio agente: probar primero en VMs y mantener acceso remoto por Tailscale como respaldo.
- La API local no debe escuchar en 0.0.0.0 ni omitir autenticación.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Unit de firma/ETag/diff/locks; integration de reconciliación, 304, 423 y liberación por TTL; e2e de update A/B con rollback, boot loop→safe_mode y caos de red/reinicio.
- Plan detallado y estado de ejecución: [qa/sprint-05/README.md](../qa/sprint-05/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 4
- Casos e2e: 4

## 9. UAT

- Enfoque: Operador/Tech Lead observan convergencia de configuración, bloqueo por update lock, actualización A/B con rollback y recuperación ante fallos simulados.
- Lista de casos y firmas: [uat/sprint-05.md](../uat/sprint-05.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-05-gate.md](sprint-05-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
