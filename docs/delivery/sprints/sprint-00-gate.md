# Sprint Gate Checklist — Sprint S0

- **Sprint:** `S0` — Fundación, contratos y CI
- **Objetivo del sprint:** Dejar repositorio, esquema PostgreSQL con RLS, autenticación/RBAC y contratos OpenAPI listos para construir agente y panel.
- **Fechas planificadas:** Semana 1 (5 días hábiles)
- **Commit/rama de cierre:** `390ec4dddbfab5951f245f15563f336adf323e60` / `main`
- **Entorno de validación:** local dev (PostgreSQL 16 `127.0.0.1:55432`, API `127.0.0.1:18081`); CI workflow `.github/workflows/ci.yml`
- **Responsable del gate:** sponsor/owner Guillermo Zambrano (equipo unipersonal; aprobación explícita del sponsor según `docs/delivery/README.md` §7)
- **Fecha de cierre:** 2026-12-22
- **Veredicto:** **APROBADO**

> Regla: si falta un ítem obligatorio, hay un P0/P1 abierto, smoke rojo o UAT sin firmar, el resultado es **RECHAZADO**. Aprobación explícita del sponsor registrada para equipo unipersonal; no hay segundo revisor humano.

## A. Artefactos del sprint

| # | Artefacto | Enlace/evidencia | Responsable | Fecha | OK |
|---|---|---|---|---|---|
| 1 | Backlog priorizado y refinado | [backlog.md](../backlog.md) · [sprint-00.yaml](../backlog/sprint-00.yaml) | PO (sponsor) | 2026-12-22 | [x] |
| 2 | Sprint plan | [sprint-00.md](sprint-00.md) | PO + Tech Lead (sponsor) | 2026-12-22 | [x] |
| 3 | User stories con criterios de aceptación | [US-001](../user-stories/US-001.md) · [US-002](../user-stories/US-002.md) · [US-003](../user-stories/US-003.md) · [US-004](../user-stories/US-004.md) | PO + Tech Lead | 2026-12-22 | [x] |
| 4 | Tasks por user story | Tasks con responsable, estimación, estado y pruebas en cada US; implementación/verificación completada en `390ec4d` | Tech Lead | 2026-12-22 | [x] |
| 5 | DoR por historia | Checklists DoR en US-001..US-004; firmadas por PO + Tech Lead (aprobación sponsor) | Tech Lead | 2026-12-22 | [x] |
| 6 | DoD por historia | Checklists DoD en US-001..US-004; AC demostrados con tests/evidencia; UAT aprobada | Tech Lead + QA | 2026-12-22 | [x] |
| 7 | Plan de pruebas | [qa/sprint-00/README.md](../qa/sprint-00/README.md) · [evidence/sprint-00/RESULTS.md](../evidence/sprint-00/RESULTS.md) | QA | 2026-12-22 | [x] |
| 8 | Lista de UAT | [uat/sprint-00.md](../uat/sprint-00.md) — 8/8 PASS, aprobada y firmada por sponsor | PO | 2026-12-22 | [x] |

## B. DoR (antes de desarrollo)

- [x] Historias con ID, persona, necesidad y valor.
- [x] Criterios de aceptación Given/When/Then verificables.
- [x] Alcance/fuera de alcance y dependencias explícitas.
- [x] Diseño/contrato/API/esquema enlazado.
- [x] NFRs, seguridad, observabilidad y auditoría definidos.
- [x] Enfoque de prueba y datos de prueba definidos (`make bootstrap` + seed dev).
- [x] Impacto en datos/migraciones/rollback analizado.
- [x] Estimación y tasks creadas; sin bloqueos abiertos.
- [x] Casos de UAT identificados y stakeholder (sponsor) disponible.
- [x] **DoR firmada por PO + Tech Lead por historia** (aprobación explícita del sponsor, equipo unipersonal).

**Excepciones/waivers DoR:** ninguna.

## C. Implementación y calidad

- [x] Tasks comprometidas completas.
- [x] Revisión de código/calidad: validación técnica por agente + aprobación explícita del sponsor (no hay segundo revisor humano; equipo unipersonal).
- [x] Sin `TODO` crítico oculto ni deuda bloqueante; P2 de cobertura de `cmd/seed`/`cmd/api` registrada para S1.
- [x] Contratos/OpenAPI/esquema/migraciones actualizados en el mismo cambio.
- [x] Feature flag/rollback documentados donde aplica.

## D. DoD y UAT (por historia)

| Historia | AC demostrados | Code review | Tests | Docs | Rollback | UAT | Estado |
|---|---|---|---|---|---|---|---|
| [US-001](../user-stories/US-001.md) | [x] | [x] (sponsor) | [x] | [x] | [x] | [x] | `Done` |
| [US-002](../user-stories/US-002.md) | [x] | [x] (sponsor) | [x] | [x] | [x] | [x] | `Done` |
| [US-003](../user-stories/US-003.md) | [x] | [x] (sponsor) | [x] | [x] | [x] | [x] | `Done` |
| [US-004](../user-stories/US-004.md) | [x] | [x] (sponsor) | [x] | [x] | [x] | [x] | `Done` |

- [x] Ninguna historia se marcó `Done` antes de este gate (se marcaron al aprobar el gate).
- [x] Sin P0/P1 abiertos.
- [x] P2 con triage y aceptación explícita: cobertura de `cmd/seed`/`cmd/api` baja; seguimiento en S1, no bloquea S0.

## E. Set de pruebas

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | `make smoke` | `390ec4d` | local + PostgreSQL dev | PASS | 28/28 | [RESULTS.md](../evidence/sprint-00/RESULTS.md) |
| Unit | `go test -count=1 ./...` | `390ec4d` | local | PASS | 12 paquetes ok | [RESULTS.md](../evidence/sprint-00/RESULTS.md) |
| Integration | `go test -tags=integration -p 1 -count=1 ./...` | `390ec4d` | PostgreSQL 16 real | PASS | 12 paquetes ok | [RESULTS.md](../evidence/sprint-00/RESULTS.md) |
| E2E | `./scripts/e2e-s0.sh` | `390ec4d` | local + API local | PASS | 12/12 (4 casos) | [RESULTS.md](../evidence/sprint-00/RESULTS.md) |

- [x] Smoke 100% verde y reproducible.
- [x] Unit 100% verde; paquetes críticos 75.4%–100%; sin lógica de producción nueva en S0 (tests/scripts/CI), umbral ≥80% sobre código nuevo/modificado: N/A.
- [x] Integration 100% verde; sin mocks de DB en rutas críticas.
- [x] E2E de flujos críticos S0 verde.
- [x] Fallos intermitentes registrados y corregidos (ninguno en ejecución final).
- [x] Evidencia con commit, entorno, fecha y responsable.

**Waivers de pruebas:** ninguno.

## F. UAT

- [x] 8/8 casos ejecutados en entorno local representativo (dev + seed).
- [x] Todos los criterios de aceptación verificados.
- [x] Defectos encontrados registrados con severidad y dueño (corregidos antes del cierre).
- [x] Sin P0/P1; P2 aceptados por el sponsor.
- [x] Firma del PO/cliente: Guillermo Zambrano (owner/sponsor) — 2026-12-22 — [uat/sprint-00.md](../uat/sprint-00.md).

**Resultado UAT:** `APROBADA`

## G. Seguridad y operación

- [x] Authz/tenant/RLS revisados con tests reales de dos tenants.
- [x] Validación de entrada y manejo de errores revisados.
- [x] Sin secretos en código, logs ni artefactos (`.env` ignorado; solo credenciales dev de ejemplo).
- [x] Dependencias revisadas (`go vet`, `go mod verify`; sin vulnerabilidades conocidas reportadas en cierre).
- [x] Migración y rollback probados (migración desde cero/upgrade; rollback documentado).
- [x] Observabilidad/auditoría verificadas (audit_logs append-only + tests).
- [x] Runbook/operación actualizado en README/Makefile/scripts.

## H. Documentación y release

- [x] README/docs/ADR actualizados.
- [x] Release notes/changelog: [CHANGELOG.md](../../../CHANGELOG.md).
- [x] Versión/tag y artefactos identificados (`v0.1.0-s0` / commit `390ec4d`).
- [x] Plan de despliegue, monitoreo y rollback documentados.
- [x] Comunicación a soporte/operación registrada en README y docs de delivery.

## I. Retrospectiva

- [x] Retro realizada (2026-12-22).
- [x] Acciones con dueño y fecha:
  - No repetir bloat de tests: priorizar funcionalidad y cobertura de casos críticos (owner, inmediato).
  - Evitar borrar CI o cambiar alcance sin justificación (owner, inmediato).
  - Evidencia generada desde el commit real y versionada (owner, inmediato).
- [x] Lecciones registradas en este checklist (no existe `tasks/lessons.md`).

## J. Aprobaciones

| Rol | Nombre | Decisión | Fecha | Comentario |
|---|---|---|---|---|
| Product Owner | Guillermo Zambrano (owner/sponsor) | APRUEBA | 2026-12-22 | Aprobación explícita de cierre y paso a S1 |
| Tech Lead | Guillermo Zambrano (owner/sponsor) | APRUEBA | 2026-12-22 | Revisión de plan y evidencia; equipo unipersonal |
| QA | Verificación automatizada QA + sponsor | APRUEBA | 2026-12-22 | Smoke/unit/integration/e2e verdes en `390ec4d` |
| Seguridad/Ops | Guillermo Zambrano (owner/sponsor) | APRUEBA | 2026-12-22 | Auth/RLS/secretos/migraciones revisados |

## K. Waivers del sprint

| ID | Ítem | Motivo | Impacto | Mitigación | Expira | Aprobado por | Historia de seguimiento |
|---|---|---|---|---|---|---|---|
| — | Ninguno | — | — | — | — | — | — |

## L. Resultado final

- [x] **APROBADO** — todos los ítems obligatorios completos, sin P0/P1, smoke/UAT verdes.
- [ ] **RECHAZADO**

**Decisión:** `APROBADO`  
**Fecha de cierre:** 2026-12-22  
**Notas:** Equipo unipersonal; se aplica aprobación explícita del sponsor conforme a `docs/delivery/README.md` §7. Commit verificado `390ec4d`; evidencia reproducible en `docs/delivery/evidence/sprint-00/RESULTS.md`. Sprint S1 habilitado.
