# Sprint S2 — Consolas multi-tenant, auditoría y bootstrap remoto

> **Estado:** Plan tentativo de backlog — **NO INICIADO** (habilitado para planificación tras el gate S1 APROBADO el 2026-12-26).  
> **Gate de auditoría (2026-12-20):** **RECHAZADO** — ver [checklist del gate](sprint-02-gate.md).  
> **Regla:** ningún sprint se inicia, cierra o pasa al siguiente hasta que el Sprint Gate esté aprobado por PO, Tech Lead y QA (`AGENTS.md`, `docs/delivery/README.md`).

## 1. Datos del sprint

- **ID:** S2
- **Calendario:** Semanas 4–5 (10 días hábiles)
- **Duración:** 10 días hábiles
- **Capacidad:** 28 SP
- **Comprometido:** 28 SP
- **Buffer:** 0 SP
- **Dependencias:** S1 (gate **APROBADO** 2026-12-26)
- **Estado:** No iniciado (plan tentativo) — habilitado para planificación tras el gate S1 APROBADO (2026-12-26); todas las historias en `Backlog`.
- **Artefactos:** [Backlog](../backlog.md) · [Backlog YAML](../backlog/sprint-02.yaml) · [Set de pruebas](../qa/sprint-02/README.md) · [UAT](../uat/sprint-02.md) · [Gate](sprint-02-gate.md)

## 2. Objetivo

Habilitar consola central de plataforma y consola por cliente con RBAC/RLS, grupos y acciones masivas, auditoría/reportes y bootstrapper desatendido con acceso remoto verificado.

## 3. Alcance comprometido

| Historia | Título | Épica | Prioridad | SP | Dependencias | Estado |
|---|---|---|---|---|---|---|
| [US-010](../user-stories/US-010.md) | Consola central de plataforma y cambio de contexto auditado | E5 | P0 | 6 | US-003, US-009 | Backlog |
| [US-011](../user-stories/US-011.md) | Consola por cliente con gestión de usuarios y control directo | E5 | P0 | 8 | US-002, US-003, US-010 | Backlog |
| [US-012](../user-stories/US-012.md) | Grupos, tags, acciones masivas, auditoría y reportes base | E4 | P0 | 8 | US-007, US-010, US-011 | Backlog |
| [US-013](../user-stories/US-013.md) | Bootstrapper desatendido y verificación de acceso remoto | E3 | P0 | 6 | US-006, US-009 | Backlog |

**Total:** 28 SP de 28 SP de capacidad (buffer 0 SP).

## 4. Fuera de alcance del sprint

- Todo el trabajo asignado a sprints posteriores en el backlog tentativo.
- Cualquier ítem marcado como `scope_out` en las historias del sprint (ver cada US).
- Cambios no relacionados con las historias comprometidas (van a otra historia/task/PR).

## 5. Capacidad y calendario

- Calendario: Semanas 4–5 (10 días hábiles); 10 días hábiles.
- Capacidad planificada: 28 SP; comprometido 28 SP; buffer 0 SP.
- Composición del equipo y disponibilidad real: pendientes de confirmación por PO + Tech Lead.
- La capacidad no se compensa con trabajo del sprint siguiente; correcciones del gate se hacen dentro del sprint.

## 6. Dependencias

- Dependencias de sprint: S1 (gate **APROBADO** 2026-12-26; S2 habilitado para planificación, no iniciado).
- US-010: US-003, US-009.
- US-011: US-002, US-003, US-010.
- US-012: US-007, US-010, US-011.
- US-013: US-006, US-009.

## 7. Riesgos y mitigaciones

- Un fallo de autorización por recurso puede exponer datos entre clientes; cubrir con pruebas negativas.
- RDP Wrapper/XRDP dependen de versión/entorno; documentar alternativas y no usarlos como única vía.
- **Riesgo de secuencia:** el gate S1 está APROBADO (2026-12-26), por lo que S2 queda habilitado para planificación; no se inicia hasta completar la planificación/DoR y firmas del sprint. No se admite waiver.

## 8. Plan de pruebas

- Enfoque: Tests de aislamiento cross-tenant, expansión de acciones masivas, auditoría de extremo a extremo y pruebas del bootstrapper en VMs limpias Windows/Linux.
- Plan detallado y estado de ejecución: [qa/sprint-02/README.md](../qa/sprint-02/README.md).
- Estado actual: **planificado, 0 pruebas ejecutadas** (sin código, sin commit, sin entorno).
- Casos smoke: 4
- Casos unit: 4
- Casos integration: 4
- Casos e2e: 4

## 9. UAT

- Enfoque: PO/cliente validan consola central y consola cliente; operador ejecuta acción masiva y revisa auditoría; soporte valida acceso por Tailscale sin puertos públicos.
- Lista de casos y firmas: [uat/sprint-02.md](../uat/sprint-02.md).
- Casos: 8; estado: **NO EJECUTADA / SIN FIRMA**.

## 10. Estado DoR / DoD

- **DoR:** checklist documental preparada por historia; **no cumplida** (faltan firmas PO + Tech Lead, datos/entorno de prueba y planificación formal de inicio; el gate S1 ya está APROBADO).
- **DoD:** checklist preparada; **no cumplida** (sin implementación, code review, pruebas, staging ni UAT).
- Ninguna historia está `Ready`, `Verified`, `UAT` ni `Done`; todas permanecen en `Backlog`.

## 11. Criterios de salida y gate

- Todos los artefactos del sprint completos, actualizados y aprobados por PO / Tech Lead / QA.
- Smoke, unit, integration y e2e 100% verdes con evidencia reproducible (commit, entorno, comando, conteos).
- DoD cumplida por historia; UAT ejecutada y firmada por PO/cliente; sin P0/P1 abiertos.
- Checklist completo: [sprint-02-gate.md](sprint-02-gate.md).
- Resultado de auditoría actual: **RECHAZADO** (auditoría histórica 2026-12-20; sprint no iniciado, pendiente de planificación formal).
