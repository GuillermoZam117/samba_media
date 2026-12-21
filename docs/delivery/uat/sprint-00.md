# Lista de UAT — Sprint S0

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** No disponible (sin staging/piloto)
- **Datos de prueba:** No disponibles
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-00.md) · [Set de pruebas](../qa/sprint-00/README.md) · [Gate](../sprints/sprint-00-gate.md) · [Backlog](../backlog.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S0-001-01 | [US-001](../user-stories/US-001.md) | Un desarrollador clona el repo y sigue el README de bootstrap en una máquina limpia. | Servicios base arriba y un comando único de test devuelve éxito. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-001-02 | [US-001](../user-stories/US-001.md) | Se abre un PR con un test roto. | CI bloquea el merge y muestra el fallo con evidencia. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-002-01 | [US-002](../user-stories/US-002.md) | PO/Tech Lead revisan una consulta con dos tenants sembrados. | Cada usuario ve solo sus datos y la auditoría registra el acceso. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-002-02 | [US-002](../user-stories/US-002.md) | Se ejecuta la migración en una base limpia y en una copia de la versión previa. | Ambas bases quedan en la misma versión y sin errores. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-003-01 | [US-003](../user-stories/US-003.md) | Un admin de cliente invita/consulta usuarios y asigna roles acotados. | Cada usuario ve solo su ámbito y las acciones quedan auditadas. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-003-02 | [US-003](../user-stories/US-003.md) | Un usuario intenta acceder a un dispositivo de otro cliente. | Recibe 403 y no se muestran datos del dispositivo. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-004-01 | [US-004](../user-stories/US-004.md) | Tech Lead y PO revisan que los contratos cubren el flujo de enrolamiento, heartbeat y comandos v1. | No faltan operaciones ni campos para el MVP del agente. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S0-004-02 | [US-004](../user-stories/US-004.md) | Se genera el cliente tipado y se consume un endpoint de prueba. | El cliente compila y la llamada cumple el contrato. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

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
