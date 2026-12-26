# Sprint S1 — Enrolamiento, agente mínimo y comandos firmados

> **Estado:** **EN CURSO** (iniciado 2026-12-22 tras aprobar el gate de S0).
> **Gate S1:** **EN CURSO — NO APROBADO** (cierre no solicitado; faltan P1 técnicos, UAT firmada y aprobaciones) — ver [checklist del gate](sprint-01-gate.md).
> **Regla:** ninguna historia de S1 se marca `Done` ni se pasa a S2 hasta aprobar el Sprint Gate S1 (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S1
- **Calendario:** Semanas 2–3 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 32 SP
- **Comprometido:** 32 SP
- **Buffer:** 0 SP
- **Dependencias:** S0 (gate APROBADO 2026-12-22)
- **Estado:** En curso — US-005..US-009 en progreso con implementación y pruebas automatizadas locales; ninguna historia `Done`. Última actualización: 2026-12-26 (commits `2722e8e` capturas/tokens, `2ce3d83` servicio/empaquetado/calidad y `4db1fd6` tests/cobertura).
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-01.yaml) · [Set de pruebas](../qa/sprint-01/README.md) · [UAT](../uat/sprint-01.md) · [Gate](sprint-01-gate.md) · [Evidencia](../evidence/sprint-01/RESULTS.md)

## 2. Objetivo

Enrolar dispositivos con código one-time, ejecutar un agente Go mínimo en Windows/Linux y operar comandos firmados screenshot/reboot con auditoría.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-005](../user-stories/US-005.md) | Enrolamiento one-time y tokens de dispositivo | E2 | P0 | 5 | US-002, US-003, US-004 | En progreso |
| [US-006](../user-stories/US-006.md) | Agente Go base multiplataforma con heartbeat y journal | E3 | P0 | 8 | US-004, US-005 | En progreso |
| [US-007](../user-stories/US-007.md) | Comandos firmados, outbox idempotente y auditoría | E4 | P0 | 8 | US-002, US-004, US-006 | En progreso |
| [US-008](../user-stories/US-008.md) | Ejecución screenshot y reboot en Windows/Linux | E3 | P0 | 6 | US-006, US-007 | En progreso |
| [US-009](../user-stories/US-009.md) | Panel de dispositivos, estados y piloto 1–2 equipos | E5 | P0 | 5 | US-003, US-005, US-006, US-008 | En progreso |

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

- Dependencias de sprint: S0 (**APROBADO 2026-12-22**).
- US-005: US-002, US-003, US-004.
- US-006: US-004, US-005.
- US-007: US-002, US-004, US-006.
- US-008: US-006, US-007.
- US-009: US-003, US-005, US-006, US-008.

## 7. Riesgos y mitigaciones

- Session 0/1 en Windows y Wayland en Linux pueden impedir screenshot; debe fallar limpio y reportar capability. **Materializado parcialmente:** Windows Session 1 broker pendiente; el agente reporta `screenshot.supported=false` en Windows hasta implementarlo (S1-DEBT-01).
- Reinicio durante pruebas: usar VMs/equipos de piloto y ventana acordada; el reboot real en VM sigue pendiente (S1-DEBT-03).
- **Riesgo de secuencia:** mitigado; gate S0 APROBADO el 2026-12-22. S2 permanece bloqueado hasta aprobar S1.

## 8. Plan de pruebas

- Enfoque: Unit de firma/idempotencia y backoff; integration de enrolamiento, outbox, estados y aislamiento; e2e de enrolar→heartbeat→comando→auditoría; smoke de agente/API/consola.
- Plan detallado y estado de ejecución: [qa/sprint-01/README.md](../qa/sprint-01/README.md).
- Estado actual (2026-12-26, commits `2722e8e` + `2ce3d83`, tests/cobertura `4db1fd6`): **parcial** — automatización local en verde (`17` paquetes unit `ok`, `17` paquetes integration/contract `ok`, OpenAPI 35 paths/60 schemas, smoke `28/28`, E2E S0 `12/12`, E2E S1 `78/78` con captura X11 real Xvfb+ffmpeg, UI smoke `38/38`, builds Linux/Windows, `systemd-analyze verify`, govulncheck sin vulnerabilidades, cobertura 39.1% global / 82.9% en código nuevo/modificado, umbral ≥80% cumplido); faltan pruebas reales en VM Windows/Linux (Session 1, captura Windows, Wayland real, reboot real), servicio instalado/en operación y UAT de piloto.
- Evidencia: [`evidence/sprint-01/RESULTS.md`](../evidence/sprint-01/RESULTS.md).
- Casos smoke: 5 (3 PASS local, 2 pendientes de VM/UAT)
- Casos unit: 5 (5 PASS)
- Casos integration: 6 (6 PASS)
- Casos e2e: 5 (2 PASS local, 2 parciales, 1 NO EJECUTADO)

## 9. UAT

- Enfoque: Piloto en 1–2 equipos: enrolar, ver estado online, ejecutar screenshot/reboot y revisar auditoría; código inválido/vencido falla limpio.
- Lista de casos y firmas: [uat/sprint-01.md](../uat/sprint-01.md).
- Casos: 10; estado: **NO EJECUTADA / SIN FIRMA** (0/10 ejecutados; pendiente piloto 1–2 equipos Windows/Linux y comandos `screenshot`/`reboot` reales).

## 10. Estado DoR / DoD

- **DoR:** contenido documentado y datos locales dev disponibles (`make bootstrap` + seed); firmas PO + Tech Lead pendientes de registro y entorno staging/piloto pendiente. El bloqueo de secuencia de S0 quedó resuelto.
- **DoD:** **no cumplida** en ninguna historia. Implementación local y pruebas automatizadas parciales en verde (incluye captura X11 real local, subida/descarga/visualización de screenshot, rotación/revocación de token y empaquetado de servicio verificado localmente); faltan AC completos (broker Windows Session 1, servicio instalado/operado en VM, reboot real en VM, Wayland real), code review, staging, UAT y firmas (la cobertura ya cumple: 82.9% ≥ 80% en `4db1fd6`).
- Ninguna historia está `Done`; el gate S1 no se solicita hasta completar el alcance y UAT.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos); cobertura de código nuevo/modificado ≥80% o umbral acordado.
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-01-gate.md](sprint-01-gate.md).
- Resultado actual del gate: **EN CURSO — NO APROBADO** (auditoría previa 2026-12-20 rechazada por ausencia de implementación y S0 pendiente; estado actualizado el 2026-12-23). Si se evaluara hoy el cierre, sería **RECHAZADO** por P1 abiertos, UAT sin ejecutar/firmar y aprobaciones pendientes.
