# Sprint S3 — Contenido, perfiles y publicación con version gating

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-03-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S3
- **Calendario:** Semanas 6–7 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 28 SP
- **Comprometido:** 28 SP
- **Buffer:** 0 SP
- **Dependencias:** S0, S1
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-03.yaml) · [Set de pruebas](../qa/sprint-03/README.md) · [UAT](../uat/sprint-03.md) · [Gate](sprint-03-gate.md)

## 2. Objetivo

Modelar perfiles de contenido con herencia/overrides, media y versiones firmadas, y habilitar publicación/rollout/rollback con gate de versión mínima.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-014](../user-stories/US-014.md) | Perfiles de contenido con herencia, overrides y resolución efectiva | E6 | P0 | 6 | US-002, US-003 | Backlog |
| [US-015](../user-stories/US-015.md) | Media, versiones de contenido y manifiesto firmado | E6 | P0 | 8 | US-014, US-004 | Backlog |
| [US-016](../user-stories/US-016.md) | Publicación, rollout por grupos, rollback y version gating | E6 | P0 | 8 | US-009, US-015 | Backlog |
| [US-017](../user-stories/US-017.md) | Panel de contenido: perfiles, media, preview y publicación | E5 | P0 | 6 | US-011, US-014, US-015, US-016 | Backlog |

**Total:** 28 SP de 28 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 6–7 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 28 SP; comprometido 28 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S0, S1.
- US-014: US-002, US-003.
- US-015: US-014, US-004.
- US-016: US-009, US-015.
- US-017: US-011, US-014, US-015, US-016.

## 7. Riesgos y mitigaciones

- La resolución de overrides puede volverse ambigua; documentar reglas de merge y cubrirlas con tests.
- El gate de versión debe evaluarse antes de encolar/publicar, no solo en el agente.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Unit de merge de perfiles y comparación de versiones; integration de storage/manifiesto/publicación; e2e de crear contenido→publicar→rollback; contract tests del manifiesto.
- Plan detallado y estado de ejecución: [qa/sprint-03/README.md](../qa/sprint-03/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 4
- Casos e2e: 4

## 9. UAT

- Enfoque: Operador de contenido crea un perfil/playlist, publica en un grupo de prueba, verifica preview y hace rollback; dispositivo incompatible queda fuera con reporte.
- Lista de casos y firmas: [uat/sprint-03.md](../uat/sprint-03.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-03-gate.md](sprint-03-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
