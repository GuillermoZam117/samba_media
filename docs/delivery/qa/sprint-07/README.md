# Set de pruebas — Sprint S7

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-07.md](../../sprints/sprint-07.md)
- **Gate:** [sprint-07-gate.md](../../sprints/sprint-07-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-07.md](../../uat/sprint-07.md)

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
| SMK-S7-029-01 | [US-029](../../user-stories/US-029.md) | smoke | Previsualizar un perfil en un dispositivo y ver impacto sin cambios aplicados. | NO EJECUTADO | — |
| UNIT-S7-029-01 | [US-029](../../user-stories/US-029.md) | unit | Allowlist rechaza acciones prohibidas; validación de parámetros y elegibilidad. | NO EJECUTADO | — |
| INT-S7-029-01 | [US-029](../../user-stories/US-029.md) | integration | Aprobación y locks bloquean apply no autorizado; verificación fallida dispara rollback. | NO EJECUTADO | — |
| E2E-S7-029-01 | [US-029](../../user-stories/US-029.md) | e2e | Aplicar perfil en VM, verificar métricas, simular degradación y hacer rollback. | NO EJECUTADO | — |
| SMK-S7-030-01 | [US-030](../../user-stories/US-030.md) | smoke | Sincronizar un catálogo de prueba desde Shopify sandbox y ver el resultado registrado. | NO EJECUTADO | — |
| UNIT-S7-030-01 | [US-030](../../user-stories/US-030.md) | unit | Mapeo/diff determinista y detección de conflictos con overrides. | NO EJECUTADO | — |
| INT-S7-030-01 | [US-030](../../user-stories/US-030.md) | integration | Rate limit y reintentos no duplican; overrides manuales permanecen intactos. | NO EJECUTADO | — |
| E2E-S7-030-01 | [US-030](../../user-stories/US-030.md) | e2e | Configurar Shopify sandbox, sincronizar y publicar solo en el perfil seleccionado. | NO EJECUTADO | — |
| SMK-S7-031-01 | [US-031](../../user-stories/US-031.md) | smoke | Health/readiness y endpoint de métricas responden en todos los servicios. | NO EJECUTADO | — |
| UNIT-S7-031-01 | [US-031](../../user-stories/US-031.md) | unit | Evaluador de umbrales y redacción de campos sensibles en logs. | NO EJECUTADO | — |
| INT-S7-031-01 | [US-031](../../user-stories/US-031.md) | integration | Superar un umbral dispara alerta registrada con contexto; reporte coincide con auditoría. | NO EJECUTADO | — |
| E2E-S7-031-01 | [US-031](../../user-stories/US-031.md) | e2e | Ejecutar flujo crítico y verificar traza, métrica, reporte y alerta simulada. | NO EJECUTADO | — |
| SMK-S7-032-01 | [US-032](../../user-stories/US-032.md) | smoke | Ejecutar backup y restore de una muestra en entorno de prueba. | NO EJECUTADO | — |
| UNIT-S7-032-01 | [US-032](../../user-stories/US-032.md) | unit | Política de retención y validación de integridad de respaldos. | NO EJECUTADO | — |
| INT-S7-032-01 | [US-032](../../user-stories/US-032.md) | integration | Restore en entorno limpio recupera DB, medios y RLS sin errores. | NO EJECUTADO | — |
| E2E-S7-032-01 | [US-032](../../user-stories/US-032.md) | e2e | Simular pérdida de datos, ejecutar restore según runbook y verificar la plataforma. | NO EJECUTADO | — |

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

- El set de pruebas del sprint S7 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
