# Lista de UAT — Sprint S4

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-04.md) · [Set de pruebas](../qa/sprint-04/README.md) · [Gate](../sprints/sprint-04-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S4-018-01 | [US-018](../user-stories/US-018.md) | Operador publica una playlist con dos imágenes y una URL y la muestra en un equipo piloto. | El player reproduce el contenido en orden y sin intervención manual. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-018-02 | [US-018](../user-stories/US-018.md) | Se desconecta la red del equipo piloto durante la reproducción. | El player sigue mostrando la última versión válida y no queda en blanco. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-019-01 | [US-019](../user-stories/US-019.md) | Operador abre el detalle del dispositivo y ve la diapositiva actual y última versión reproducida. | La información coincide con lo mostrado en la pantalla del piloto. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-019-02 | [US-019](../user-stories/US-019.md) | Operador reinicia el player desde la consola. | El player reinicia una sola vez y vuelve a reportar estado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-020-01 | [US-020](../user-stories/US-020.md) | Operador publica una actualización de contenido y confirma la nueva versión en pantalla. | El player la activa y reporta la revisión aplicada. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-020-02 | [US-020](../user-stories/US-020.md) | Se publica una versión defectuosa en el piloto. | El player vuelve solo a la versión anterior y reporta el rollback. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-021-01 | [US-021](../user-stories/US-021.md) | PO/operador revisa la reproducción en 2–3 equipos piloto. | Todos muestran el contenido esperado y el panel refleja su estado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S4-021-02 | [US-021](../user-stories/US-021.md) | Se ejecuta rollback y se revisa la evidencia. | Los equipos vuelven a la versión anterior y la auditoría lo demuestra. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
