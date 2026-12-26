# Sprint Gate Checklist — Sprint S8

- **Sprint:** `S8` — Seguridad, escala, handover y release
- **Objetivo del sprint:** Cerrar el MVP con matriz OS real (Windows Session 1, Wayland, reboot y servicio en VM), piloto real 1–2 equipos, hardening de seguridad, pruebas de carga/escala, documentación operativa y un release candidate desplegable con verificación post-release y rollback.
- **Fechas planificadas:** Semanas 16–18 (15 días hábiles; replanificado 2026-12-26)
- **Capacidad:** 38 SP · **Historias:** 6 (US-033..US-038) · **Buffer:** 0 SP
- **Commit/rama de cierre:** `N/A` — S8 no iniciado; no existe implementación de su alcance (S0/S1 tienen código y gates aprobados, pero S8 depende de S2–S7).
- **Entorno de validación:** `N/A` — sin staging/piloto ni VMs reales asignadas para S8
- **Responsable del gate:** Pendiente de asignación (PO, Tech Lead, QA)
- **Auditoría documental:** 2026-12-20 — agente de IA (no constituye aprobación del gate); actualización de alcance 2026-12-26
- **Veredicto de auditoría:** **RECHAZADO**

> Regla: si falta un ítem obligatorio, hay un P0/P1 abierto, smoke rojo o UAT sin firmar, el resultado es **RECHAZADO**. No se inicia el siguiente sprint ni se marca una historia `Done` hasta que este checklist esté completo y firmado.

> **Actualización 2026-12-26 (replanificación, no waiver):** el PO/sponsor aprobó trasladar desde S1 a S8 las historias **US-037** (matriz OS real: Windows Session 1/broker con IPC, captura Windows/Wayland real, servicio y reboot en VM, 8 SP) y **US-038** (piloto real 1–2 equipos y UAT de campo, 6 SP). S8 pasa a **38 SP / 15 días hábiles (Semanas 16–18)** con 6 historias y US-036 (release) depende de US-037 y US-038. Ver [sprint-01-scope-change.md](sprint-01-scope-change.md). El gate S1 quedó **APROBADO** el 2026-12-26, pero S2–S7 no han iniciado y S8 sigue **NO INICIADO — RECHAZADO** en su auditoría de artefactos.

## Hallazgos bloqueantes de la auditoría

- **Sprint no iniciado / sin implementación de S8:** no existe código, PR, commit ni rama del alcance S8 (US-033..US-038); 0 tasks completadas.
- **Sin DoR firmada:** las historias tienen checklist documental, pero faltan firmas de PO + Tech Lead y datos/entorno de prueba (VMs Windows/Linux, 1–2 equipos reales vía Tailscale).
- **Sin pruebas ejecutadas:** set smoke/unit/integration/e2e planificado (6 casos por set), 0 ejecutados y sin evidencia reproducible.
- **DoD no cumplida:** ninguna historia tiene AC demostrados, code review, tests, staging/VM ni rollback probado.
- **UAT no ejecutada ni firmada:** lista preparada (12 casos), 0 casos ejecutados; no hay firma de PO/cliente.
- **Sin aprobaciones:** no hay registro de aprobación de PO, Tech Lead ni QA; no se admiten waivers para ítems críticos.
- **Bloqueo de secuencia:** S1 está APROBADO (2026-12-26), pero S2–S7 no han iniciado y S7 está **RECHAZADO** en auditoría; este sprint **no se inicia** hasta aprobar los gates anteriores. Este documento audita artefactos de backlog/plan tentativo, no autoriza ejecución.

## A. Artefactos del sprint

| # | Artefacto | Enlace/evidencia | Responsable | Fecha | OK |
|---|---|---|---|---|---|
| 1 | Backlog priorizado y refinado | [backlog.md](../backlog.md) · [sprint-08.yaml](../backlog/sprint-08.yaml) — borrador sin aprobación PO; US-037/US-038 añadidas 2026-12-26 | PO | Pendiente | [ ] |
| 2 | Sprint plan (objetivo, alcance, capacidad, riesgos, plan de pruebas) | [sprint-08.md](sprint-08.md) — borrador sin aprobación PO + Tech Lead (38 SP / 15 días / 6 historias) | PO + Tech Lead | Pendiente | [ ] |
| 3 | User stories con criterios de aceptación | [US-033](../user-stories/US-033.md), [US-034](../user-stories/US-034.md), [US-035](../user-stories/US-035.md), [US-036](../user-stories/US-036.md), [US-037](../user-stories/US-037.md), [US-038](../user-stories/US-038.md) — sin aprobación PO + Tech Lead | PO | Pendiente | [ ] |
| 4 | Tasks por user story | Tasks con responsable/estimación/estado y tareas de prueba en cada US (US-033..US-038); todas `Pendiente` | Tech Lead | Pendiente | [ ] |
| 5 | DoR por historia | Checklists DoR en cada US (US-033..US-038); sin firma PO + Tech Lead | Tech Lead | Pendiente | [ ] |
| 6 | DoD por historia | Checklists DoD en cada US (US-033..US-038); no cumplidas (sin implementación) | Tech Lead + QA | Pendiente | [ ] |
| 7 | Plan de pruebas (smoke/unit/integration/e2e) | [qa/sprint-08/README.md](../qa/sprint-08/README.md) — planificado (6/6/6/6), 0 ejecutados, sin evidencia | QA | Pendiente | [ ] |
| 8 | Lista de UAT | [uat/sprint-08.md](../uat/sprint-08.md) — 12 casos planificados, 0 ejecutados, sin firma | PO | Pendiente | [ ] |

## B. DoR (antes de desarrollo)

- [x] Todas las historias comprometidas tienen ID, persona, necesidad y valor (documentado en las US).
- [x] Criterios de aceptación en Given/When/Then, verificables (documentados).
- [x] Alcance/fuera de alcance y dependencias explícitas (documentados).
- [x] Diseño/contrato/API/esquema enlazado cuando aplica (en cada US).
- [x] NFRs, seguridad, observabilidad y auditoría definidos cuando aplica (en cada US).
- [ ] Enfoque de prueba y datos de prueba definidos/disponibles: enfoque sí; datos y entorno (VMs reales, 1–2 equipos piloto) **no disponibles**.
- [x] Impacto en datos/migraciones/rollback analizado (en cada US).
- [x] Estimación y tasks creadas; [ ] sin bloqueos abiertos (S2–S7 no iniciados y VMs/equipos pendientes).
- [x] Casos de UAT identificados; [ ] stakeholder disponible para firmar y firma registrada.
- [ ] **DoR firmada por PO + Tech Lead por historia.**

**Excepciones/waivers DoR:** ninguna. No procede waiver para firmas/DoR.

## C. Implementación y calidad

- [ ] Todas las tasks comprometidas están completas o renegociadas con el PO (0 tasks completadas).
- [ ] Code review aprobado por alguien distinto de quien implementó (no hay PRs de S8).
- [ ] Sin `TODO` crítico oculto ni deuda sin historia de seguimiento (no verificable sin código de S8).
- [ ] Contratos/OpenAPI/esquema/migraciones actualizados en el mismo cambio (solo diseño previo; sin implementación de S8).
- [ ] Feature flag y plan de rollback definidos cuando aplica (documentado por historia; no probado).

## D. DoD y UAT (por historia)

| Historia | AC demostrados | Code review | Tests | Docs | Rollback | UAT | Estado |
|---|---|---|---|---|---|---|---|
| [US-033](../user-stories/US-033.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-034](../user-stories/US-034.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-035](../user-stories/US-035.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-036](../user-stories/US-036.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-037](../user-stories/US-037.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado; trasladada de S1 el 2026-12-26) |
| [US-038](../user-stories/US-038.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado; trasladada de S1 el 2026-12-26) |

- [x] Ninguna historia se marcó `Done` antes de este gate (todas en `Backlog`).
- [ ] Sin P0/P1 abiertos (no hay ejecución que permita verificar defectos; no verificable).
- [ ] P2 con triage y aceptación explícita (no aplica sin ejecución).

## E. Set de pruebas

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | [Plan QA](../qa/sprint-08/README.md) | — | — | NO EJECUTADO | 0/6 | — |
| Unit | [Plan QA](../qa/sprint-08/README.md) | — | — | NO EJECUTADO | 0/6 | — |
| Integration | [Plan QA](../qa/sprint-08/README.md) | — | — | NO EJECUTADO | 0/6 | — |
| E2E | [Plan QA](../qa/sprint-08/README.md) | — | — | NO EJECUTADO | 0/6 | — |

- [ ] Smoke 100% verde y reproducible.
- [ ] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% o umbral acordado.
- [ ] Integration 100% verde; sin mocks de DB en rutas críticas.
- [ ] E2E de flujos críticos verde (enrolar, publicar, comando, offline/reconexión, rollback, VMs reales y piloto).
- [ ] Fallos intermitentes registrados y corregidos, no ignorados.
- [ ] Evidencia con commit, entorno, fecha y responsable.

**Waivers de pruebas:** ninguno. No procede waiver para smoke rojo/ausente ni pruebas pendientes.

## F. UAT

- [ ] Casos de UAT ejecutados en entorno representativo (incluye VMs reales y 1–2 equipos piloto).
- [ ] Todos los criterios de aceptación verificados.
- [ ] Defectos encontrados registrados con severidad y dueño.
- [ ] Sin P0/P1; P2 aceptados por el PO.
- [ ] Firma del PO/cliente: pendiente — sin fecha ni enlace/evidencia.

**Resultado UAT:** `NO EJECUTADA / RECHAZADA` — sin firma.

## G. Seguridad y operación

- [ ] Authz/tenant/RLS revisados para el sistema completo (S8 no iniciado).
- [ ] Validación de entrada y manejo de errores revisados (S8 no iniciado).
- [ ] Sin secretos en código, logs ni artefactos (verificación integral de S8 pendiente).
- [ ] Dependencias vulnerables revisadas en el alcance final (S8 no iniciado).
- [ ] Migración y rollback probados en staging/producción de ensayo (pendiente; US-036).
- [ ] Observabilidad/alertas y auditoría verificadas en operación (pendiente; S7/US-031).
- [ ] Runbook/operación actualizado y probado (pendiente; US-035).

## H. Documentación y release

- [x] README/docs/ADR actualizados (documentación de diseño y delivery creada; sin implementación de S8).
- [ ] Release notes/changelog del release.
- [ ] Versión/tag y artefactos identificados.
- [ ] Plan de despliegue, monitoreo y rollback.
- [ ] Comunicación a soporte/operación.

## I. Retrospectiva

- [ ] Retro realizada (solo se realiza con el gate aprobado).
- [ ] Acciones con dueño y fecha.
- [ ] Lecciones añadidas a `tasks/lessons.md` (si existe) o al registro de retro del sprint.

## J. Aprobaciones

| Rol | Nombre | Decisión | Fecha | Comentario |
|---|---|---|---|---|
| Product Owner | | Pendiente | | Sin aprobación registrada |
| Tech Lead | | Pendiente | | Sin aprobación registrada |
| QA | | Pendiente | | Sin aprobación registrada |
| Seguridad/Ops (si aplica) | | Pendiente | | Sin aprobación registrada |

## K. Waivers del sprint

| ID | Ítem | Motivo | Impacto | Mitigación | Expira | Aprobado por | Historia de seguimiento |
|---|---|---|---|---|---|---|---|
| — | Ninguno | — | — | — | — | — | — |

No se registran waivers. No proceden para P0/P1, smoke ausente/rojo, seguridad, pérdida de datos, AC incumplidos ni UAT sin firma.

## L. Resultado final

- [ ] **APROBADO** — todos los ítems obligatorios completos, sin P0/P1, smoke/UAT verdes.
- [x] **RECHAZADO** — falta implementación/evidencia del alcance S8, DoR/DoD sin firmar, pruebas no ejecutadas y UAT sin firma.
- [x] **BLOQUEADO POR SECUENCIA** — S2–S7 no iniciados; el sprint S8 no puede iniciarse.

**Decisión:** `RECHAZADO`  
**Fecha de auditoría:** 2026-12-20 (actualización de alcance 2026-12-26)  
**Fecha de cierre del sprint:** — (no cerrado)

**Notas y acciones requeridas para re-auditar:**

1. Aprobar los Sprint Gates de S2–S7 en secuencia (S1 ya APROBADO el 2026-12-26); no iniciar S8 mientras falte un gate previo.
2. Firmar DoR por historia (PO + Tech Lead) y disponer de VMs Windows/Linux, 1–2 equipos reales vía Tailscale y entorno de prueba.
3. Ejecutar smoke/unit/integration/e2e con evidencia reproducible (commit, entorno, comando, fecha, conteos, cobertura), incluyendo US-037 (matriz OS real) y US-038 (piloto/UAT de campo).
4. Cumplir DoD por historia, desplegar en staging y ejecutar UAT con firma de PO/cliente (12 casos).
5. Registrar aprobaciones de PO, Tech Lead, QA (y Seguridad/Ops si aplica) y repetir este checklist completo.
6. Evidencia específica a vigilar en este sprint: Verificar que no se libera nada sin gates previos aprobados, sin hallazgos P0/P1 de seguridad, con matriz OS real (Windows Session 1/Wayland/servicio/reboot en VM), piloto de campo firmado y rollback ensayado.

> Si el resultado es RECHAZADO: no se inicia el siguiente sprint, no se despliega a producción, no se declara release/demo y las historias permanecen en `Backlog`. Se corrige y se repite el checklist completo. Staging sigue disponible para correcciones y UAT.
