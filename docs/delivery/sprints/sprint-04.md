# Sprint S4 — Player web kiosco, offline y operación de reproducción

> **Estado:** Plan tentativo de backlog — **NO INICIADO**.  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-04-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S4
- **Calendario:** Semanas 8–9 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 28 SP
- **Comprometido:** 28 SP
- **Buffer:** 0 SP
- **Dependencias:** S3
- **Estado:** No iniciado (plan tentativo) — todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-04.yaml) · [Set de pruebas](../qa/sprint-04/README.md) · [UAT](../uat/sprint-04.md) · [Gate](sprint-04-gate.md)

## 2. Objetivo

Reproducir contenido publicado en un player web kiosco con caché atómica, fallback offline, telemetría y rollback de contenido en 2–3 equipos piloto.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-018](../user-stories/US-018.md) | Player web kiosco: modos URL, slides y mixto con caché atómica | E7 | P0 | 8 | US-015, US-016, US-017 | Backlog |
| [US-019](../user-stories/US-019.md) | Telemetría de reproducción, proof-of-play y comandos de player | E7 | P0 | 7 | US-007, US-018 | Backlog |
| [US-020](../user-stories/US-020.md) | Slots active/previous, healthcheck y rollback automático de contenido | E7 | P0 | 7 | US-018, US-019 | Backlog |
| [US-021](../user-stories/US-021.md) | Piloto de player en 2–3 equipos con offline, reconexión y rollback | E7 | P0 | 6 | US-016, US-019, US-020 | Backlog |

**Total:** 28 SP de 28 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 8–9 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 28 SP; comprometido 28 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S3.
- US-018: US-015, US-016, US-017.
- US-019: US-007, US-018.
- US-020: US-018, US-019.
- US-021: US-016, US-019, US-020.

## 7. Riesgos y mitigaciones

- La reproducción de vídeo/URL y el almacenamiento en caché varían por navegador/OS; validar en Windows y Linux reales.
- Un caché mal invalidado puede servir contenido viejo; usar slots active/previous, hash y verificación de firma.
- Sin agente robusto (S5) el player depende del arranque simple de S1; el piloto debe documentar límites y no prometer OTA completo.
- **Riesgo de secuencia:** si el gate del sprint anterior no está aprobado, este sprint no inicia; no se admite waiver.

## 8. Plan de pruebas

- Enfoque: Unit de validación de manifiesto/hash y resolución de modos; integration de caché atómica, slots y telemetría; e2e de publicar→reproducir→offline→reconectar→rollback en navegador kiosco.
- Plan detallado y estado de ejecución: [qa/sprint-04/README.md](../qa/sprint-04/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 4
- Casos e2e: 4

## 9. UAT

- Enfoque: Operador publica una playlist (imágenes/URL), verifica reproducción en 2–3 equipos, corta la red y comprueba fallback, y ejecuta rollback con evidencia.
- Lista de casos y firmas: [uat/sprint-04.md](../uat/sprint-04.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y desbloqueo de gates previos).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-04-gate.md](sprint-04-gate.md).
- Resultado de auditoría actual: **RECHAZADO**.
