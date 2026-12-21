# Lista de UAT — Sprint S3

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-03.md) · [Set de pruebas](../qa/sprint-03/README.md) · [Gate](../sprints/sprint-03-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S3-014-01 | [US-014](../user-stories/US-014.md) | PO valida con un ejemplo real de menú por pantalla y overrides por sitio. | El perfil efectivo coincide con la regla de negocio y muestra procedencia. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-014-02 | [US-014](../user-stories/US-014.md) | Se introduce un override inválido. | Se informa el error y no se pierde la configuración previa. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-015-01 | [US-015](../user-stories/US-015.md) | Operador de contenido sube imágenes y crea una versión con playlist. | El manifiesto incluye los medios, hashes y versiones mínimas. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-015-02 | [US-015](../user-stories/US-015.md) | El mismo dispositivo pide el manifiesto dos veces. | Segunda respuesta 304 si no hay cambios. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-016-01 | [US-016](../user-stories/US-016.md) | Operador publica contenido en un grupo con un dispositivo incompatible. | El compatible recibe la versión; el incompatible queda fuera con motivo. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-016-02 | [US-016](../user-stories/US-016.md) | Operador hace rollback tras una publicación. | La versión anterior queda activa y auditada. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-017-01 | [US-017](../user-stories/US-017.md) | Operador de contenido crea un menú con dos imágenes y una URL. | Puede previsualizar, publicar y revertir sin ayuda técnica. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S3-017-02 | [US-017](../user-stories/US-017.md) | Se intenta publicar con un medio faltante o dispositivo incompatible. | El panel muestra el problema antes de confirmar. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
