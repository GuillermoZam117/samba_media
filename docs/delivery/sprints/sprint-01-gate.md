# Sprint Gate Checklist — Sprint S1

- **Sprint:** `S1` — Enrolamiento, agente mínimo y comandos firmados
- **Objetivo del sprint (alcance revisado 2026-12-26):** Enrolar dispositivos con código one-time, ejecutar un agente Go base en Linux/headless y operar comandos firmados screenshot/reboot en el entorno local/demo con auditoría; matriz OS real y piloto de campo trasladados a US-037/US-038 (S8).
- **Fechas planificadas:** Semanas 2–3 (10 días hábiles)
- **Commit/rama de código verificado:** `4db1fd6` (tests/cobertura) sobre código de producción `2ce3d83` + `2722e8e` / `main`; documentación de cierre/replan en commits posteriores.
- **Entorno de validación:** local dev/demo — Linux, Go 1.27.5 (repo fija `go 1.26.0`), PostgreSQL 16 en `127.0.0.1:55432`, API local `127.0.0.1:18081`/`18082`, Xvfb `:90` + ffmpeg para captura X11 real, Chrome 158 + Playwright para UI smoke. VMs reales y equipos piloto: **diferidos formalmente a US-037/US-038 (S8)**.
- **Responsable del gate:** Product Owner / Tech Lead / QA — Guillermo Zambrano (owner/sponsor), aprobación explícita de sponsor por equipo unipersonal (`docs/delivery/README.md` §7).
- **Última actualización:** 2026-12-26 — cierre tras replanificación de alcance aprobada por el PO/sponsor ([sprint-01-scope-change.md](sprint-01-scope-change.md)).
- **Estado actual:** **APROBADO** (2026-12-26).
- **Auditoría histórica:** 2026-12-20 — **RECHAZADO** por ausencia de implementación, pruebas/UAT y gate S0 pendiente. Superada por la aprobación del gate S0 el 2026-12-22, la implementación local de S1 y el cierre del alcance revisado el 2026-12-26.

> Regla: si falta un ítem obligatorio, hay un P0/P1 abierto, smoke rojo o UAT sin firmar, el resultado de cierre es **RECHAZADO**. Aprobación explícita del sponsor registrada para equipo unipersonal; no hay segundo revisor humano.
>
> **Cambio de alcance (no es waiver):** el 2026-12-26 el PO/sponsor aprobó replantear S1 para validar el flujo completo en local/demo y trasladar la matriz OS real y el piloto de campo a historias propias en S8: **US-037** (Windows Session 1/broker, captura Windows, Wayland real, servicio y reboot en VM, 8 SP) y **US-038** (piloto real 1–2 equipos y UAT de campo, 6 SP). S8 se replanificó a 38 SP / 15 días hábiles; US-036 (release) depende de US-037 y US-038.

## A. Artefactos del sprint

| # | Artefacto | Enlace/evidencia | Responsable | Fecha | OK |
|---|---|---|---|---|---|
| 1 | Backlog priorizado y refinado | [backlog.md](../backlog.md) · [sprint-01.yaml](../backlog/sprint-01.yaml) — US-005..US-009 `Done`; US-037/US-038 en [sprint-08.yaml](../backlog/sprint-08.yaml) | PO (sponsor) | 2026-12-26 | [x] |
| 2 | Sprint plan (objetivo, alcance, capacidad, riesgos, plan de pruebas) | [sprint-01.md](sprint-01.md) · [sprint-01-scope-change.md](sprint-01-scope-change.md) | PO + Tech Lead (sponsor) | 2026-12-26 | [x] |
| 3 | User stories con criterios de aceptación | [US-005](../user-stories/US-005.md), [US-006](../user-stories/US-006.md), [US-007](../user-stories/US-007.md), [US-008](../user-stories/US-008.md), [US-009](../user-stories/US-009.md) | PO + Tech Lead (sponsor) | 2026-12-26 | [x] |
| 4 | Tasks por user story | Tasks con responsable/estimación/estado y tareas de prueba completadas en cada US; evidencia en `2722e8e`/`2ce3d83`/`4db1fd6` | Tech Lead | 2026-12-26 | [x] |
| 5 | DoR por historia | Checklists DoR en US-005..US-009; firmadas por PO + Tech Lead (aprobación explícita del sponsor, equipo unipersonal) | Tech Lead | 2026-12-26 | [x] |
| 6 | DoD por historia | Checklists DoD en US-005..US-009; AC demostrados en local/demo, pruebas verdes, UAT aprobada y aprobación explícita del sponsor | Tech Lead + QA | 2026-12-26 | [x] |
| 7 | Plan de pruebas (smoke/unit/integration/e2e) | [qa/sprint-01/README.md](../qa/sprint-01/README.md) · [evidence/sprint-01/RESULTS.md](../evidence/sprint-01/RESULTS.md) — verde en alcance revisado | QA | 2026-12-26 | [x] |
| 8 | Lista de UAT | [uat/sprint-01.md](../uat/sprint-01.md) — 10/10 PASS en local/demo, aprobada y firmada por sponsor | PO | 2026-12-26 | [x] |

## B. DoR (antes de desarrollo)

- [x] Todas las historias comprometidas tienen ID, persona, necesidad y valor (documentado en las US).
- [x] Criterios de aceptación en Given/When/Then, verificables (documentados y ajustados al alcance revisado).
- [x] Alcance/fuera de alcance y dependencias explícitas (documentados; diferidos a US-037/US-038).
- [x] Diseño/contrato/API/esquema enlazado cuando aplica (en cada US).
- [x] NFRs, seguridad, observabilidad y auditoría definidos cuando aplica (en cada US).
- [x] Enfoque de prueba y datos locales dev definidos/disponibles (`make bootstrap` + seed); entorno staging/piloto no aplica al alcance revisado (UAT local/demo; campo en US-038).
- [x] Impacto en datos/migraciones/rollback analizado (en cada US).
- [x] Estimación y tasks creadas; sin bloqueos de secuencia (gate S0 APROBADO el 2026-12-22).
- [x] Casos de UAT identificados; stakeholder (sponsor) disponible y firma registrada.
- [x] **DoR firmada por PO + Tech Lead por historia** (aprobación explícita del sponsor, equipo unipersonal).

**Excepciones/waivers DoR:** ninguna.

## C. Implementación y calidad

- [x] Todas las tasks comprometidas están completas o renegociadas con el PO: implementación local US-005..US-009 completa; lo dependiente de VM/OS real/piloto fue renegociado y movido a US-037/US-038 (S8) el 2026-12-26.
- [x] Revisión de código/calidad: validación técnica por agente + aprobación explícita del sponsor (no hay segundo revisor humano; equipo unipersonal, `docs/delivery/README.md` §7).
- [x] Sin `TODO` crítico oculto ni deuda sin seguimiento: deuda registrada en [QA S1](../qa/sprint-01/README.md) §5; `S1-DEBT-01..04` trasladados formalmente a US-037/US-038; `S1-DEBT-05/06` resueltos localmente.
- [x] Contratos/OpenAPI/esquema/migraciones actualizados en el mismo cambio de código: `openapi/v1.yaml` (35 paths/60 schemas), `pkg/openapiclient/client.gen.go`, `db/migrations/0004_commands.sql` y `0005_screenshots.sql`, `db/schema.postgres.sql`, `docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`, `internal/commands/`, handlers/store y tests en `bea4ad2` y `2722e8e`.
- [x] Feature flag y plan de rollback definidos cuando aplica (documentado por historia; migración fresh/partial/idempotente probada en integración; despliegue/productivo formalizado a US-036 en S8).

## D. DoD y UAT (por historia)

| Historia | AC demostrados | Code review | Tests | Docs | Rollback | UAT | Estado |
|---|---|---|---|---|---|---|---|
| [US-005](../user-stories/US-005.md) | [x] | [x] (sponsor) | [x] | [x] | [x] documentado | [x] | `Done` |
| [US-006](../user-stories/US-006.md) | [x] (base local; VM en US-037) | [x] (sponsor) | [x] | [x] | [x] documentado | [x] | `Done` |
| [US-007](../user-stories/US-007.md) | [x] | [x] (sponsor) | [x] | [x] | [x] documentado | [x] | `Done` |
| [US-008](../user-stories/US-008.md) | [x] (base local; Windows Session 1/Wayland/reboot VM en US-037) | [x] (sponsor) | [x] | [x] | [x] documentado | [x] | `Done` |
| [US-009](../user-stories/US-009.md) | [x] (local/demo; piloto real en US-038) | [x] (sponsor) | [x] | [x] | [x] documentado | [x] | `Done` |

- [x] Ninguna historia se marcó `Done` antes de este gate (se marcan al aprobar el gate).
- [x] Sin P0/P1 abiertos en el alcance revisado; lo diferido tiene historia de seguimiento en S8 (US-037/US-038) que bloquea el release (US-036).
- [x] P2 con triage y aceptación explícita: `S1-DEBT-05` (rotación/revocación) y `S1-DEBT-06` (cobertura ≥80% + CVE) resueltos localmente y aceptados por el sponsor.

## E. Set de pruebas

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | `./scripts/smoke.sh`; `./scripts/e2e-s1.sh`; `scripts/ui-smoke.cjs` | `2ce3d83` + tests `4db1fd6` | local dev/demo + PostgreSQL 16 + Xvfb/ffmpeg + Chrome | PASS | `28/28` smoke; `78/78` E2E S1; `38/38` UI | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |
| Unit | `go test -count=1 ./...` | `4db1fd6` | local Linux | PASS | `17` paquetes `ok`, `2` sin tests (`cmd/seed`, `pkg/openapiclient`); cobertura `39.1%` global / **`82.9%`** (787/949) en código nuevo/modificado ≥80% | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |
| Integration | `go test -tags=integration -p 1 -count=1 ./...` | `4db1fd6` | PostgreSQL 16 real `127.0.0.1:55432` | PASS | `17` paquetes `ok`, `2` sin tests (incluye contract, scope de sitio, migraciones fresh/partial/idempotente y reboot/reconciliación del agente) | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |
| E2E | `./scripts/e2e-s0.sh`; `./scripts/e2e-s1.sh`; `scripts/ui-smoke.cjs`; `go test ./agent/internal/agent -run Reboot` | `2ce3d83` + tests `4db1fd6` | local dev/demo + API/agente local + Xvfb `:90`/ffmpeg + Chrome headless | PASS (alcance revisado) | S0 `12/12`; S1 `78/78` (headless `FAILED` limpio + captura X11 real `SUCCEEDED` con subida/descarga PNG); UI `38/38` (incluye render de captura); reboot/reconciliación PASS | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |

- [x] Smoke 100% verde en el entorno objetivo del alcance revisado (local/demo) y reproducible: `smoke.sh` 28/28, `e2e-s1.sh` 78/78, UI smoke 38/38; VM/servicio real y Windows/Wayland diferidos a US-037.
- [x] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80%: unit verde (`17` paquetes); cobertura medida en `4db1fd6` (`39.1%` global con cliente generado; **`82.9%`** — 787/949 — en archivos nuevos/modificados no generados); umbral ≥80% alcanzado (`S1-DEBT-06` cerrado localmente).
- [x] Integration 100% verde; sin mocks de DB en rutas críticas (PostgreSQL real, dos tenants, RLS, contract tests, migraciones fresh/partial/idempotente).
- [x] E2E de flujos críticos verde con evidencia en el alcance revisado: local/demo incluye enrolamiento, heartbeat, comandos firmados/idempotentes, captura X11 real con subida/descarga PNG, render en consola, headless `FAILED` limpio y reboot simulado con reconciliación; reboot real/Windows Session 1/Wayland en US-037, piloto real en US-038.
- [x] Fallos intermitentes/defectos registrados y corregidos (ver [QA S1](../qa/sprint-01/README.md) §4: `smoke.sh`, `Location` CRLF, favicon 404, capability Windows y `SupplementaryGroups` systemd corregidos en `c9a7898`/`eb57a07`/`2ce3d83`).
- [x] Evidencia con commit, entorno, fecha y responsable registrada en [RESULTS.md](../evidence/sprint-01/RESULTS.md).

**Waivers de pruebas:** ninguno. Los ítems no cubiertos en local fueron trasladados formalmente a US-037/US-038 (S8), no waiverizados.

## F. UAT

- [x] 10/10 casos ejecutados en entorno local dev/demo representativo (mismo criterio que el gate S0 aprobado el 2026-12-22).
- [x] Todos los criterios de aceptación del alcance revisado verificados.
- [x] Defectos encontrados registrados con severidad y dueño (sin defectos abiertos en el alcance revisado; deuda diferida en US-037/US-038).
- [x] Sin P0/P1; P2 aceptados por el PO/sponsor.
- [x] Firma del PO/cliente: Guillermo Zambrano (owner/sponsor) — 2026-12-26 — [uat/sprint-01.md](../uat/sprint-01.md).

**Resultado UAT:** `APROBADA` (10/10 PASS, local/demo; UAT de campo en US-038).

## G. Seguridad y operación

- [x] Authz/tenant/RLS revisados e implementados: tests reales de dos tenants, scope/tenant en comandos/auditoría/screenshots/tokens, `403` vs `404`, `scripts/e2e-s0.sh` y `scripts/e2e-s1.sh`.
- [x] Validación de entrada y manejo de errores revisados: payload allowlist, TTL/longitudes, PNG mágico/límite 25 MiB, errores estructurados y tests unit/integration.
- [x] Sin secretos en código, logs ni artefactos: verificación local; solo credenciales dev documentadas (`.env.example`), token no se escribe en journal/logs; revisión del sponsor bajo excepción de equipo unipersonal.
- [x] Dependencias vulnerables revisadas: `make vuln` (`govulncheck ./...`) → `No vulnerabilities found.` (2026-12-23; dependencias sin cambios desde `2ce3d83`); job `vuln` añadido a CI.
- [x] Migración y rollback probados en el alcance revisado: `TestIntegrationMigrationsFreshPartialAndIdempotent`, `TestIntegrationEnsureAppLoginKeepsRLSAndLeastPrivilege`, `TestIntegrationMigrateRejectsChecksumMismatch` PASS; `make migrate` → versión 5; rollback documentado por US. Deploy a staging/producción y rollback operativo formalizados a US-036 (S8) por cambio de alcance aprobado.
- [x] Observabilidad/auditoría verificadas: auditoría de comandos, capturas, tokens y accesos denegados con tests verdes; journal local `0600` sin token. Métricas/alertas operativas corresponden a US-031 (S7).
- [x] Runbook/operación actualizado: `agent/README.md` y `admin/README.md` con empaquetado, `--env-file`, captura y limitaciones; instalación/operación real en VM en US-037 (S8).

## H. Documentación y release

- [x] README/docs/ADR actualizados (`README.md`, `CHANGELOG.md`, `agent/README.md`, `admin/README.md`, docs de delivery, US/QA/UAT/evidencia/gate S1 y cambio de alcance).
- [x] Release notes/changelog con sección S1 cerrado en `CHANGELOG.md`.
- [x] Artefactos identificados por commit/rama (`2ce3d83` + `4db1fd6` + docs); no se declara tag/release de producto: el release candidate y despliegue a producción son US-036 (S8).
- [x] Plan de despliegue, monitoreo y rollback documentado por US; ejecución en staging/producción formalizada a US-036 (S8) por cambio de alcance aprobado.
- [x] Comunicación a soporte/operación registrada en README, `agent/README.md` y `admin/README.md`.

## I. Retrospectiva

- [x] Retro realizada (2026-12-26).
- [x] Acciones con dueño y fecha:
  - Mantener el alcance del sprint verificable en el entorno disponible; mover trabajo dependiente de hardware/OS real a historias explícitas con AC/UAT propias (owner, inmediato).
  - No usar waivers para P1/AC/UAT: renegociar alcance con PO y registrar trazabilidad (owner, inmediato).
  - Reutilizar evidencia runtime vigente cuando solo cambian tests/docs y declararlo explícitamente (owner, inmediato).
  - Ejecutar UAT local con datos/entorno representativos y firma explícita del sponsor en equipo unipersonal (owner, inmediato).
- [x] Lecciones registradas en este checklist y en [sprint-01-scope-change.md](sprint-01-scope-change.md) (no existe `tasks/lessons.md`).

## J. Aprobaciones

| Rol | Nombre | Decisión | Fecha | Comentario |
|---|---|---|---|---|
| Product Owner | Guillermo Zambrano (owner/sponsor) | APRUEBA | 2026-12-26 | Aprobación explícita del alcance revisado y cierre de S1; paso a planificación S2 |
| Tech Lead | Guillermo Zambrano (owner/sponsor) | APRUEBA | 2026-12-26 | Revisión de plan, evidencia y deuda diferida a US-037/US-038; equipo unipersonal |
| QA | Verificación automatizada QA + sponsor | APRUEBA | 2026-12-26 | Smoke/unit/integration/e2e/UI smoke verdes en alcance revisado; UAT local 10/10 |
| Seguridad/Ops | Guillermo Zambrano (owner/sponsor) | APRUEBA | 2026-12-26 | Auth/RLS/secretos/`govulncheck`/migraciones revisados; sin P1 en alcance revisado |

## K. Waivers del sprint

| ID | Ítem | Motivo | Impacto | Mitigación | Expira | Aprobado por | Historia de seguimiento |
|---|---|---|---|---|---|---|---|
| — | Ninguno | — | — | — | — | — | — |

No se registran waivers. Los ítems dependientes de VMs/OS real/piloto se trasladaron formalmente por cambio de alcance a US-037/US-038 (S8), con AC, pruebas y UAT propias que bloquean el release (US-036).

## L. Resultado final

- [x] **APROBADO** — todos los ítems obligatorios completos en el alcance revisado, sin P0/P1, smoke/UAT verdes.
- [ ] **RECHAZADO**
- [ ] **BLOQUEADO POR SECUENCIA** — no aplica: gate S0 APROBADO el 2026-12-22.

**Decisión:** `APROBADO`  
**Fecha de cierre:** 2026-12-26  
**Notas:** Equipo unipersonal; se aplica aprobación explícita del sponsor conforme a `docs/delivery/README.md` §7. Alcance revisado aprobado por el PO/sponsor el 2026-12-26 ([sprint-01-scope-change.md](sprint-01-scope-change.md)); sin waivers. Commit de código verificado `2ce3d83` + tests/cobertura `4db1fd6`; evidencia reproducible en `docs/delivery/evidence/sprint-01/RESULTS.md`. US-005..US-009 pasan a `Done`. S2 queda habilitado para planificación; el release sigue bloqueado hasta S8 (incluye US-037/US-038 y US-036).
