# Backlog priorizado y refinado — Samba Media

- **Última actualización:** 2026-12-26 (cierre S1 con replanificación de alcance aprobada; US-037/US-038 en S8)
- **Fuente de verdad:** `docs/delivery/backlog/sprint-*.yaml` + este documento + historias en `docs/delivery/user-stories/`.
- **Estado del backlog:** completo (9 sprints, 38 historias, 10 épicas) — **S0 y S1 cerrados con gate APROBADO; S2 habilitado para planificación (no iniciado); S3–S8 no iniciados**.
- **Priorización:** todo el alcance MVP está priorizado `P0`; el orden de ejecución lo fijan los sprints y las dependencias. Cualquier trabajo nuevo entra por refinamiento con PO.
- **Regla de secuencia:** un sprint no inicia hasta que el gate del anterior esté APROBADO por PO, Tech Lead y QA (`AGENTS.md`).
- **Auditoría por sprint:** [AUDIT_REPORT.md](AUDIT_REPORT.md).

## 1. Épicas

| Épica | Nombre | Historias |
|---|---|---|
| E1 | Fundación, contratos y seguridad base | [US-001](user-stories/US-001.md), [US-002](user-stories/US-002.md), [US-003](user-stories/US-003.md), [US-004](user-stories/US-004.md) |
| E2 | Enrolamiento e identidad de dispositivos | [US-005](user-stories/US-005.md) |
| E3 | Agente OS multiplataforma | [US-006](user-stories/US-006.md), [US-008](user-stories/US-008.md), [US-013](user-stories/US-013.md), [US-037](user-stories/US-037.md) |
| E4 | Comandos firmados, outbox y auditoría | [US-007](user-stories/US-007.md), [US-012](user-stories/US-012.md) |
| E5 | Consolas multi-tenant (central y cliente) | [US-009](user-stories/US-009.md), [US-010](user-stories/US-010.md), [US-011](user-stories/US-011.md), [US-017](user-stories/US-017.md), [US-038](user-stories/US-038.md) |
| E6 | Contenido, perfiles y publicación | [US-014](user-stories/US-014.md), [US-015](user-stories/US-015.md), [US-016](user-stories/US-016.md) |
| E7 | Player web kiosco y offline | [US-018](user-stories/US-018.md), [US-019](user-stories/US-019.md), [US-020](user-stories/US-020.md), [US-021](user-stories/US-021.md) |
| E8 | Agente robusto: target-state, locks y self-update | [US-022](user-stories/US-022.md), [US-023](user-stories/US-023.md), [US-024](user-stories/US-024.md), [US-025](user-stories/US-025.md) |
| E9 | Kiosco SambaPOS | [US-026](user-stories/US-026.md), [US-027](user-stories/US-027.md), [US-028](user-stories/US-028.md) |
| E10 | Optimización, Shopify y operación | [US-029](user-stories/US-029.md), [US-030](user-stories/US-030.md), [US-031](user-stories/US-031.md), [US-032](user-stories/US-032.md), [US-033](user-stories/US-033.md), [US-034](user-stories/US-034.md), [US-035](user-stories/US-035.md), [US-036](user-stories/US-036.md) |

## 2. Resumen por sprint

| Sprint | Nombre | Calendario | Capacidad | Comprometido | Buffer | Historias | Estado | Gate |
|---|---|---|---|---|---|---|---|---|
| [S0](sprints/sprint-00.md) | Fundación, contratos y CI | Semana 1 (5 días hábiles) | 24 SP | 24 SP | 0 SP | 4 | Cerrado | [APROBADO](sprints/sprint-00-gate.md) |
| [S1](sprints/sprint-01.md) | Enrolamiento, agente mínimo y comandos firmados | Semanas 2–3 (10 días hábiles) | 32 SP | 32 SP | 0 SP | 5 | Cerrado (alcance revisado 2026-12-26) | [APROBADO](sprints/sprint-01-gate.md) |
| [S2](sprints/sprint-02.md) | Consolas multi-tenant, auditoría y bootstrap remoto | Semanas 4–5 (10 días hábiles) | 28 SP | 28 SP | 0 SP | 4 | No iniciado (habilitado para planificación) | [RECHAZADO](sprints/sprint-02-gate.md) |
| [S3](sprints/sprint-03.md) | Contenido, perfiles y publicación con version gating | Semanas 6–7 (10 días hábiles) | 28 SP | 28 SP | 0 SP | 4 | No iniciado | [RECHAZADO](sprints/sprint-03-gate.md) |
| [S4](sprints/sprint-04.md) | Player web kiosco, offline y operación de reproducción | Semanas 8–9 (10 días hábiles) | 28 SP | 28 SP | 0 SP | 4 | No iniciado | [RECHAZADO](sprints/sprint-04-gate.md) |
| [S5](sprints/sprint-05.md) | Agente robusto: target-state, locks y self-update A/B | Semanas 10–11 (10 días hábiles) | 28 SP | 28 SP | 0 SP | 4 | No iniciado | [RECHAZADO](sprints/sprint-05-gate.md) |
| [S6](sprints/sprint-06.md) | Kiosco satélite SambaPOS: despliegue, diagnóstico y rollback | Semanas 12–13 (10 días hábiles) | 24 SP | 22 SP | 2 SP | 3 | No iniciado | [RECHAZADO](sprints/sprint-06-gate.md) |
| [S7](sprints/sprint-07.md) | Optimización, Shopify y operación | Semanas 14–15 (10 días hábiles) | 28 SP | 28 SP | 0 SP | 4 | No iniciado | [RECHAZADO](sprints/sprint-07-gate.md) |
| [S8](sprints/sprint-08.md) | Seguridad, escala, handover y release | Semanas 16–18 (15 días hábiles; replanificado 2026-12-26) | 38 SP | 38 SP | 0 SP | 6 | No iniciado | [RECHAZADO](sprints/sprint-08-gate.md) |

**Total:** 9 sprints, 38 historias, 256 SP comprometidos sobre 258 SP de capacidad (buffer total 2 SP).

## 3. Historias

| Historia | Sprint | Épica | Título | Prioridad | SP | Dependencias | Requisitos | Estado |
|---|---|---|---|---|---|---|---|---|
| [US-001](user-stories/US-001.md) | [S0](sprints/sprint-00.md) | E1 | Monorepo, CI y harness de pruebas | P0 | 5 | Ninguna | NFR-03, NFR-05 | Done |
| [US-002](user-stories/US-002.md) | [S0](sprints/sprint-00.md) | E1 | Esquema PostgreSQL base, RLS multi-tenant y migraciones | P0 | 8 | US-001 | FR-01, FR-02, NFR-01, NFR-04 | Done |
| [US-003](user-stories/US-003.md) | [S0](sprints/sprint-00.md) | E1 | Autenticación, sesiones y RBAC con memberships | P0 | 5 | US-002 | FR-01, NFR-01 | Done |
| [US-004](user-stories/US-004.md) | [S0](sprints/sprint-00.md) | E1 | Contratos OpenAPI v1, validación y contract tests | P0 | 6 | US-001 | NFR-01, NFR-05 | Done |
| [US-005](user-stories/US-005.md) | [S1](sprints/sprint-01.md) | E2 | Enrolamiento one-time y tokens de dispositivo | P0 | 5 | US-002, US-003, US-004 | FR-01, FR-09, NFR-01 | Done |
| [US-006](user-stories/US-006.md) | [S1](sprints/sprint-01.md) | E3 | Agente Go base multiplataforma con heartbeat y journal | P0 | 8 | US-004, US-005 | FR-07, FR-09, NFR-02, NFR-03, NFR-06 | Done |
| [US-007](user-stories/US-007.md) | [S1](sprints/sprint-01.md) | E4 | Comandos firmados, outbox idempotente y auditoría | P0 | 8 | US-002, US-004, US-006 | FR-08, FR-13, NFR-01 | Done |
| [US-008](user-stories/US-008.md) | [S1](sprints/sprint-01.md) | E3 | Ejecución screenshot y reboot con adaptadores por SO (base local) | P0 | 6 | US-006, US-007 | FR-08, FR-09, NFR-06, NFR-08 | Done |
| [US-009](user-stories/US-009.md) | [S1](sprints/sprint-01.md) | E5 | Panel de dispositivos, estados y consola de operación | P0 | 5 | US-003, US-005, US-006, US-008 | FR-02, FR-07, FR-09, NFR-03, NFR-08 | Done |
| [US-010](user-stories/US-010.md) | [S2](sprints/sprint-02.md) | E5 | Consola central de plataforma y cambio de contexto auditado | P0 | 6 | US-003, US-009 | FR-01, FR-02, NFR-04, NFR-08 | Backlog |
| [US-011](user-stories/US-011.md) | [S2](sprints/sprint-02.md) | E5 | Consola por cliente con gestión de usuarios y control directo | P0 | 8 | US-002, US-003, US-010 | FR-01, FR-02, NFR-01, NFR-08 | Backlog |
| [US-012](user-stories/US-012.md) | [S2](sprints/sprint-02.md) | E4 | Grupos, tags, acciones masivas, auditoría y reportes base | P0 | 8 | US-007, US-010, US-011 | FR-08, FR-12, FR-13, NFR-03, NFR-04 | Backlog |
| [US-013](user-stories/US-013.md) | [S2](sprints/sprint-02.md) | E3 | Bootstrapper desatendido y verificación de acceso remoto | P0 | 6 | US-006, US-009 | FR-09, NFR-01, NFR-06 | Backlog |
| [US-014](user-stories/US-014.md) | [S3](sprints/sprint-03.md) | E6 | Perfiles de contenido con herencia, overrides y resolución efectiva | P0 | 6 | US-002, US-003 | FR-03, NFR-04, NFR-05 | Backlog |
| [US-015](user-stories/US-015.md) | [S3](sprints/sprint-03.md) | E6 | Media, versiones de contenido y manifiesto firmado | P0 | 8 | US-014, US-004 | FR-04, FR-05, NFR-01, NFR-03 | Backlog |
| [US-016](user-stories/US-016.md) | [S3](sprints/sprint-03.md) | E6 | Publicación, rollout por grupos, rollback y version gating | P0 | 8 | US-009, US-015 | FR-05, FR-09, NFR-02, NFR-06 | Backlog |
| [US-017](user-stories/US-017.md) | [S3](sprints/sprint-03.md) | E5 | Panel de contenido: perfiles, media, preview y publicación | P0 | 6 | US-011, US-014, US-015, US-016 | FR-04, FR-05, NFR-08 | Backlog |
| [US-018](user-stories/US-018.md) | [S4](sprints/sprint-04.md) | E7 | Player web kiosco: modos URL, slides y mixto con caché atómica | P0 | 8 | US-015, US-016, US-017 | FR-06, NFR-02, NFR-06, NFR-08 | Backlog |
| [US-019](user-stories/US-019.md) | [S4](sprints/sprint-04.md) | E7 | Telemetría de reproducción, proof-of-play y comandos de player | P0 | 7 | US-007, US-018 | FR-06, FR-07, FR-12, NFR-05 | Backlog |
| [US-020](user-stories/US-020.md) | [S4](sprints/sprint-04.md) | E7 | Slots active/previous, healthcheck y rollback automático de contenido | P0 | 7 | US-018, US-019 | FR-06, NFR-02, NFR-06 | Backlog |
| [US-021](user-stories/US-021.md) | [S4](sprints/sprint-04.md) | E7 | Piloto de player en 2–3 equipos con offline, reconexión y rollback | P0 | 6 | US-016, US-019, US-020 | FR-05, FR-06, NFR-02, NFR-06 | Backlog |
| [US-022](user-stories/US-022.md) | [S5](sprints/sprint-05.md) | E8 | Target-state firmado, reconciliación por diff y reporte por diff | P0 | 8 | US-006, US-007, US-018 | FR-09, FR-13, NFR-01, NFR-02 | Backlog |
| [US-023](user-stories/US-023.md) | [S5](sprints/sprint-05.md) | E8 | Self-update A/B del agente y player con anti-downgrade y safe_mode | P0 | 8 | US-020, US-022 | FR-09, NFR-01, NFR-02, NFR-06 | Backlog |
| [US-024](user-stories/US-024.md) | [S5](sprints/sprint-05.md) | E8 | Update locks 423, API local autenticada y persistencia SQLite | P0 | 6 | US-008, US-022 | FR-08, FR-09, NFR-01, NFR-02 | Backlog |
| [US-025](user-stories/US-025.md) | [S5](sprints/sprint-05.md) | E8 | Pruebas de caos, migración y hardening del agente | P0 | 6 | US-022, US-023, US-024 | FR-09, NFR-01, NFR-02, NFR-05 | Backlog |
| [US-026](user-stories/US-026.md) | [S6](sprints/sprint-06.md) | E9 | Despliegue y configuración del kiosco satélite SambaPOS | P0 | 8 | US-007, US-022 | FR-10, NFR-01, NFR-06 | Backlog |
| [US-027](user-stories/US-027.md) | [S6](sprints/sprint-06.md) | E9 | Salud, diagnóstico de impresión/ticket y rollback del kiosco | P0 | 8 | US-026 | FR-10, FR-12, NFR-02 | Backlog |
| [US-028](user-stories/US-028.md) | [S6](sprints/sprint-06.md) | E9 | Panel de kiosco SambaPOS y runbook de operación | P0 | 6 | US-011, US-026, US-027 | FR-10, FR-12, NFR-08 | Backlog |
| [US-029](user-stories/US-029.md) | [S7](sprints/sprint-07.md) | E10 | Perfiles de optimización con dry-run, aprobación, verificación y rollback | P0 | 8 | US-007, US-011, US-024 | FR-09, NFR-01, NFR-02, NFR-08 | Backlog |
| [US-030](user-stories/US-030.md) | [S7](sprints/sprint-07.md) | E10 | Sincronización opcional con Shopify, mapeo y respeto a overrides | P0 | 8 | US-014, US-015, US-016 | FR-11, FR-13, NFR-02, NFR-05 | Backlog |
| [US-031](user-stories/US-031.md) | [S7](sprints/sprint-07.md) | E10 | Observabilidad, alertas, reportes y auditoría operativa | P0 | 6 | US-009, US-012, US-019, US-027 | FR-12, FR-13, NFR-03, NFR-05 | Backlog |
| [US-032](user-stories/US-032.md) | [S7](sprints/sprint-07.md) | E10 | Respaldo, restore, retención y runbook de recuperación | P0 | 6 | US-002, US-015 | NFR-02, NFR-05, NFR-07 | Backlog |
| [US-033](user-stories/US-033.md) | [S8](sprints/sprint-08.md) | E10 | Hardening de seguridad, revisión de dependencias y pentest interno | P0 | 6 | US-003, US-007, US-024, US-030 | NFR-01, NFR-05 | Backlog |
| [US-034](user-stories/US-034.md) | [S8](sprints/sprint-08.md) | E10 | Pruebas de carga, escala multi-sitio y presupuesto de rendimiento | P0 | 6 | US-009, US-019, US-031 | NFR-03, NFR-04, NFR-05 | Backlog |
| [US-035](user-stories/US-035.md) | [S8](sprints/sprint-08.md) | E10 | Documentación operativa, capacitación y handover | P0 | 4 | US-028, US-031, US-032 | NFR-05, NFR-08 | Backlog |
| [US-036](user-stories/US-036.md) | [S8](sprints/sprint-08.md) | E10 | Release candidate, despliegue a producción y verificación post-release | P0 | 8 | US-033, US-034, US-035, US-037, US-038 | NFR-01, NFR-02, NFR-03, NFR-05, NFR-07 | Backlog |
| [US-037](user-stories/US-037.md) | [S8](sprints/sprint-08.md) | E3 | Matriz OS real: Windows Session 1, Wayland, reboot y servicio en VM | P0 | 8 | US-006, US-008, US-024 | FR-07, FR-08, FR-09, NFR-02, NFR-06 | Backlog |
| [US-038](user-stories/US-038.md) | [S8](sprints/sprint-08.md) | E5 | Piloto real 1–2 equipos y UAT de campo | P0 | 6 | US-005, US-009, US-037 | FR-02, FR-07, FR-09, NFR-03, NFR-08 | Backlog |

## 4. Dependencias y secuencia

- Secuencia de sprints: S0 → S1 → S2 → S3 → S4 → S5 → S6 → S7 → S8; cada uno depende del gate aprobado del anterior.
- **S0** (Fundación, contratos y CI): depende de Ninguna — gate **APROBADO** 2026-12-22.
- **S1** (Enrolamiento, agente mínimo y comandos firmados): depende de S0 — gate **APROBADO** 2026-12-26 (alcance revisado local/demo; ver [cambio de alcance](sprints/sprint-01-scope-change.md)).
- **S2** (Consolas multi-tenant, auditoría y bootstrap remoto): depende de S1 — habilitado para planificación, **no iniciado**.
- **S3** (Contenido, perfiles y publicación con version gating): depende de S0, S1, S2 — no iniciado.
- **S4** (Player web kiosco, offline y operación de reproducción): depende de S3 — no iniciado.
- **S5** (Agente robusto: target-state, locks y self-update A/B): depende de S4 — no iniciado.
- **S6** (Kiosco satélite SambaPOS: despliegue, diagnóstico y rollback): depende de S5 — no iniciado.
- **S7** (Optimización, Shopify y operación): depende de S6 — no iniciado.
- **S8** (Seguridad, escala, handover y release): depende de S7 — no iniciado.
- Las dependencias entre historias son hacia atrás (verificado: ninguna historia depende de una posterior).
- **Dependencias diferidas desde S1 (2026-12-26, no waiver):** matriz OS real en VMs (Windows Session 1/broker con IPC, captura Windows real, Wayland real, instalación/operación del servicio y reboot real) → US-037 (S8); piloto real 1–2 equipos y UAT de campo → US-038 (S8). SQLite local del agente permanece en US-024 (S5). US-036 (release) depende de US-037 y US-038.
- Dependencias externas/operativas: VMs Windows/Linux y 1–2 equipos reales con acceso vía Tailscale (US-037/US-038), credenciales SambaPOS y Shopify sandbox, DNS/TLS y entorno staging; todas pendientes de confirmación por el owner.

## 5. Cobertura de requisitos

### Funcionales

| Requisito | Descripción | Historias |
|---|---|---|
| FR-01 | multi-tenancy con aislación de datos y permisos | [US-002](user-stories/US-002.md), [US-003](user-stories/US-003.md), [US-005](user-stories/US-005.md), [US-010](user-stories/US-010.md), [US-011](user-stories/US-011.md) |
| FR-02 | CRUD de clientes, proyectos, sitios, dispositivos y pantallas | [US-002](user-stories/US-002.md), [US-009](user-stories/US-009.md), [US-010](user-stories/US-010.md), [US-011](user-stories/US-011.md), [US-038](user-stories/US-038.md) |
| FR-03 | perfiles de contenido con herencia y overrides | [US-014](user-stories/US-014.md) |
| FR-04 | editor/importación de contenido y versionado | [US-015](user-stories/US-015.md), [US-017](user-stories/US-017.md) |
| FR-05 | publicación, vista previa, rollout escalonado y rollback | [US-015](user-stories/US-015.md), [US-016](user-stories/US-016.md), [US-017](user-stories/US-017.md), [US-021](user-stories/US-021.md) |
| FR-06 | player que consume el perfil resuelto y reproduce en kiosco con caché/fallback | [US-018](user-stories/US-018.md), [US-019](user-stories/US-019.md), [US-020](user-stories/US-020.md), [US-021](user-stories/US-021.md) |
| FR-07 | heartbeat y estados online/stale/offline | [US-006](user-stories/US-006.md), [US-009](user-stories/US-009.md), [US-019](user-stories/US-019.md), [US-037](user-stories/US-037.md), [US-038](user-stories/US-038.md) |
| FR-08 | comandos remotos con aprobación/política, firma, idempotencia y auditoría | [US-007](user-stories/US-007.md), [US-008](user-stories/US-008.md), [US-012](user-stories/US-012.md), [US-024](user-stories/US-024.md), [US-037](user-stories/US-037.md) |
| FR-09 | agente OS para Windows/Ubuntu con heartbeat, métricas y comandos permitidos | [US-005](user-stories/US-005.md), [US-006](user-stories/US-006.md), [US-008](user-stories/US-008.md), [US-009](user-stories/US-009.md), [US-013](user-stories/US-013.md), [US-016](user-stories/US-016.md), [US-022](user-stories/US-022.md), [US-023](user-stories/US-023.md), [US-024](user-stories/US-024.md), [US-025](user-stories/US-025.md), [US-029](user-stories/US-029.md), [US-037](user-stories/US-037.md), [US-038](user-stories/US-038.md) |
| FR-10 | despliegue/configuración/estado/diagnóstico del kiosco SambaPOS | [US-026](user-stories/US-026.md), [US-027](user-stories/US-027.md), [US-028](user-stories/US-028.md) |
| FR-11 | sincronización opcional con Shopify y publicación selectiva | [US-030](user-stories/US-030.md) |
| FR-12 | reportes básicos (estado, publicaciones, comandos, sincronización) | [US-012](user-stories/US-012.md), [US-019](user-stories/US-019.md), [US-027](user-stories/US-027.md), [US-028](user-stories/US-028.md), [US-031](user-stories/US-031.md) |
| FR-13 | auditoría de acciones y cambios | [US-007](user-stories/US-007.md), [US-012](user-stories/US-012.md), [US-022](user-stories/US-022.md), [US-030](user-stories/US-030.md), [US-031](user-stories/US-031.md) |

### No funcionales

| Requisito | Descripción | Historias |
|---|---|---|
| NFR-01 | seguridad (TLS, MFA, RBAC, tokens, comandos firmados, secretos) | [US-002](user-stories/US-002.md), [US-003](user-stories/US-003.md), [US-004](user-stories/US-004.md), [US-005](user-stories/US-005.md), [US-007](user-stories/US-007.md), [US-011](user-stories/US-011.md), [US-013](user-stories/US-013.md), [US-015](user-stories/US-015.md), [US-022](user-stories/US-022.md), [US-023](user-stories/US-023.md), [US-024](user-stories/US-024.md), [US-025](user-stories/US-025.md), [US-026](user-stories/US-026.md), [US-029](user-stories/US-029.md), [US-033](user-stories/US-033.md), [US-036](user-stories/US-036.md) |
| NFR-02 | disponibilidad y tolerancia a fallos; fallback offline | [US-006](user-stories/US-006.md), [US-016](user-stories/US-016.md), [US-018](user-stories/US-018.md), [US-020](user-stories/US-020.md), [US-021](user-stories/US-021.md), [US-022](user-stories/US-022.md), [US-023](user-stories/US-023.md), [US-024](user-stories/US-024.md), [US-025](user-stories/US-025.md), [US-027](user-stories/US-027.md), [US-029](user-stories/US-029.md), [US-030](user-stories/US-030.md), [US-032](user-stories/US-032.md), [US-036](user-stories/US-036.md), [US-037](user-stories/US-037.md) |
| NFR-03 | rendimiento adecuado en contenido y heartbeat | [US-001](user-stories/US-001.md), [US-006](user-stories/US-006.md), [US-009](user-stories/US-009.md), [US-012](user-stories/US-012.md), [US-015](user-stories/US-015.md), [US-031](user-stories/US-031.md), [US-034](user-stories/US-034.md), [US-036](user-stories/US-036.md), [US-038](user-stories/US-038.md) |
| NFR-04 | escalabilidad multi-cliente/pantalla/dispositivo | [US-002](user-stories/US-002.md), [US-010](user-stories/US-010.md), [US-012](user-stories/US-012.md), [US-014](user-stories/US-014.md), [US-034](user-stories/US-034.md) |
| NFR-05 | mantenibilidad y observabilidad | [US-001](user-stories/US-001.md), [US-004](user-stories/US-004.md), [US-014](user-stories/US-014.md), [US-019](user-stories/US-019.md), [US-025](user-stories/US-025.md), [US-030](user-stories/US-030.md), [US-031](user-stories/US-031.md), [US-032](user-stories/US-032.md), [US-033](user-stories/US-033.md), [US-034](user-stories/US-034.md), [US-035](user-stories/US-035.md), [US-036](user-stories/US-036.md) |
| NFR-06 | compatibilidad Windows/Ubuntu y navegadores kiosco | [US-006](user-stories/US-006.md), [US-008](user-stories/US-008.md), [US-013](user-stories/US-013.md), [US-016](user-stories/US-016.md), [US-018](user-stories/US-018.md), [US-020](user-stories/US-020.md), [US-021](user-stories/US-021.md), [US-023](user-stories/US-023.md), [US-026](user-stories/US-026.md), [US-037](user-stories/US-037.md) |
| NFR-07 | respaldo/restore de base de datos y contenido | [US-032](user-stories/US-032.md), [US-036](user-stories/US-036.md) |
| NFR-08 | usabilidad para operadores no técnicos | [US-008](user-stories/US-008.md), [US-009](user-stories/US-009.md), [US-010](user-stories/US-010.md), [US-011](user-stories/US-011.md), [US-017](user-stories/US-017.md), [US-018](user-stories/US-018.md), [US-028](user-stories/US-028.md), [US-029](user-stories/US-029.md), [US-035](user-stories/US-035.md), [US-038](user-stories/US-038.md) |

## 6. Estado de ejecución y auditoría

- **S0 (cerrado):** gate **APROBADO** el 2026-12-22 (aprobación explícita del sponsor/owner, equipo unipersonal; ver [sprint-00-gate.md](sprints/sprint-00-gate.md)); US-001..US-004 `Done`.
- **S1 (cerrado):** gate **APROBADO** el 2026-12-26 tras replanificación de alcance aprobada por el PO/sponsor ([sprint-01-scope-change.md](sprints/sprint-01-scope-change.md), no waiver). US-005..US-009 `Done` en el alcance revisado local/demo; UAT local 10/10 PASS firmada. Lo dependiente de VMs/OS real/piloto quedó como US-037/US-038 (S8), con AC y UAT propias que bloquean el release (US-036).
- **S2 (habilitado, no iniciado):** gate S1 APROBADO; S2 puede planificarse formalmente, pero al 2026-12-26 **no ha iniciado** y sus historias siguen en `Backlog`.
- **S3–S8:** planificados, **no iniciados**; dependen de los gates previos. S8 fue replanificado el 2026-12-26 a 38 SP / 15 días hábiles (Semanas 16–18) con 6 historias (US-033..US-038). Sus gates conservan la auditoría histórica 2026-12-20 (RECHAZADO por ausencia de implementación y bloqueo de secuencia).
- **Gates aprobados:** 2 de 9 (S0, S1). **S2:** habilitado/no iniciado; **S3–S8:** no iniciados/rechazados en auditoría histórica.
- **Pruebas S1 ejecutadas (local, 2026-12-26, commits de código `2722e8e` + `2ce3d83`; tests/cobertura `4db1fd6`):** `gofmt`/`go vet` OK; OpenAPI 35 paths/60 schemas sin cambios incompatibles; unit `17` paquetes `ok`; integration/contract contra PostgreSQL real `17` paquetes `ok`; smoke `28/28`; E2E S0 `12/12`; E2E S1 `78/78` (incluye captura X11 real Xvfb+ffmpeg y subida/descarga PNG); UI smoke `38/38` (incluye render de captura); tests de reboot/reconciliación 5/5; builds Linux/Windows del agente OK; `systemd-analyze verify` y sintaxis de scripts Linux/Windows OK; `govulncheck` sin vulnerabilidades; cobertura 39.1% global / 82.9% en código nuevo/modificado no generado (umbral ≥80% cumplido). Evidencia en [evidence/sprint-01/RESULTS.md](evidence/sprint-01/RESULTS.md); detalle en [qa/sprint-01/README.md](qa/sprint-01/README.md).
- **UAT:** S0 8/8 aprobada y firmada por el sponsor ([uat/sprint-00.md](uat/sprint-00.md)); S1 **10/10 PASS local dev/demo, aprobada y firmada** por el sponsor el 2026-12-26 ([uat/sprint-01.md](uat/sprint-01.md)); UAT de campo con 1–2 equipos reales queda en US-038 (S8).
- **Pendientes/diferidos (fuera del alcance revisado de S1):** US-037 (S8, 8 SP) matriz OS real — broker Windows Session 1, captura Windows/Wayland real, instalación/operación del servicio en VM y reboot real con offline→online; US-038 (S8, 6 SP) piloto real 1–2 equipos y UAT de campo firmada; US-024 (S5) SQLite local del agente; US-036 (S8) release candidate, staging/producción y rollback operativo (depende de US-037/US-038). No quedan P0/P1 abiertos en el alcance revisado de S1.
- **Waivers:** ninguno; no proceden para ítems críticos. El traslado de la matriz OS real y el piloto a S8 es un cambio de alcance aprobado con historias P0 de seguimiento, no un waiver.
- **Nota histórica:** [AUDIT_REPORT.md](AUDIT_REPORT.md) refleja la auditoría del 2026-12-20; el estado vigente está en cada checklist de gate y en este resumen.
