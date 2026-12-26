# Auditoría del backlog y de Sprint Gates

- **Fecha:** 2026-12-20
- **Alcance:** los 9 sprints (S0–S8), 36 historias, artefactos de delivery y checklist de Sprint Gate de cada sprint.
- **Regla aplicada:** `AGENTS.md` §1, `docs/delivery/README.md`, `docs/delivery/SPRINT_GATE_CHECKLIST.md`.
- **Naturaleza de esta auditoría:** auditoría documental de solo lectura sobre el estado del repositorio; no sustituye las firmas humanas de PO, Tech Lead, QA ni Seguridad/Ops.

> **Nota de estado vigente (2026-12-23):** esta auditoría refleja la foto histórica del
> 2026-12-20. Desde entonces, **S0 fue aprobado el 2026-12-22** (aprobación explícita del
> sponsor/owner, equipo unipersonal; US-001..US-004 `Done`, ver
> [sprint-00-gate.md](sprints/sprint-00-gate.md)) y **S1 está EN CURSO — NO APROBADO**
> (US-005..US-009 en progreso, 0 `Done`; evidencia local en
> [evidence/sprint-01/RESULTS.md](evidence/sprint-01/RESULTS.md), checklist en
> [sprint-01-gate.md](sprints/sprint-01-gate.md)). **S2–S8 siguen no iniciados** y bloqueados
> hasta aprobar el gate S1. Lo siguiente es histórico y no debe leerse como estado actual.

## 1. Veredicto ejecutivo

**Backlog:** completo y trazable (9 sprints, 36 historias, 10 épicas, 100% de FR/NFR cubiertos, capacidades verificadas, dependencias hacia atrás).

**Sprint Gates:** **9 de 9 RECHAZADOS**. Ningún sprint se aprueba, ninguna historia se marca `Done`, no se declara demo/release y no se inicia ningún sprint posterior.

**Motivos bloqueantes comunes:**
1. No existe código de aplicación, PR, commit ni rama; 0 tasks completadas.
2. DoR no firmada por PO + Tech Lead; faltan datos/entorno de prueba.
3. Set smoke/unit/integration/e2e solo planificado: 0 pruebas ejecutadas y sin evidencia reproducible.
4. DoD no cumplida en ninguna historia; sin code review, staging ni rollback probado.
5. UAT no ejecutada ni firmada por PO/cliente.
6. No hay aprobaciones registradas de PO, Tech Lead, QA (ni Seguridad/Ops cuando aplica).
7. Sin commit/rama de cierre ni entorno staging/piloto; sin plan de release ejecutado.
8. Secuencia: S0 rechazado bloquea S1; S1 rechazado bloquea S2; y así hasta S8.

## 2. Resultado por sprint

| Sprint | Historias | SP / Cap | Backlog y plan | Historias/tasks/DoR/DoD | Pruebas | UAT | Gate | Bloqueo principal |
|---|---|---|---|---|---|---|---|---|
| S0 | 4 | 24/24 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-00-gate.md) | Sin implementación, pruebas, UAT ni firmas |
| S1 | 5 | 32/32 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-01-gate.md) | Gate S0 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S2 | 4 | 28/28 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-02-gate.md) | Gate S1 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S3 | 4 | 28/28 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-03-gate.md) | Gate S2 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S4 | 4 | 28/28 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-04-gate.md) | Gate S3 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S5 | 4 | 28/28 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-05-gate.md) | Gate S4 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S6 | 3 | 22/24 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-06-gate.md) | Gate S5 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S7 | 4 | 28/28 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-07-gate.md) | Gate S6 RECHAZADO + sin implementación/pruebas/UAT/firmas |
| S8 | 4 | 24/24 | Documentado (borrador, sin aprobar) | Documentado (sin firmar/ejecutar) | 0 ejecutadas | No ejecutada | [RECHAZADO](sprints/sprint-08-gate.md) | Gate S7 RECHAZADO + sin implementación/pruebas/UAT/firmas |

## 3. Validaciones del backlog realizadas

- 9 archivos YAML `sprint-00.yaml` … `sprint-08.yaml` parsean sin errores.
- IDs de historia únicos y secuenciales: US-001 … US-036 (36 historias).
- Épicas E1–E10 definidas y todas referenciadas por al menos una historia.
- Capacidad: SP comprometidos ≤ capacidad en cada sprint (S6 con buffer de 2 SP; resto exacto).
- Dependencias: todas las historias referencian IDs existentes y solo dependen de historias anteriores (sin ciclos ni dependencias hacia adelante).
- Cada historia tiene persona/necesidad/valor, AC en Dado/Cuando/Entonces, alcance/fuera de alcance, NFRs, dependencias, diseño/contrato, impacto en datos/rollback, tasks con responsable/estimación/estado, tareas de prueba, casos de UAT, checklist DoR y checklist DoD.
- Cobertura: FR-01…FR-13 y NFR-01…NFR-08 referenciados en historias (ver matriz en [backlog.md](backlog.md#5-cobertura-de-requisitos)).
- Enlaces internos de la documentación de delivery verificados (0 enlaces rotos).
- `references/` no fue modificado; no se copió código upstream.

## 4. Hallazgos por sprint

### S0 — Fundación, contratos y CI
- **Gate:** [S0 gate](sprints/sprint-00-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-00.md), [QA](qa/sprint-00/README.md), [UAT](uat/sprint-00.md).
- **Foco de evidencia requerida:** Verificar que CI bloquee de verdad merges con tests rojos y que RLS aísle tenants en PostgreSQL real.

### S1 — Enrolamiento, agente mínimo y comandos firmados
- **Gate:** [S1 gate](sprints/sprint-01-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-01.md), [QA](qa/sprint-01/README.md), [UAT](uat/sprint-01.md).
- **Secuencia:** bloqueado por gate S0 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar Session 0/1 en Windows, Wayland/headless en Linux, firma Ed25519 y ausencia de doble ejecución de comandos/reboot.

### S2 — Consolas multi-tenant, auditoría y bootstrap remoto
- **Gate:** [S2 gate](sprints/sprint-02-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-02.md), [QA](qa/sprint-02/README.md), [UAT](uat/sprint-02.md).
- **Secuencia:** bloqueado por gate S1 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar aislamiento cross-tenant con pruebas negativas, acciones masivas sin duplicados y acceso remoto solo por Tailscale.

### S3 — Contenido, perfiles y publicación con version gating
- **Gate:** [S3 gate](sprints/sprint-03-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-03.md), [QA](qa/sprint-03/README.md), [UAT](uat/sprint-03.md).
- **Secuencia:** bloqueado por gate S2 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar version gating antes de encolar/publicar, resolución determinista de perfiles y rollback de contenido.

### S4 — Player web kiosco, offline y operación de reproducción
- **Gate:** [S4 gate](sprints/sprint-04-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-04.md), [QA](qa/sprint-04/README.md), [UAT](uat/sprint-04.md).
- **Secuencia:** bloqueado por gate S3 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar offline real en 2–3 equipos, activación atómica de caché, proof-of-play y rollback automático de contenido.

### S5 — Agente robusto: target-state, locks y self-update A/B
- **Gate:** [S5 gate](sprints/sprint-05-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-05.md), [QA](qa/sprint-05/README.md), [UAT](uat/sprint-05.md).
- **Secuencia:** bloqueado por gate S4 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar 304/423, cancelación de apply, self-update A/B con rollback, boot loop→safe_mode y API local sin exposición LAN.

### S6 — Kiosco satélite SambaPOS: despliegue, diagnóstico y rollback
- **Gate:** [S6 gate](sprints/sprint-06-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-06.md), [QA](qa/sprint-06/README.md), [UAT](uat/sprint-06.md).
- **Secuencia:** bloqueado por gate S5 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar despliegue/configuración SambaPOS sin duplicar tickets, diagnóstico de solo lectura y rollback verificado.

### S7 — Optimización, Shopify y operación
- **Gate:** [S7 gate](sprints/sprint-07-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-07.md), [QA](qa/sprint-07/README.md), [UAT](uat/sprint-07.md).
- **Secuencia:** bloqueado por gate S6 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar dry-run/aprobación/rollback de optimización, overrides intactos en Shopify y restore real con RLS.

### S8 — Seguridad, escala, handover y release
- **Gate:** [S8 gate](sprints/sprint-08-gate.md) → **RECHAZADO**.
- **Artefactos:** [plan](sprints/sprint-08.md), [QA](qa/sprint-08/README.md), [UAT](uat/sprint-08.md).
- **Secuencia:** bloqueado por gate S7 RECHAZADO; no iniciar.
- **Foco de evidencia requerida:** Verificar que no se libera nada sin gates previos aprobados, sin hallazgos P0/P1 de seguridad y con rollback ensayado.

## 5. Plan de corrección para aprobar los gates (en orden)

No se puede saltar sprints ni compensar con trabajo del siguiente. Para cada sprint, en secuencia:

1. **S0:** implementar monorepo/CI/harness, migraciones PostgreSQL con RLS, auth/RBAC y validación/contract tests OpenAPI; firmar DoR; ejecutar smoke/unit/integration/e2e; desplegar en staging; UAT de PO/Tech Lead; registrar aprobaciones y repetir checklist del gate.
2. **S1:** solo tras S0 APROBADO; implementar enrolamiento, agente Go, comandos firmados, screenshot/reboot y panel; evidenciar Windows/Linux; UAT del piloto; gate.
3. **S2:** solo tras S1 APROBADO; consolas central/cliente, grupos/acciones masivas, auditoría/reportes y bootstrapper; pruebas negativas cross-tenant; UAT; gate.
4. **S3:** solo tras S2 APROBADO; perfiles, media/manifiesto, publicación/rollout/rollback con version gating y panel de contenido; UAT; gate.
5. **S4:** solo tras S3 APROBADO; player kiosco, offline, telemetría/proof-of-play, slots/rollback y piloto 2–3 equipos; UAT; gate.
6. **S5:** solo tras S4 APROBADO; target-state/reconciliación, self-update A/B/safe_mode, locks 423/API local/SQLite y caos; UAT; gate.
7. **S6:** solo tras S5 APROBADO; kiosco SambaPOS (despliegue/config, salud/diagnóstico/rollback, panel); UAT; gate.
8. **S7:** solo tras S6 APROBADO; optimización reversible, Shopify con overrides, observabilidad/alertas y backup/restore; UAT; gate.
9. **S8:** solo tras S7 APROBADO; hardening/pentest, carga/escala, documentación/handover y release con verificación post-release; UAT final; gate.

## 6. Waivers

No se registra ningún waiver. No proceden para P0/P1, smoke ausente/rojo, fallos de seguridad, pérdida/corrupción de datos, AC incumplidos ni UAT sin firma. Tampoco se admite "aprobado con pruebas pendientes".

## 7. Conclusión

El backlog está completo, priorizado, trazable y auditado por sprint. Los 9 Sprint Gates quedan **RECHAZADOS** por falta de implementación, evidencia de pruebas, UAT y firmas; todas las historias permanecen en `Backlog` (ninguna `Done`). El siguiente paso permitido es ejecutar y evidenciar **S0** hasta aprobar su gate; no iniciar S1.
