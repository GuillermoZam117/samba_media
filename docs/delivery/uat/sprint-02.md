# Lista de UAT — Sprint S2

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-02.md) · [Set de pruebas](../qa/sprint-02/README.md) · [Gate](../sprints/sprint-02-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S2-010-01 | [US-010](../user-stories/US-010.md) | PO revisa la vista global y cambia entre dos clientes demo. | Los datos cambian correctamente y cada cambio queda auditado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-010-02 | [US-010](../user-stories/US-010.md) | Se intenta una operación sin contexto explícito. | La API la rechaza o exige selección previa. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-011-01 | [US-011](../user-stories/US-011.md) | Cliente demo usa su consola para crear un sitio y asignar un dispositivo. | Todo queda dentro de su tenant y visible solo para sus usuarios. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-011-02 | [US-011](../user-stories/US-011.md) | Operador intenta una acción destructiva sin permiso. | Recibe 403 con mensaje claro y queda auditoría. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-012-01 | [US-012](../user-stories/US-012.md) | Operador crea un grupo con dos equipos y envía una acción masiva. | Cada equipo tiene su comando y resultado; no hay duplicados. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-012-02 | [US-012](../user-stories/US-012.md) | Auditoría muestra la acción completa y se exporta. | Incluye actor, tenant, targets, timestamps y resultados. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-013-01 | [US-013](../user-stories/US-013.md) | Soporte aprovisiona una VM Windows y una Linux y accede por Tailscale. | Acceso funcional, servicios levantan tras reinicio y estado reportado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S2-013-02 | [US-013](../user-stories/US-013.md) | Se ejecuta el bootstrapper por segunda vez. | Sin duplicados ni cambios inesperados; logs sin secretos. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
