# Lista de UAT — Sprint S7

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-07.md) · [Set de pruebas](../qa/sprint-07/README.md) · [Gate](../sprints/sprint-07-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S7-029-01 | [US-029](../user-stories/US-029.md) | Operador previsualiza un perfil de optimización y aprueba su aplicación. | El impacto es claro, se aplica en ventana y las métricas se reportan. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-029-02 | [US-029](../user-stories/US-029.md) | El perfil empeora el rendimiento o falla la verificación. | Se ejecuta rollback y se conserva la configuración previa con auditoría. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-030-01 | [US-030](../user-stories/US-030.md) | PO configura Shopify sandbox y sincroniza productos/precios. | El contenido se importa con fuente y fecha, sin publicar fuera de lo seleccionado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-030-02 | [US-030](../user-stories/US-030.md) | Existe un override manual en un perfil incluido en la sincronización. | El override se conserva y el conflicto queda visible y auditado. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-031-01 | [US-031](../user-stories/US-031.md) | Ops/PO revisan dashboard y reporte de estado de la flota. | Los datos coinciden con dispositivos y auditoría y son exportables. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-031-02 | [US-031](../user-stories/US-031.md) | Se simula caída prolongada de un dispositivo. | La alerta se dispara con contexto y dueño definido. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-032-01 | [US-032](../user-stories/US-032.md) | Tech Lead/Ops ejecutan un restore y validan datos y acceso por tenant. | Los datos y medios se recuperan y el aislamiento RLS se mantiene. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S7-032-02 | [US-032](../user-stories/US-032.md) | Se simula fallo del backup. | Se alerta, se conserva el último respaldo válido y el runbook permite recuperar. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
