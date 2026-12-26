# Lista de UAT — Sprint S8

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (S8 no iniciado; sin staging/piloto, VMs ni equipos reales asignados)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-08.md) · [Set de pruebas](../qa/sprint-08/README.md) · [Gate](../sprints/sprint-08-gate.md) · [Backlog](../backlog.md) · [Cambio de alcance S1](../sprints/sprint-01-scope-change.md)
- **Replanificación (2026-12-26):** se añadieron 4 casos de UAT para **US-037** (matriz OS real en VMs) y **US-038** (piloto real 1–2 equipos y UAT de campo), trasladados desde S1 por cambio de alcance aprobado (no waiver). Total: 12 casos.

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S8-033-01 | [US-033](../user-stories/US-033.md) | Tech Lead/Security revisan informe de pentest y estado de hallazgos. | No quedan P0/P1 abiertos y los residuales tienen dueño y mitigación. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-033-02 | [US-033](../user-stories/US-033.md) | Se revisa el threat model. | Cubre los componentes críticos y controles verificables. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-034-01 | [US-034](../user-stories/US-034.md) | Tech Lead/PO revisan el reporte de capacidad y presupuesto. | La capacidad y límites son claros y hay plan de escalamiento. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-034-02 | [US-034](../user-stories/US-034.md) | Se repite el escenario tras optimización. | La regresión confirma la mejora y no rompe flujos críticos. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-035-01 | [US-035](../user-stories/US-035.md) | PO/operador asisten a la capacitación y ejecutan el flujo guiado. | Completan el flujo y confirman que la guía es suficiente. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-035-02 | [US-035](../user-stories/US-035.md) | Se revisa el handover. | Todos los artefactos y enlaces están vigentes y accesibles. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-036-01 | [US-036](../user-stories/US-036.md) | PO/cliente revisa y firma la aceptación final del MVP. | Los criterios de aceptación del alcance MVP están demostrados. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-036-02 | [US-036](../user-stories/US-036.md) | Se simula un fallo crítico post-release. | El rollback se ejecuta según runbook y se documenta el incidente. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-037-01 | [US-037](../user-stories/US-037.md) | Técnico/QA ejecuta screenshot y reboot controlado en VM Windows con sesión y VM Linux con Wayland. | Captura válida o error limpio documentado; reboot único con offline→online y evidencia. | Pendiente (VMs Windows/Linux reales) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-037-02 | [US-037](../user-stories/US-037.md) | Se instala el agente como servicio en VM Windows/Linux y se reinicia la VM. | El servicio arranca solo, conserva identidad y reanuda heartbeat tras el reinicio. | Pendiente (VMs Windows/Linux reales) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-038-01 | [US-038](../user-stories/US-038.md) | PO/operador ejecuta la UAT de campo de 10 casos en 1–2 equipos reales. | Casos PASS con evidencia y firma; defectos P0/P1 cerrados. | Pendiente (1–2 equipos piloto vía Tailscale) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S8-038-02 | [US-038](../user-stories/US-038.md) | Se corta la red y se reinicia un equipo piloto. | El agente reconecta con backoff, conserva identidad y no duplica comandos. | Pendiente (1–2 equipos piloto vía Tailscale) | NO EJECUTADO | — | Pendiente PO/cliente |

## 2. Defectos encontrados

Ninguno registrado — no hubo ejecución de UAT. No se puede concluir que no existan defectos.

## 3. Resultado UAT

**`NO EJECUTADA / NO APROBADA`** — bloquea el Sprint Gate.

## 4. Firmas

| Rol | Nombre | Decisión | Fecha | Evidencia |
|---|---|---|---|---|
| Product Owner / cliente | | Pendiente | | |
| Tech Lead | | Pendiente | | |
| QA | | Pendiente | | |
