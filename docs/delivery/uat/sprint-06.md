# Lista de UAT — Sprint S6

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-06.md) · [Set de pruebas](../qa/sprint-06/README.md) · [Gate](../sprints/sprint-06-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S6-026-01 | [US-026](../user-stories/US-026.md) | Técnico despliega y configura el kiosco en un equipo de prueba. | El kiosco queda operativo y el panel muestra versión y configuración. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S6-026-02 | [US-026](../user-stories/US-026.md) | Se intenta configurar con un departamento inexistente. | La operación falla limpio, no cambia la configuración previa y queda auditada. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S6-027-01 | [US-027](../user-stories/US-027.md) | Operador revisa el diagnóstico con la impresora desconectada. | El panel muestra la causa probable sin duplicar tickets. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S6-027-02 | [US-027](../user-stories/US-027.md) | Operador ejecuta rollback del kiosco. | La versión anterior queda activa y saludable con auditoría. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S6-028-01 | [US-028](../user-stories/US-028.md) | Operador de tienda consulta el estado de su kiosco. | Ve versión, salud y diagnóstico sin necesitar acceso técnico. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S6-028-02 | [US-028](../user-stories/US-028.md) | Operador sin permiso intenta hacer rollback. | La acción se bloquea con mensaje claro y queda auditoría. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
