# Sprint S8 — Seguridad, escala, handover y release

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Replanificación (2026-12-26):** S8 pasa de 24 SP / 10 días a **38 SP / 15 días hábiles (Semanas 16–18)** con **US-037** (matriz OS real) y **US-038** (piloto real 1–2 equipos y UAT de campo), trasladadas formalmente desde S1 por cambio de alcance aprobado por el PO/sponsor ([sprint-01-scope-change.md](sprint-01-scope-change.md), no waiver).  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-08-gate.md). S8 sigue bloqueado por secuencia: S1 está APROBADO (2026-12-26), pero S2–S7 no han iniciado.  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S8
- **Calendario:** Semanas 16–18 (15 días hábiles; replanificado 2026-12-26)
- **Duración:** 15 días hábiles
- **Capacidad:** 38 SP
- **Comprometido:** 38 SP
- **Buffer:** 0 SP
- **Dependencias:** S7
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-08.yaml) · [Set de pruebas](../qa/sprint-08/README.md) · [UAT](../uat/sprint-08.md) · [Gate](sprint-08-gate.md) · [Cambio de alcance S1](sprint-01-scope-change.md)

## 2. Objetivo

Cerrar el MVP con matriz OS real (Windows Session 1, Wayland, reboot y servicio en VM), piloto real 1–2 equipos, hardening de seguridad, pruebas de carga/escala, documentación operativa y un release candidate desplegable con verificación post-release y rollback. El release (US-036) no se declara sin la matriz OS real y el piloto aprobados.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-033](../user-stories/US-033.md) | Hardening de seguridad, revisión de dependencias y pentest interno | E10 | P0 | 6 | US-003, US-007, US-024, US-030 | Backlog |
| [US-034](../user-stories/US-034.md) | Pruebas de carga, escala multi-sitio y presupuesto de rendimiento | E10 | P0 | 6 | US-009, US-019, US-031 | Backlog |
| [US-035](../user-stories/US-035.md) | Documentación operativa, capacitación y handover | E10 | P0 | 4 | US-028, US-031, US-032 | Backlog |
| [US-036](../user-stories/US-036.md) | Release candidate, despliegue a producción y verificación post-release | E10 | P0 | 8 | US-033, US-034, US-035, US-037, US-038 | Backlog |
| [US-037](../user-stories/US-037.md) | Matriz OS real: Windows Session 1, Wayland, reboot y servicio en VM | E3 | P0 | 8 | US-006, US-008, US-024 | Backlog |
| [US-038](../user-stories/US-038.md) | Piloto real 1–2 equipos y UAT de campo | E5 | P0 | 6 | US-005, US-009, US-037 | Backlog |

**Total:** 38 SP de 38 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).
- **Origen de US-037/US-038:** no son alcance nuevo del MVP; son el trabajo dependiente de VMs/OS real y piloto de campo que se trasladó desde S1 el 2026-12-26 mediante cambio de alcance aprobado (no waiver). SQLite local del agente permanece en US-024 (S5).

## 5. Capacidad y calendario

- Calendario: Semanas 16–18 (15 días hábiles; replanificado 2026-12-26).
- Capacidad planificada: 38 SP; comprometido 38 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead (equipo unipersonal; aprobación explícita del sponsor conforme a `docs/delivery/README.md` §7).
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint. El incremento de 14 SP respecto al plan original (24 SP) corresponde exactamente a US-037 (8 SP) + US-038 (6 SP).

## 6. Dependencias

- Dependencias de sprint: S7 (no iniciado; S1 APROBADO 2026-12-26, S2–S7 pendientes).
- US-033: US-003, US-007, US-024, US-030.
- US-034: US-009, US-019, US-031.
- US-035: US-028, US-031, US-032.
- US-036: US-033, US-034, US-035, **US-037, US-038**.
- US-037: US-006, US-008, US-024.
- US-038: US-005, US-009, US-037.

## 7. Riesgos y mitigaciones

- El release no debe iniciar sin todos los gates previos aprobados; este sprint está bloqueado hasta entonces.
- Los escaneos pueden encontrar hallazgos P0/P1; no se aceptan waivers de seguridad.
- El despliegue a producción requiere ventana, backup verificado y plan de rollback ensayado.
- **Disponibilidad de VMs y equipos reales:** US-037/US-038 requieren VMs Windows con sesión interactiva, VMs Linux con Wayland y 1–2 equipos reales accesibles vía Tailscale. Si no están disponibles, S8 no se cierra y US-036 (release) no se inicia; no se admite waiver ni declarar release sin ellos.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: VMs Windows/Linux reales (Windows Session 1/broker con IPC, Wayland, reboot real, servicio instalado), piloto de campo con 1–2 equipos y UAT firmada; escaneos de seguridad/dependencias, pruebas negativas authz/RLS/API local, carga y reconexión masiva, validación de enlaces/docs, smoke post-release y ensayo de migración/rollback.
- Plan detallado y estado de ejecución: [qa/sprint-08/README.md](../qa/sprint-08/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sprint no iniciado, sin código/commit de S8 y sin entorno de VMs/piloto).
- Casos smoke: 6 (US-037/US-038 añadidos el 2026-12-26)
- Casos unit: 6
- Casos integration: 6
- Casos e2e: 6

## 9. UAT

- Enfoque: UAT de campo en 1–2 equipos reales (US-038), validación en VMs Windows/Linux (US-037) y aceptación final del PO/cliente; Tech Lead/QA revisan matriz OS, informe de seguridad, capacidad, handover y evidencia de release.
- Lista de casos y firmas: [uat/sprint-08.md](../uat/sprint-08.md).
- Casos: 12 (8 originales + 4 de US-037/US-038); estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba — incluidas VMs y equipos reales — y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging, VMs ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos), incluyendo las pruebas en VMs reales y el piloto de campo.
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-08-gate.md](sprint-08-gate.md).
- Resultado de auditoría actual: **RECHAZADO** (auditoría histórica 2026-12-20; sprint no iniciado).
