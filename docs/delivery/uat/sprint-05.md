# Lista de UAT — Sprint S5

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-05.md) · [Set de pruebas](../qa/sprint-05/README.md) · [Gate](../sprints/sprint-05-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S5-022-01 | [US-022](../user-stories/US-022.md) | Operador cambia una configuración del dispositivo y observa appliedRevision actualizado. | El agente converge sin reiniciar manualmente y el panel refleja la revisión. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-022-02 | [US-022](../user-stories/US-022.md) | Se envía un target con firma inválida o expirado. | El agente lo rechaza, conserva el último target válido y reporta el error. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-023-01 | [US-023](../user-stories/US-023.md) | Tech Lead/operador actualiza el agente en un equipo piloto y verifica versión y salud. | El equipo reporta la nueva versión activa y sigue operando. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-023-02 | [US-023](../user-stories/US-023.md) | Se simula un fallo de la versión nueva. | El agente vuelve a la versión anterior o entra en safe_mode reportando el estado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-024-01 | [US-024](../user-stories/US-024.md) | Operador envía reboot durante un update y ve el comando blocked hasta terminar. | El comando no se pierde ni se duplica y se ejecuta tras liberar el lock. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-024-02 | [US-024](../user-stories/US-024.md) | Técnico consulta la API local con token válido y sin token. | Con token responde diagnóstico; sin token devuelve 401. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-025-01 | [US-025](../user-stories/US-025.md) | Tech Lead/QA revisan la evidencia de caos y migración. | Todos los escenarios pasan o tienen acción correctiva con dueño y fecha. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S5-025-02 | [US-025](../user-stories/US-025.md) | Se revisa el runbook de diagnóstico. | Un técnico puede seguir los pasos sin conocimiento previo del código. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
