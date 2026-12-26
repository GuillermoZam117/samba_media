# Documentación — Samba Media

Índice de la documentación del proyecto. Los documentos de diseño son previos a la
implementación; el estado real de entrega y evidencia está en `docs/delivery/`.

## Arquitectura y diseño

| Documento | Contenido |
|---|---|
| [PROJECT_ARCHITECTURE.md](PROJECT_ARCHITECTURE.md) | Arquitectura lógica, capas, multi-tenant, consolas y contratos de servicio. |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Vista general de componentes y flujos. |
| [ALGORITHM.md](ALGORITHM.md) | Algoritmos clave (contenido, reproducción, comandos, publicación, optimización, offline). |
| [OS_AGENT_ARCHITECTURE.md](OS_AGENT_ARCHITECTURE.md) | Arquitectura del agente OS, IPC, privilegios y patrones upstream. |
| [OS_SUPPORT.md](OS_SUPPORT.md) | Matriz de sistemas operativos soportados. |
| [OPTIMIZATION_PROFILES.md](OPTIMIZATION_PROFILES.md) | Perfiles de optimización curados y reversibles. |
| [V1_COMMAND_CATALOG_AND_ENROLLMENT.md](V1_COMMAND_CATALOG_AND_ENROLLMENT.md) | Catálogo de comandos v1 y flujo de enrolamiento. |
| [UNATTENDED_BOOTSTRAP_REMOTE_ACCESS.md](UNATTENDED_BOOTSTRAP_REMOTE_ACCESS.md) | Bootstrap desatendido y acceso remoto vía Tailscale. |
| [WINDOWS_SESSION0_SESSION1_CHROME_KIOSK.md](WINDOWS_SESSION0_SESSION1_CHROME_KIOSK.md) | Sesiones Windows 0/1 y kiosco Chrome. |
| [GO_BACKEND_AND_FRONTEND.md](GO_BACKEND_AND_FRONTEND.md) | Estructura del backend Go y frontend. |
| [PM_PLAN.md](PM_PLAN.md) | Plan de producto, sprints y gobernanza. |
| [TECH_LEAD.md](TECH_LEAD.md) | Guía técnica, calidad y operación. |
| [SUMMARY_FOR_DEV.md](SUMMARY_FOR_DEV.md) | Resumen ejecutivo para desarrolladores. |

## Decisiones (ADR) y evaluación de upstreams

| Documento | Contenido |
|---|---|
| [ADR_STACK.md](ADR_STACK.md) | ADR-001 de stack (decisión de implementación Go y ratificación pendiente). |
| [ADR_002_UPSTREAM_BASE.md](ADR_002_UPSTREAM_BASE.md) | ADR-002: núcleo propio con patrones selectivos, no fork. |
| [WRAP_VS_BUILD.md](WRAP_VS_BUILD.md) | Análisis envolver vs construir. |
| [UPSTREAM_SPIKE.md](UPSTREAM_SPIKE.md) | Resultado de spikes de upstreams. |
| [UPSTREAM_CODE_REVIEW.md](UPSTREAM_CODE_REVIEW.md) | Revisión de código y licencias de upstreams. |
| [spikes/](spikes/) | Spikes individuales: ScreenTinker, Tilecast, Vitrail, TomorrowOS, balena-supervisor. |
| [ONE_WEEK_DEMO_PLAN.md](ONE_WEEK_DEMO_PLAN.md) | Plan de demo de una semana. |

## Entrega, calidad y Sprint Gate

| Documento | Contenido |
|---|---|
| [delivery/README.md](delivery/README.md) | Proceso de entrega, artefactos, DoR/DoD, sets de prueba, aprobaciones y waivers. |
| [delivery/SPRINT_GATE_CHECKLIST.md](delivery/SPRINT_GATE_CHECKLIST.md) | Checklist oficial del Sprint Gate. |
| [delivery/backlog.md](delivery/backlog.md) | Backlog completo por sprint (S0–S8) y épicas. |
| [delivery/backlog/](delivery/backlog/) | Backlog fuente en YAML (`epics.yaml`, `sprint-00.yaml` … `sprint-08.yaml`). |
| [delivery/sprints/](delivery/sprints/) | Sprint plans (`sprint-0N.md`) y gates (`sprint-0N-gate.md`). |
| [delivery/user-stories/](delivery/user-stories/) | User stories US-001 … US-038 con AC, tasks, DoR y DoD. |
| [delivery/qa/](delivery/qa/) | Planes y evidencia de pruebas por sprint. |
| [delivery/uat/](delivery/uat/) | Listas de UAT por sprint. |
| [delivery/evidence/](delivery/evidence/) | Evidencia reproducible de ejecución (logs, comandos, cobertura). |
| [delivery/AUDIT_REPORT.md](delivery/AUDIT_REPORT.md) | Auditoría de gates por sprint. |

## Regla de entrega

Ningún sprint se cierra, se acepta ni se pasa al siguiente hasta que el Sprint Gate esté
aprobado por Product Owner, Tech Lead y QA con todos los artefactos y evidencia
registrados. Ver [`../AGENTS.md`](../AGENTS.md).
