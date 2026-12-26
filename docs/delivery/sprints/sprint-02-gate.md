# Sprint Gate Checklist — Sprint S2

- **Sprint:** `S2` — Consolas multi-tenant, auditoría y bootstrap remoto
- **Objetivo del sprint:** Habilitar consola central de plataforma y consola por cliente con RBAC/RLS, grupos y acciones masivas, auditoría/reportes y bootstrapper desatendido con acceso remoto verificado.
- **Fechas planificadas:** Semanas 4–5 (10 días hábiles)
- **Commit/rama de cierre:** `N/A` — S2 no iniciado; S0/S1 tienen código y gates aprobados, pero no existe implementación del alcance S2
- **Entorno de validación:** `N/A` — sin staging/piloto de S2
- **Responsable del gate:** Pendiente de asignación (PO, Tech Lead, QA)
- **Auditoría documental:** 2026-12-20 — agente de IA (no constituye aprobación del gate); actualización de secuencia 2026-12-26
- **Veredicto de auditoría:** **RECHAZADO**

> Regla: si falta un ítem obligatorio, hay un P0/P1 abierto, smoke rojo o UAT sin firmar, el resultado es **RECHAZADO**. No se inicia el siguiente sprint ni se marca una historia `Done` hasta que este checklist esté completo y firmado.
>
> **Actualización 2026-12-26 (secuencia):** el gate S1 quedó **APROBADO** el 2026-12-26 (alcance revisado local/demo; ver [sprint-01-scope-change.md](sprint-01-scope-change.md)). S2 queda **habilitado para planificación**, pero al 2026-12-26 **no ha iniciado**, sus historias siguen en `Backlog` y este checklist conserva la auditoría histórica 2026-12-20 (**RECHAZADO** por ausencia de implementación/evidencia).

## Hallazgos bloqueantes de la auditoría

- **Sin implementación:** no existe código de aplicación, PR, commit ni rama; 0 tasks completadas.
- **Sin DoR firmada:** las historias tienen checklist documental, pero faltan firmas de PO + Tech Lead y datos/entorno de prueba.
- **Sin pruebas ejecutadas:** set smoke/unit/integration/e2e planificado, 0 ejecutados y sin evidencia reproducible.
- **DoD no cumplida:** ninguna historia tiene AC demostrados, code review, tests, staging ni rollback probado.
- **UAT no ejecutada ni firmada:** lista preparada, 0 casos ejecutados; no hay firma de PO/cliente.
- **Sin aprobaciones:** no hay registro de aprobación de PO, Tech Lead ni QA; no se admiten waivers para ítems críticos.
- **Bloqueo de secuencia:** al 2026-12-20 el gate S1 estaba RECHAZADO; fue **APROBADO** el 2026-12-26, por lo que S2 queda habilitado para planificación pero **no iniciado**. Este documento audita artefactos de backlog/plan tentativo, no autoriza ejecución hasta completar planificación/DoR/firmas.

## A. Artefactos del sprint

| # | Artefacto | Enlace/evidencia | Responsable | Fecha | OK |
|---|---|---|---|---|---|
| 1 | Backlog priorizado y refinado | [backlog.md](../backlog.md) · [sprint-02.yaml](../backlog/sprint-02.yaml) — borrador sin aprobación PO | PO | Pendiente | [ ] |
| 2 | Sprint plan (objetivo, alcance, capacidad, riesgos, plan de pruebas) | [sprint-02.md](sprint-02.md) — borrador sin aprobación PO + Tech Lead | PO + Tech Lead | Pendiente | [ ] |
| 3 | User stories con criterios de aceptación | [US-010](../user-stories/US-010.md), [US-011](../user-stories/US-011.md), [US-012](../user-stories/US-012.md), [US-013](../user-stories/US-013.md) — sin aprobación PO + Tech Lead | PO | Pendiente | [ ] |
| 4 | Tasks por user story | Tasks con responsable/estimación/estado y tareas de prueba en cada US ([US-010](../user-stories/US-010.md), [US-011](../user-stories/US-011.md), [US-012](../user-stories/US-012.md), [US-013](../user-stories/US-013.md)); todas `Pendiente` | Tech Lead | Pendiente | [ ] |
| 5 | DoR por historia | Checklists DoR en cada US ([US-010](../user-stories/US-010.md), [US-011](../user-stories/US-011.md), [US-012](../user-stories/US-012.md), [US-013](../user-stories/US-013.md)); sin firma PO + Tech Lead | Tech Lead | Pendiente | [ ] |
| 6 | DoD por historia | Checklists DoD en cada US ([US-010](../user-stories/US-010.md), [US-011](../user-stories/US-011.md), [US-012](../user-stories/US-012.md), [US-013](../user-stories/US-013.md)); no cumplidas (sin implementación) | Tech Lead + QA | Pendiente | [ ] |
| 7 | Plan de pruebas (smoke/unit/integration/e2e) | [qa/sprint-02/README.md](../qa/sprint-02/README.md) — planificado, 0 ejecutados, sin evidencia | QA | Pendiente | [ ] |
| 8 | Lista de UAT | [uat/sprint-02.md](../uat/sprint-02.md) — 0 ejecutados, sin firma | PO | Pendiente | [ ] |

## B. DoR (antes de desarrollo)

- [x] Todas las historias comprometidas tienen ID, persona, necesidad y valor (documentado en las US).
- [x] Criterios de aceptación en Given/When/Then, verificables (documentados).
- [x] Alcance/fuera de alcance y dependencias explícitas (documentados).
- [x] Diseño/contrato/API/esquema enlazado cuando aplica (en cada US).
- [x] NFRs, seguridad, observabilidad y auditoría definidos cuando aplica (en cada US).
- [ ] Enfoque de prueba y datos de prueba definidos/disponibles: enfoque sí; datos y entorno **no disponibles**.
- [x] Impacto en datos/migraciones/rollback analizado (en cada US).
- [x] Estimación y tasks creadas; [ ] sin bloqueos abiertos (gates previos RECHAZADOS y sin implementación).
- [x] Casos de UAT identificados; [ ] stakeholder disponible para firmar y firma registrada.
- [ ] **DoR firmada por PO + Tech Lead por historia.**

**Excepciones/waivers DoR:** ninguna. No procede waiver para firmas/DoR.

## C. Implementación y calidad

- [ ] Todas las tasks comprometidas están completas o renegociadas con el PO (0 tasks completadas).
- [ ] Code review aprobado por alguien distinto de quien implementó (no hay PRs).
- [ ] Sin `TODO` crítico oculto ni deuda sin historia de seguimiento (no verificable sin código).
- [ ] Contratos/OpenAPI/esquema/migraciones actualizados en el mismo cambio (solo diseño previo; sin implementación).
- [ ] Feature flag y plan de rollback definidos cuando aplica (documentado por historia; no probado).

## D. DoD y UAT (por historia)

| Historia | AC demostrados | Code review | Tests | Docs | Rollback | UAT | Estado |
|---|---|---|---|---|---|---|---|
| [US-010](../user-stories/US-010.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-011](../user-stories/US-011.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-012](../user-stories/US-012.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |
| [US-013](../user-stories/US-013.md) | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Backlog` (no iniciado) |

- [x] Ninguna historia se marcó `Done` antes de este gate (todas en `Backlog`).
- [ ] Sin P0/P1 abiertos (no hay ejecución que permita verificar defectos; no verificable).
- [ ] P2 con triage y aceptación explícita (no aplica sin ejecución).

## E. Set de pruebas

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | [Plan QA](../qa/sprint-02/README.md) | — | — | NO EJECUTADO | 0/4 | — |
| Unit | [Plan QA](../qa/sprint-02/README.md) | — | — | NO EJECUTADO | 0/4 | — |
| Integration | [Plan QA](../qa/sprint-02/README.md) | — | — | NO EJECUTADO | 0/4 | — |
| E2E | [Plan QA](../qa/sprint-02/README.md) | — | — | NO EJECUTADO | 0/4 | — |

- [ ] Smoke 100% verde y reproducible.
- [ ] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% o umbral acordado.
- [ ] Integration 100% verde; sin mocks de DB en rutas críticas.
- [ ] E2E de flujos críticos verde (enrolar, publicar, comando, offline/reconexión, rollback).
- [ ] Fallos intermitentes registrados y corregidos, no ignorados.
- [ ] Evidencia con commit, entorno, fecha y responsable.

**Waivers de pruebas:** ninguno. No procede waiver para smoke rojo/ausente ni pruebas pendientes.

## F. UAT

- [ ] Casos de UAT ejecutados en entorno representativo.
- [ ] Todos los criterios de aceptación verificados.
- [ ] Defectos encontrados registrados con severidad y dueño.
- [ ] Sin P0/P1; P2 aceptados por el PO.
- [ ] Firma del PO/cliente: pendiente — sin fecha ni enlace/evidencia.

**Resultado UAT:** `NO EJECUTADA / RECHAZADA` — sin firma.

## G. Seguridad y operación

- [ ] Authz/tenant/RLS revisados (diseñados en docs; no implementados ni verificados).
- [ ] Validación de entrada y manejo de errores revisados (no implementado).
- [ ] Sin secretos en código, logs ni artefactos (no verificable sin código/artefactos).
- [ ] Dependencias vulnerables revisadas (no hay build ni escaneo ejecutado).
- [ ] Migración y rollback probados (no ejecutado).
- [ ] Observabilidad/alertas y auditoría verificadas (no implementado).
- [ ] Runbook/operación actualizado cuando aplica (solo documentación de diseño; sin evidencia de ejecución).

## H. Documentación y release

- [x] README/docs/ADR actualizados (documentación de diseño y delivery creada; sin código).
- [ ] Release notes/changelog.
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
- [x] **RECHAZADO** — falta implementación/evidencia, DoR/DoD sin firmar, pruebas no ejecutadas y UAT sin firma.
- [ ] **BLOQUEADO POR SECUENCIA** — superado: gate S1 **APROBADO** 2026-12-26; S2 habilitado para planificación pero no iniciado.

**Decisión:** `RECHAZADO`  
**Fecha de auditoría:** 2026-12-20  
**Fecha de cierre del sprint:** — (no cerrado)

**Notas y acciones requeridas para re-auditar:**

1. Gate S1 **APROBADO** el 2026-12-26 (secuencia cumplida); completar planificación formal/DoR de S2 antes de iniciar su ejecución.
2. Firmar DoR por historia (PO + Tech Lead) y disponer de datos/entorno de prueba.
3. Ejecutar smoke/unit/integration/e2e con evidencia reproducible (commit, entorno, comando, fecha, conteos, cobertura).
4. Cumplir DoD por historia, desplegar en staging y ejecutar UAT con firma de PO/cliente.
5. Registrar aprobaciones de PO, Tech Lead, QA (y Seguridad/Ops si aplica) y repetir este checklist completo.
6. Evidencia específica a vigilar en este sprint: Verificar aislamiento cross-tenant con pruebas negativas, acciones masivas sin duplicados y acceso remoto solo por Tailscale.

> Si el resultado es RECHAZADO: no se inicia el siguiente sprint, no se despliega a producción, no se declara release/demo y las historias permanecen en `Backlog`. Se corrige y se repite el checklist completo. Staging sigue disponible para correcciones y UAT.
