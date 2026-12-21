# Set de pruebas — Sprint S8

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-08.md](../../sprints/sprint-08.md)
- **Gate:** [sprint-08-gate.md](../../sprints/sprint-08-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-08.md](../../uat/sprint-08.md)

## 1. Resumen por set

| Set | Casos planificados | Ejecutados | PASS | FAIL | Evidencia |
|---|---|---|---|---|---|
| Smoke | 4 | 0 | 0 | 0 | — |
| Unit | 4 | 0 | 0 | 0 | — |
| Integration | 4 | 0 | 0 | 0 | — |
| E2E | 4 | 0 | 0 | 0 | — |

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

## 3. Ejecución y evidencia

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/4 | — |
| Unit | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/4 | — |
| Integration | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/4 | — |
| E2E | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/4 | — |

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

- El set de pruebas del sprint S8 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
