# Sprint Gate Checklist — Sprint S1

- **Sprint:** `S1` — Enrolamiento, agente mínimo y comandos firmados
- **Objetivo del sprint:** Enrolar dispositivos con código one-time, ejecutar un agente Go mínimo en Windows/Linux y operar comandos firmados screenshot/reboot con auditoría.
- **Fechas planificadas:** Semanas 2–3 (10 días hábiles)
- **Commit/rama de código verificado:** `4db1fd6` (solo tests/cobertura) sobre código de producción `2ce3d83` + `2722e8e` / `main` (la documentación de S1 es posterior)
- **Entorno de validación:** local dev — Linux, Go 1.27.5 (repo fija `go 1.26.0`), PostgreSQL 16 en `127.0.0.1:55432`, API local `127.0.0.1:18081`/`18082`, Xvfb `:90` + ffmpeg para captura X11 real, Chrome 158 + Playwright para UI smoke. Staging y equipos piloto Windows/Linux: **pendientes**.
- **Responsable del gate:** Pendiente de asignación y firmas (PO, Tech Lead, QA; Seguridad/Ops si aplica).
- **Última actualización:** 2026-12-26 — agente IA (OpenCode); no constituye aprobación del gate.
- **Estado actual:** **EN CURSO — NO APROBADO** (cierre no solicitado; si se evaluara hoy sería **RECHAZADO** por P1 abiertos, UAT sin ejecutar/firmar y aprobaciones pendientes).
- **Auditoría histórica:** 2026-12-20 — **RECHAZADO** por ausencia de implementación, pruebas/UAT y gate S0 pendiente. Superada por la aprobación del gate S0 el 2026-12-22 y el avance local de S1 registrado abajo.

> Regla: si falta un ítem obligatorio, hay un P0/P1 abierto, smoke rojo o UAT sin firmar, el resultado de cierre es **RECHAZADO**. No se inicia el siguiente sprint ni se marca una historia `Done` hasta que este checklist esté completo y firmado.

## Estado actual del sprint (2026-12-26)

- **Secuencia:** gate S0 **APROBADO** el 2026-12-22; S1 habilitado. S2–S8 no iniciados.
- **Implementación local:** US-005..US-009 implementadas parcialmente y commiteadas (`bea4ad2`, `f6320e3`, `c9a7898`, `eb57a07`, `2722e8e`, `2ce3d83`, tests/cobertura `4db1fd6`); ver [evidencia S1](../evidence/sprint-01/RESULTS.md) y [QA S1](../qa/sprint-01/README.md).
- **Automatización local en verde:** `gofmt`/`go vet` OK, OpenAPI (`35` paths / `60` schemas, sin cambios incompatibles), `17` paquetes unit `ok`, `17` paquetes integration/contract `ok` contra PostgreSQL real, smoke `28/28`, E2E S0 `12/12`, E2E S1 `78/78` (incluye captura X11 real con Xvfb+ffmpeg y subida/descarga PNG), UI smoke `38/38` (incluye render de captura), builds Linux/Windows del agente OK, `systemd-analyze verify` OK, sintaxis Bash/PowerShell OK, `govulncheck` sin vulnerabilidades, cobertura medida `39.1%` global / **`82.9%`** (787/949) en código nuevo/modificado no generado (umbral ≥80% cumplido).
- **Pendientes bloqueantes (P1):**
  - `S1-DEBT-01`: broker Windows Session 1 y captura Windows; en Windows `screenshot.supported=false`.
  - `S1-DEBT-02`: empaquetado systemd/polkit/scripts Linux y Windows Service implementados y verificados localmente; faltan instalación y operación real en VMs y SQLite local (diferida a JSON/JSONL documentado).
  - `S1-DEBT-03`: captura X11 real local, subida/descarga PNG y render en consola implementados (`2722e8e`); faltan reboot real en VM, Wayland real y flujo navegador con captura de agente real.
  - `S1-DEBT-04`: UAT en 1–2 equipos piloto no ejecutada ni firmada (0/10).
- **Otros pendientes:** code review por alguien distinto del implementador o aprobación explícita del sponsor (`docs/delivery/README.md` §7), staging/rollback y firmas PO/Tech Lead/QA. `S1-DEBT-05` (rotación/revocación de token) resuelto localmente en `2722e8e`; `S1-DEBT-06` (cobertura ≥80% + CVE) cerrado localmente en `4db1fd6` (`82.9%` en código nuevo/modificado; `govulncheck` verde), pendiente de revisión independiente/aceptación PO.
- **Historias `Done`:** 0. Ninguna historia se marca `Done` antes de aprobar este gate.

## A. Artefactos del sprint

| # | Artefacto | Enlace/evidencia | Responsable | Fecha | OK |
|---|---|---|---|---|---|
| 1 | Backlog priorizado y refinado | [backlog.md](../backlog.md) · [sprint-01.yaml](../backlog/sprint-01.yaml) — US-005..US-009 en progreso; aprobación PO pendiente | PO | 2026-12-23 (actualización) | [ ] |
| 2 | Sprint plan (objetivo, alcance, capacidad, riesgos, plan de pruebas) | [sprint-01.md](sprint-01.md) — actualizado con estado parcial y evidencia al 2026-12-23; aprobación PO + Tech Lead pendiente | PO + Tech Lead | 2026-12-23 (actualización) | [ ] |
| 3 | User stories con criterios de aceptación | [US-005](../user-stories/US-005.md), [US-006](../user-stories/US-006.md), [US-007](../user-stories/US-007.md), [US-008](../user-stories/US-008.md), [US-009](../user-stories/US-009.md); aprobación/firmas pendientes | PO | Pendiente | [ ] |
| 4 | Tasks por user story | Tasks con responsable/estimación/estado y tareas de prueba actualizadas como en progreso/parcial en cada US (2026-12-23) | Tech Lead | 2026-12-23 (actualización) | [ ] |
| 5 | DoR por historia | Checklists DoR en cada US; contenido documentado, firmas PO + Tech Lead pendientes | Tech Lead | Pendiente | [ ] |
| 6 | DoD por historia | Checklists DoD en cada US; parcialmente cumplidas a nivel local, no completas | Tech Lead + QA | Pendiente | [ ] |
| 7 | Plan de pruebas (smoke/unit/integration/e2e) | [qa/sprint-01/README.md](../qa/sprint-01/README.md) — plan ejecutado parcialmente con evidencia local, cobertura y govulncheck; QA sign-off pendiente | QA | 2026-12-23 (actualización) | [ ] |
| 8 | Lista de UAT | [uat/sprint-01.md](../uat/sprint-01.md) — 0/10 ejecutados en piloto, sin firma | PO | Pendiente | [ ] |

## B. DoR (antes de desarrollo)

- [x] Todas las historias comprometidas tienen ID, persona, necesidad y valor (documentado en las US).
- [x] Criterios de aceptación en Given/When/Then, verificables (documentados).
- [x] Alcance/fuera de alcance y dependencias explícitas (documentados).
- [x] Diseño/contrato/API/esquema enlazado cuando aplica (en cada US).
- [x] NFRs, seguridad, observabilidad y auditoría definidos cuando aplica (en cada US).
- [x] Enfoque de prueba y datos locales dev definidos/disponibles (`make bootstrap` + seed); datos/entorno de staging y equipos piloto **pendientes**.
- [x] Impacto en datos/migraciones/rollback analizado (en cada US).
- [x] Estimación y tasks creadas; sin bloqueos de secuencia (gate S0 APROBADO el 2026-12-22).
- [x] Casos de UAT identificados; stakeholder disponible para firmar **pendiente**.
- [ ] **DoR firmada por PO + Tech Lead por historia.**

**Excepciones/waivers DoR:** ninguna. No procede waiver para firmas/DoR.

## C. Implementación y calidad

- [ ] Todas las tasks comprometidas están completas o renegociadas con el PO (parcial: implementación local US-005..US-009; pendientes P1 en US-006/US-008 y piloto/US-009).
- [ ] Code review aprobado por alguien distinto de quien implementó (no hay PR ni revisor independiente; opción de equipo unipersonal: aprobación explícita del sponsor, aún pendiente).
- [x] Sin `TODO` crítico oculto ni deuda sin seguimiento: deuda registrada como S1-DEBT-01..06 en [QA S1](../qa/sprint-01/README.md) §5 (S1-DEBT-05/06 resueltos localmente; S1-DEBT-02/03 parciales con evidencia local); los P1 bloquean el cierre.
- [x] Contratos/OpenAPI/esquema/migraciones actualizados en el mismo cambio de código: `openapi/v1.yaml` (35 paths/60 schemas), `pkg/openapiclient/client.gen.go`, `db/migrations/0004_commands.sql` y `0005_screenshots.sql`, `db/schema.postgres.sql`, `docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`, `internal/commands/`, handlers/store y tests en `bea4ad2` y `2722e8e`.
- [x] Feature flag y plan de rollback definidos cuando aplica (documentado por historia; no probado en staging).

## D. DoD y UAT (por historia)

| Historia | AC demostrados | Code review | Tests | Docs | Rollback | UAT | Estado |
|---|---|---|---|---|---|---|---|
| [US-005](../user-stories/US-005.md) | Parcial (rotación/revocación implementada y verificada; falta UAT/code review) | [ ] | Parcial: unit/integration/smoke/E2E local verdes; UAT no | [x] | [x] documentado | [ ] | En progreso — no Done |
| [US-006](../user-stories/US-006.md) | Parcial (empaquetado y env-file implementados; servicio en VM/SQLite pendientes) | [ ] | Parcial: unit/integration/E2E local y verificación systemd/PowerShell; VM/servicio no | [x] | [x] documentado | [ ] | En progreso — no Done |
| [US-007](../user-stories/US-007.md) | Parcial (ciclo local, concurrencia y captura X11 real local verdes; Windows/VM y UAT pendientes) | [ ] | Parcial: unit/integration/E2E local; UAT no | [x] | [x] documentado | [ ] | En progreso — no Done |
| [US-008](../user-stories/US-008.md) | Parcial (Linux/X11 real local, subida/descarga, reboot con stubs; Windows Session 1, Wayland y reboot VM pendientes) | [ ] | Parcial: unit/integration/e2e local; smoke/E2E VM no ejecutado | [x] | [x] documentado | [ ] | En progreso — no Done |
| [US-009](../user-stories/US-009.md) | Parcial (API/UI/sweeper y render de captura local; piloto 1–2 equipos pendiente) | [ ] | Parcial: unit/integration/UI smoke/E2E local; piloto no | [x] | [x] documentado | [ ] | En progreso — no Done |

- [x] Ninguna historia se marcó `Done` antes de este gate (todas en `En progreso`).
- [ ] Sin P0/P1 abiertos: hay P1 abiertos (`S1-DEBT-01..04`) que bloquean el cierre.
- [ ] P2 con triage y aceptación explícita: `S1-DEBT-05` resuelto localmente; `S1-DEBT-06` resuelto localmente (cobertura 82.9% ≥ 80%, govulncheck verde); aceptación PO pendiente.

## E. Set de pruebas

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | `./scripts/smoke.sh`; `./scripts/e2e-s1.sh`; `scripts/ui-smoke.cjs` | `2ce3d83` | local dev + PostgreSQL 16 | PASS local / PARCIAL entorno objetivo | `28/28` smoke; `78/78` E2E S1; `38/38` UI; faltan VM/servicio | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |
| Unit | `go test -count=1 ./...` | `4db1fd6` | local Linux | PASS | `17` paquetes `ok`, `2` sin tests (`cmd/seed`, `pkg/openapiclient`); cobertura `39.1%` global / **`82.9%`** (787/949) en código nuevo/modificado ≥80% | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |
| Integration | `go test -tags=integration -p 1 -count=1 ./...` | `4db1fd6` | PostgreSQL 16 real `127.0.0.1:55432` | PASS | `17` paquetes `ok`, `2` sin tests (incluye contract y scope de sitio en tokens/screenshots) | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |
| E2E | `./scripts/e2e-s0.sh`; `./scripts/e2e-s1.sh`; `scripts/ui-smoke.cjs` | `2ce3d83` | local + API/agente local + Xvfb `:90`/ffmpeg + Chrome headless | PARCIAL | S0 `12/12`; S1 `78/78` (headless `FAILED` limpio + captura X11 real `SUCCEEDED` con subida/descarga PNG); UI `38/38` (incluye render de captura); faltan reboot VM, captura Windows Session 1, Wayland real | [RESULTS.md](../evidence/sprint-01/RESULTS.md) |

- [ ] Smoke 100% verde en el entorno objetivo y reproducible: local verde, pero faltan VM Windows/Linux con servicio instalado y captura Windows/Session 1/Wayland real.
- [x] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% o umbral acordado: unit verde (`17` paquetes); cobertura medida en `4db1fd6` (`39.1%` global con cliente generado; **`82.9%`** — 787/949 — en archivos nuevos/modificados no generados); umbral ≥80% alcanzado (`S1-DEBT-06` cerrado localmente).
- [x] Integration 100% verde; sin mocks de DB en rutas críticas (PostgreSQL real, dos tenants, RLS, contract tests).
- [ ] E2E de flujos críticos verde con evidencia: local parcial en verde (incluye captura X11 real local); faltan reboot real en VM, captura Windows Session 1, Wayland real y flujo navegador con captura de agente real.
- [x] Fallos intermitentes/defectos registrados y corregidos (ver [QA S1](../qa/sprint-01/README.md) §4: `smoke.sh`, `Location` CRLF, favicon 404, capability Windows y `SupplementaryGroups` systemd corregidos en `c9a7898`/`eb57a07`/`2ce3d83`).
- [x] Evidencia con commit, entorno, fecha y responsable registrada en [RESULTS.md](../evidence/sprint-01/RESULTS.md).

**Waivers de pruebas:** ninguno. No procede waiver para smoke de entorno objetivo/UAT pendientes.

## F. UAT

- [ ] Casos de UAT ejecutados en entorno representativo (0/10; sólo prechecks automatizados locales que no sustituyen UAT).
- [ ] Todos los criterios de aceptación verificados.
- [ ] Defectos encontrados registrados con severidad y dueño (sin ejecución de UAT; deuda técnica registrada en QA).
- [ ] Sin P0/P1; P2 aceptados por el PO.
- [ ] Firma del PO/cliente: pendiente — sin fecha ni enlace/evidencia.

**Resultado UAT:** `NO EJECUTADA / SIN FIRMA` — bloquea el gate.

## G. Seguridad y operación

- [x] Authz/tenant/RLS revisados e implementados: tests reales de dos tenants, scope/tenant en comandos/auditoría, `403` vs `404`, `scripts/e2e-s0.sh` y `scripts/e2e-s1.sh`.
- [x] Validación de entrada y manejo de errores revisados: payload allowlist, TTL/longitudes, errores estructurados y tests unit/integration.
- [x] Sin secretos en código, logs ni artefactos: verificación local; solo credenciales dev documentadas (`.env.example`), token no se escribe en journal/logs; revisión independiente pendiente.
- [x] Dependencias vulnerables revisadas: `make vuln` (`govulncheck ./...`) → `No vulnerabilities found.` (2026-12-23); job `vuln` añadido a CI; revisión independiente pendiente.
- [ ] Migración y rollback probados: migraciones `0004` y `0005` aplicadas y probadas en integración (`make migrate` → versión 5); rollback real no ejecutado.
- [ ] Observabilidad/alertas y auditoría verificadas: auditoría de comandos y journal local con tests verdes; métricas/alertas operativas y revisión independiente pendientes.
- [ ] Runbook/operación actualizado: `agent/README.md` y `admin/README.md` actualizados con empaquetado, `--env-file`, captura y limitaciones; instalación como servicio y operación en VM piloto pendientes.

## H. Documentación y release

- [x] README/docs/ADR actualizados (`README.md`, `CHANGELOG.md`, `agent/README.md`, `admin/README.md`, US/QA/UAT/evidencia S1).
- [x] Release notes/changelog con sección S1 en curso (`CHANGELOG.md` `[Unreleased]`); release final no declarado.
- [ ] Versión/tag y artefactos identificados (no hay tag/release ni gate aprobado).
- [ ] Plan de despliegue, monitoreo y rollback probado en staging (rollback documentado por US; staging pendiente).
- [ ] Comunicación a soporte/operación.

## I. Retrospectiva

- [ ] Retro realizada (no se realiza hasta aprobar el gate).
- [ ] Acciones con dueño y fecha.
- [ ] Lecciones añadidas a `tasks/lessons.md` (si existe) o al registro de retro del sprint.

## J. Aprobaciones

| Rol | Nombre | Decisión | Fecha | Comentario |
|---|---|---|---|---|
| Product Owner | | Pendiente | | Sin aprobación registrada |
| Tech Lead | | Pendiente | | Sin aprobación registrada |
| QA | | Pendiente | | Evidencia local verde; faltan entorno objetivo y UAT |
| Seguridad/Ops (si aplica) | | Pendiente | | Revisión de comandos/firma/secretos pendiente |

## K. Waivers del sprint

| ID | Ítem | Motivo | Impacto | Mitigación | Expira | Aprobado por | Historia de seguimiento |
|---|---|---|---|---|---|---|---|
| — | Ninguno | — | — | — | — | — | — |

No se registran waivers. No proceden para P0/P1, smoke ausente/rojo, seguridad, pérdida de datos, AC incumplidos ni UAT sin firma.

## L. Resultado final

- [ ] **APROBADO** — todos los ítems obligatorios completos, sin P0/P1, smoke/UAT verdes.
- [ ] **RECHAZADO** — aplicable a la auditoría histórica 2026-12-20; no es el estado de seguimiento actual.
- [ ] **BLOQUEADO POR SECUENCIA** — no aplica: gate S0 APROBADO el 2026-12-22.
- [x] **EN CURSO — NO APROBADO** — cierre no solicitado; existen P1 abiertos, UAT sin ejecutar/firmar y aprobaciones pendientes.

**Estado actual:** `EN CURSO — NO APROBADO`
**Fecha de actualización:** 2026-12-26
**Fecha de cierre del sprint:** — (no cerrado)

**Notas y acciones requeridas para re-auditar/cerrar:**

1. Resolver P1 técnicos pendientes: broker Windows Session 1 y captura Windows; instalación/operación real del servicio systemd/Windows Service en VMs (empaquetado ya implementado en `2ce3d83`); SQLite local diferida o renegociada con PO; reboot real en VM y Wayland real (captura X11 real, subida/descarga PNG y render en consola ya cubiertos localmente en `2722e8e`).
2. Completar UAT/code review de US-005: rotación/revocación de token implementada y probada en `2722e8e`; confirmar con PO el tratamiento de deuda diferida (SQLite, Wayland/reboot VM).
3. Ejecutar UAT de piloto con 1–2 equipos Windows/Linux (`docs/delivery/uat/sprint-01.md`, 10 casos) y obtener firma PO/cliente.
4. Code review por alguien distinto del implementador o aprobación explícita del sponsor (equipo unipersonal, `docs/delivery/README.md` §7); desplegar en staging y probar migración/rollback.
5. Verificar en revisión independiente la cobertura y CVE (`S1-DEBT-06` cerrado localmente en `4db1fd6`: cobertura `82.9%` ≥ 80% en código nuevo/modificado, `govulncheck` verde); no se declara waiver.
6. Registrar aprobaciones de PO, Tech Lead y QA (y Seguridad/Ops si aplica) y repetir este checklist completo.
7. Evidencia específica a vigilar: Windows Session 0/1, Wayland/headless Linux, firma Ed25519 y ausencia de doble ejecución de comandos/reboot.

> Mientras el estado sea **EN CURSO — NO APROBADO** (o si se evaluara hoy, **RECHAZADO**): no se inicia S2, no se despliega a producción, no se declara release/demo y las historias de S1 permanecen en `En progreso` como máximo. Staging sigue disponible para correcciones y UAT.
