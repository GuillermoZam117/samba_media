# Set de pruebas — Sprint S8

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** sprint no iniciado; S0 y S1 tienen gate APROBADO, pero S2–S7 no han iniciado y S8 depende de S7. Tampoco hay aún VMs Windows/Linux ni 1–2 equipos piloto asignados.  
> **Replanificación (2026-12-26):** se añadieron US-037 (matriz OS real) y US-038 (piloto real 1–2 equipos/UAT de campo), trasladadas desde S1 por cambio de alcance aprobado (no waiver; ver [sprint-01-scope-change.md](../../sprints/sprint-01-scope-change.md)).  
> **Resultado para el gate:** set planificado (6 smoke / 6 unit / 6 integration / 6 e2e) pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-08.md](../../sprints/sprint-08.md)
- **Gate:** [sprint-08-gate.md](../../sprints/sprint-08-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-08.md](../../uat/sprint-08.md)

## 1. Resumen por set

| Set | Casos planificados | Ejecutados | PASS | FAIL | Evidencia |
|---|---|---|---|---|---|
| Smoke | 6 | 0 | 0 | 0 | — |
| Unit | 6 | 0 | 0 | 0 | — |
| Integration | 6 | 0 | 0 | 0 | — |
| E2E | 6 | 0 | 0 | 0 | — |

## 2. Casos planificados

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S8-033-01 | [US-033](../../user-stories/US-033.md) | smoke | Escaneo de secretos/dependencias en CI corre y bloquea hallazgos críticos/altos. | NO EJECUTADO | — |
| UNIT-S8-033-01 | [US-033](../../user-stories/US-033.md) | unit | Reglas de validación/seguridad y pruebas de sanitización. | NO EJECUTADO | — |
| INT-S8-033-01 | [US-033](../../user-stories/US-033.md) | integration | Pruebas negativas: acceso cross-tenant, replay de comando, API local sin token y webhook no verificado fallan. | NO EJECUTADO | — |
| E2E-S8-033-01 | [US-033](../../user-stories/US-033.md) | e2e | Intentos de escalada/acceso no autorizado quedan bloqueados y auditados. | NO EJECUTADO | — |
| SMK-S8-034-01 | [US-034](../../user-stories/US-034.md) | smoke | El harness ejecuta un escenario mínimo y reporta latencias y errores. | NO EJECUTADO | — |
| UNIT-S8-034-01 | [US-034](../../user-stories/US-034.md) | unit | Generadores/validadores de carga y cálculo de métricas. | NO EJECUTADO | — |
| INT-S8-034-01 | [US-034](../../user-stories/US-034.md) | integration | Outbox y polling bajo concurrencia no duplican comandos; reconexión masiva no satura. | NO EJECUTADO | — |
| E2E-S8-034-01 | [US-034](../../user-stories/US-034.md) | e2e | Simulación de reconexión de flota con jitter/backoff y verificación de estado final. | NO EJECUTADO | — |
| SMK-S8-035-01 | [US-035](../../user-stories/US-035.md) | smoke | Validación de enlaces y lint de documentación en CI pasa. | NO EJECUTADO | — |
| UNIT-S8-035-01 | [US-035](../../user-stories/US-035.md) | unit | Reglas de verificación de enlaces y formato de docs. | NO EJECUTADO | — |
| INT-S8-035-01 | [US-035](../../user-stories/US-035.md) | integration | Recorrido guiado en staging siguiendo la guía sin pasos faltantes. | NO EJECUTADO | — |
| E2E-S8-035-01 | [US-035](../../user-stories/US-035.md) | e2e | Un operador ejecuta el flujo guiado de enrolar/publicar/operar kiosco. | NO EJECUTADO | — |
| SMK-S8-036-01 | [US-036](../../user-stories/US-036.md) | smoke | Smoke post-release en producción: login, enrolamiento, heartbeat, publicación, comando y rollback. | NO EJECUTADO | — |
| UNIT-S8-036-01 | [US-036](../../user-stories/US-036.md) | unit | Validación de versiones/artefactos del release. | NO EJECUTADO | — |
| INT-S8-036-01 | [US-036](../../user-stories/US-036.md) | integration | Migración ensayada en staging/producción de ensayo y verificación de integridad. | NO EJECUTADO | — |
| E2E-S8-036-01 | [US-036](../../user-stories/US-036.md) | e2e | Flujo crítico de extremo a extremo verificado en producción con evidencia. | NO EJECUTADO | — |
| SMK-S8-037-01 | [US-037](../../user-stories/US-037.md) | smoke | Screenshot en VM Windows con sesión y en VM Linux con X11/Wayland devuelve imagen válida o error limpio documentado. | NO EJECUTADO | — |
| UNIT-S8-037-01 | [US-037](../../user-stories/US-037.md) | unit | Detección de capability screenshot/reboot y validación de parámetros por SO real (regresión). | NO EJECUTADO | — |
| INT-S8-037-01 | [US-037](../../user-stories/US-037.md) | integration | Comando screenshot sin sesión/Session 0 devuelve FAILED con error claro y no deja el comando colgado. | NO EJECUTADO | — |
| E2E-S8-037-01 | [US-037](../../user-stories/US-037.md) | e2e | Reboot en VM: comando pasa a RUNNING, dispositivo queda offline y al volver reporta SUCCEEDED/VERIFIED; servicio instalado arranca solo tras reinicio. | NO EJECUTADO | — |
| SMK-S8-038-01 | [US-038](../../user-stories/US-038.md) | smoke | Los equipos piloto aparecen online en la consola y responden heartbeat tras reinicio del agente. | NO EJECUTADO | — |
| UNIT-S8-038-01 | [US-038](../../user-stories/US-038.md) | unit | Cálculo de estado con umbrales normal/crítico e histéresis (regresión). | NO EJECUTADO | — |
| INT-S8-038-01 | [US-038](../../user-stories/US-038.md) | integration | Corte de red simulado y reconexión sin duplicar comandos ni perder identidad. | NO EJECUTADO | — |
| E2E-S8-038-01 | [US-038](../../user-stories/US-038.md) | e2e | Flujo de campo: enrolar equipo real → ver online → enviar screenshot/reboot → ver resultado y auditoría. | NO EJECUTADO | — |

## 3. Ejecución y evidencia

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | Pendiente (sprint no iniciado) | — | — | NO EJECUTADO | 0/6 | — |
| Unit | Pendiente (sprint no iniciado) | — | — | NO EJECUTADO | 0/6 | — |
| Integration | Pendiente (sprint no iniciado) | — | — | NO EJECUTADO | 0/6 | — |
| E2E | Pendiente (sprint no iniciado) | — | — | NO EJECUTADO | 0/6 | — |

## 4. Criterios de aceptación del set (`docs/delivery/README.md` §6)

- [ ] Smoke 100% verde, reproducible, < 15 min, con reporte CI (commit, entorno, timestamp).
- [ ] Unit 100% verde; cobertura de código nuevo/modificado ≥ 80% (o umbral acordado en el sprint plan).
- [ ] Integration 100% verde; sin mocks de DB en rutas críticas.
- [ ] E2E de flujos críticos verde, con video/screenshots/traza y reporte.
- [ ] Fallos intermitentes registrados y corregidos.
- [ ] Evidencia con commit, entorno, fecha y responsable.

## 5. Defectos

Ninguno registrado porque no hubo ejecución. No se declara "sin defectos": simplemente no hay evidencia de calidad.

## 6. Conclusión para el gate

- El set de pruebas del sprint S8 está **planificado** (6 smoke / 6 unit / 6 integration / 6 e2e, incluyendo US-037/US-038) pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible ni entorno de VMs/piloto asignado.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
