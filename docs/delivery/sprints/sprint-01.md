# Sprint S1 — Enrolamiento, agente mínimo y comandos firmados

> **Estado:** **CERRADO** (gate aprobado 2026-12-26 tras replanificación de alcance aprobada por el PO/sponsor).
> **Gate S1:** **APROBADO** — ver [checklist del gate](sprint-01-gate.md) y [cambio de alcance](sprint-01-scope-change.md).
> **Regla:** el cambio de alcance del 2026-12-26 no es un waiver: la matriz OS real y el piloto de campo se trasladaron a US-037/US-038 (S8) con AC, pruebas y UAT propias.

## 1. Datos del sprint

- **ID:** S1
- **Calendario:** Semanas 2–3 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 32 SP
- **Comprometido:** 32 SP
- **Buffer:** 0 SP
- **Dependencias:** S0 (gate APROBADO 2026-12-22)
- **Estado:** **Cerrado — gate APROBADO 2026-12-26**; US-005..US-009 `Done`. Alcance revisado aprobado por PO/sponsor el 2026-12-26 (`sprint-01-scope-change.md`): S1 valida el flujo completo en entorno local/demo; lo dependiente de VMs/OS real/piloto pasa a US-037 (8 SP) y US-038 (6 SP) en S8.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-01.yaml) · [Set de pruebas](../qa/sprint-01/README.md) · [UAT](../uat/sprint-01.md) · [Gate](sprint-01-gate.md) · [Evidencia](../evidence/sprint-01/RESULTS.md) · [Cambio de alcance](sprint-01-scope-change.md)

## 2. Objetivo

Enrolar dispositivos con código one-time, ejecutar un agente Go base en Linux/headless y operar comandos firmados screenshot/reboot en el entorno local/demo con auditoría. La matriz OS real (Windows Session 1, VM, Wayland, reboot) y el piloto real 1–2 equipos se validan en US-037/US-038 (S8).

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-005](../user-stories/US-005.md) | Enrolamiento one-time y tokens de dispositivo | E2 | P0 | 5 | US-002, US-003, US-004 | Done |
| [US-006](../user-stories/US-006.md) | Agente Go base multiplataforma con heartbeat y journal | E3 | P0 | 8 | US-004, US-005 | Done |
| [US-007](../user-stories/US-007.md) | Comandos firmados, outbox idempotente y auditoría | E4 | P0 | 8 | US-002, US-004, US-006 | Done |
| [US-008](../user-stories/US-008.md) | Ejecución screenshot y reboot con adaptadores por SO (base local) | E3 | P0 | 6 | US-006, US-007 | Done |
| [US-009](../user-stories/US-009.md) | Panel de dispositivos, estados y consola de operación | E5 | P0 | 5 | US-003, US-005, US-006, US-008 | Done |

**Total:** 32 SP de 32 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- **Diferido formalmente a S8 (2026-12-26):** matriz OS real en VMs (Windows Session 1/broker IPC, captura Windows, Wayland real, servicio instalado/operado en VM, reboot real) → US-037 (8 SP); piloto real 1–2 equipos y UAT de campo → US-038 (6 SP). SQLite local del agente sigue en US-024 (S5).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 2–3 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 32 SP; comprometido 32 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: equipo unipersonal; aprobación explícita del sponsor (`docs/delivery/README.md` §7).
- La capacidad no se compensa con trabajo del sprint siguiente; el alcance diferido se planificó como historias propias en S8 (US-037/US-038) y S8 se replanificó a 38 SP / 15 días hábiles.

## 6. Dependencias

- Dependencias de sprint: S0 (**APROBADO 2026-12-22**).
- US-005: US-002, US-003, US-004.
- US-006: US-004, US-005.
- US-007: US-002, US-004, US-006.
- US-008: US-006, US-007.
- US-009: US-003, US-005, US-006, US-008.

## 7. Riesgos y mitigaciones

- Session 0/1 en Windows y Wayland en Linux pueden impedir screenshot; en S1 se valida solo Linux X11 (Xvfb+ffmpeg) y fallo limpio headless; Windows Session 1/Wayland real se validan en US-037 (S8).
- Reinicio durante pruebas: en S1 se valida la máquina de estados de reboot/reconciliación con runners inyectables; el reinicio real en VM se valida en US-037 (S8).
- **Riesgo de secuencia:** mitigado; gate S0 APROBADO el 2026-12-22 y gate S1 APROBADO el 2026-12-26. S2 habilitado para planificación.

## 8. Plan de pruebas

- Enfoque: Unit de firma/idempotencia/backoff/reboot; integration de enrolamiento, outbox, estados, liveness y aislamiento; e2e local de enrolar→heartbeat→screenshot X11/headless con subida/descarga PNG; UI smoke de consola; UAT local de 10 casos.
- Plan detallado y estado de ejecución: [qa/sprint-01/README.md](../qa/sprint-01/README.md).
- Estado actual (2026-12-26, producción `2722e8e` + `2ce3d83`, tests/cobertura `4db1fd6`): **verde en alcance revisado** — `17` paquetes unit `ok`, `17` paquetes integration/contract `ok` contra PostgreSQL real, OpenAPI 35 paths/60 schemas, smoke `28/28`, E2E S0 `12/12`, E2E S1 `78/78` (captura X11 real Xvfb+ffmpeg, subida/descarga PNG, headless `FAILED` limpio), UI smoke `38/38`, tests de reboot/reconciliación PASS, builds Linux/Windows, `systemd-analyze verify`, sintaxis Bash/PowerShell, `govulncheck` sin vulnerabilidades, cobertura 39.1% global / 82.9% en código nuevo/modificado (umbral ≥80%).
- Evidencia: [`evidence/sprint-01/RESULTS.md`](../evidence/sprint-01/RESULTS.md).
- Casos smoke: 5 (5 PASS local/demo)
- Casos unit: 5 (5 PASS)
- Casos integration: 6 (6 PASS)
- Casos e2e: 5 (5 PASS local/demo; reboot real/Windows/Wayland diferidos a US-037)

## 9. UAT

- Enfoque: UAT local dev/demo (10 casos, 2 por historia): enrolar, ver estado online, ejecutar screenshot/reboot, revisar consola y auditoría; código inválido/vencido falla limpio. Piloto de campo en 1–2 equipos reales diferido a US-038 (S8).
- Lista de casos y firmas: [uat/sprint-01.md](../uat/sprint-01.md).
- Casos: 10; estado: **10/10 PASS — APROBADA Y FIRMADA** por el sponsor/owner el 2026-12-26 (aprobación explícita de sponsor, equipo unipersonal, `docs/delivery/README.md` §7).

## 10. Estado DoR / DoD

- **DoR:** cumplida y firmada por PO + Tech Lead (aprobación explícita del sponsor, equipo unipersonal) el 2026-12-26, con datos locales dev disponibles (`make bootstrap` + seed) y alcance revisado aprobado.
- **DoD:** cumplida en las 5 historias: AC demostrados en entorno local/demo, code review sustituido por aprobación explícita del sponsor (§7), unit/integration/e2e/smoke/UI smoke verdes con evidencia reproducible, sin P0/P1 en el alcance revisado, documentación/contratos actualizados, migración/rollback documentados y probados localmente (fresh/partial/idempotente), UAT local 10/10 firmada. Lo diferido a US-037/US-038 queda registrado con seguimiento y bloquea el release de S8.
- Ninguna historia se marcó `Done` antes del gate; todas pasan a `Done` el 2026-12-26 con el gate APROBADO.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA (aprobación explícita del sponsor, equipo unipersonal).
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos); cobertura de código nuevo/modificado ≥80% (82.9%).
- DoD cumplida por historia; UAT local 10/10 ejecutada y firmada; sin P0/P1 en el alcance revisado.
- Checklist completo: [sprint-01-gate.md](sprint-01-gate.md).
- Resultado del gate: **APROBADO** (2026-12-26). Auditoría histórica 2026-12-20: **RECHAZADO** por ausencia de implementación y S0 pendiente, superada por el avance y cierre documentado.
