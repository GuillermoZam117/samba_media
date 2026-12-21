# Sprint Gate Checklist

- **Sprint:** `<NN>`
- **Objetivo del sprint:** `<texto>`
- **Fechas:** `<inicio>` → `<fin>`
- **Commit/rama de cierre:** `<sha>` / `<rama>`
- **Entorno de validación:** `<staging/piloto>`
- **Responsable del gate:** `<nombre>`

> Regla: si falta un ítem obligatorio, hay un P0/P1 abierto, smoke rojo o UAT sin firmar, el
> resultado es **RECHAZADO**. No se inicia el siguiente sprint ni se marca una historia `Done`
> hasta que este checklist esté completo y firmado.

## A. Artefactos del sprint

| # | Artefacto | Enlace/evidencia | Responsable | Fecha | OK |
|---|---|---|---|---|---|
| 1 | Backlog priorizado y refinado | | PO | | [ ] |
| 2 | Sprint plan (objetivo, alcance, capacidad, riesgos, plan de pruebas) | | PO + Tech Lead | | [ ] |
| 3 | User stories con criterios de aceptación | | PO | | [ ] |
| 4 | Tasks por user story | | Tech Lead | | [ ] |
| 5 | DoR por historia | | Tech Lead | | [ ] |
| 6 | DoD por historia | | Tech Lead + QA | | [ ] |
| 7 | Plan de pruebas (smoke/unit/integration/e2e) | | QA | | [ ] |
| 8 | Lista de UAT | | PO | | [ ] |

## B. DoR (antes de desarrollo)

- [ ] Todas las historias comprometidas tienen ID, persona, necesidad y valor.
- [ ] Criterios de aceptación en Given/When/Then, verificables.
- [ ] Alcance/fuera de alcance y dependencias explícitas.
- [ ] Diseño/contrato/API/esquema enlazado cuando aplica.
- [ ] NFRs, seguridad, observabilidad y auditoría definidos cuando aplica.
- [ ] Enfoque de prueba y datos de prueba definidos.
- [ ] Impacto en datos/migraciones/rollback analizado.
- [ ] Estimación y tasks creadas; sin bloqueos abiertos.
- [ ] Casos de UAT identificados y stakeholder disponible.

**Excepciones/waivers DoR:** `<ninguna | detalle>`

## C. Implementación y calidad

- [ ] Todas las tasks comprometidas están completas o renegociadas con el PO.
- [ ] Code review aprobado por alguien distinto de quien implementó.
- [ ] Sin `TODO` crítico oculto ni deuda sin historia de seguimiento.
- [ ] Contratos/OpenAPI/esquema/migraciones actualizados en el mismo cambio.
- [ ] Feature flag y plan de rollback definidos cuando aplica.

## D. DoD y UAT (por historia)

| Historia | AC demostrados | Code review | Tests | Docs | Rollback | UAT | Estado |
|---|---|---|---|---|---|---|---|
| `US-...` | [ ] | [ ] | [ ] | [ ] | [ ] | [ ] | `Verified` / `UAT` |

- [ ] Ninguna historia se marcó `Done` antes de este gate.
- [ ] Sin P0/P1 abiertos.
- [ ] P2 con triage y aceptación explícita (enlace: `<...>`).

## E. Set de pruebas

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | | | | `PASS/FAIL` | | |
| Unit | | | | `PASS/FAIL` | | |
| Integration | | | | `PASS/FAIL` | | |
| E2E | | | | `PASS/FAIL` | | |

- [ ] Smoke 100% verde y reproducible.
- [ ] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% o umbral acordado.
- [ ] Integration 100% verde; sin mocks de DB en rutas críticas.
- [ ] E2E de flujos críticos verde (enrolar, publicar, comando, offline/reconexión, rollback).
- [ ] Fallos intermitentes registrados y corregidos, no ignorados.
- [ ] Evidencia con commit, entorno, fecha y responsable.

**Waivers de pruebas:** `<ninguno | ID, motivo, mitigación, expiración>`

## F. UAT

- [ ] Casos de UAT ejecutados en entorno representativo.
- [ ] Todos los criterios de aceptación verificados.
- [ ] Defectos encontrados registrados con severidad y dueño.
- [ ] Sin P0/P1; P2 aceptados por el PO.
- [ ] Firma del PO/cliente: `<nombre>` — `<fecha>` — `<enlace/evidencia>`.

**Resultado UAT:** `APROBADA / RECHAZADA / APROBADA CON WAIVER`

## G. Seguridad y operación

- [ ] Authz/tenant/RLS revisados.
- [ ] Validación de entrada y manejo de errores revisados.
- [ ] Sin secretos en código, logs ni artefactos.
- [ ] Dependencias vulnerables revisadas.
- [ ] Migración y rollback probados.
- [ ] Observabilidad/alertas y auditoría verificadas.
- [ ] Runbook/operación actualizado cuando aplica.

## H. Documentación y release

- [ ] README/docs/ADR actualizados.
- [ ] Release notes/changelog.
- [ ] Versión/tag y artefactos identificados.
- [ ] Plan de despliegue, monitoreo y rollback.
- [ ] Comunicación a soporte/operación.

## I. Retrospectiva

- [ ] Retro realizada.
- [ ] Acciones con dueño y fecha.
- [ ] Lecciones añadidas a `tasks/lessons.md` (si existe) o al registro de retro del sprint.

## J. Aprobaciones

| Rol | Nombre | Decisión | Fecha | Comentario |
|---|---|---|---|---|
| Product Owner | | `APRUEBA / RECHAZA` | | |
| Tech Lead | | `APRUEBA / RECHAZA` | | |
| QA | | `APRUEBA / RECHAZA` | | |
| Seguridad/Ops (si aplica) | | `APRUEBA / RECHAZA` | | |

## K. Waivers del sprint

| ID | Ítem | Motivo | Impacto | Mitigación | Expira | Aprobado por | Historia de seguimiento |
|---|---|---|---|---|---|---|---|
| | | | | | | | |

## L. Resultado final

- [ ] **APROBADO** — todos los ítems obligatorios completos, sin P0/P1, smoke/UAT verdes.
- [ ] **RECHAZADO** — falta un artefacto, hay P0/P1, smoke rojo o UAT sin firma.

**Decisión:** `APROBADO / RECHAZADO`
**Fecha de cierre:** `<fecha>`
**Notas:** `<texto>`

> Si el resultado es RECHAZADO: no se inicia el siguiente sprint, no se despliega a producción,
> no se declara release/demo y las historias permanecen en `UAT`. Se corrige y se repite el
> checklist completo. Staging sigue disponible para correcciones y UAT.
