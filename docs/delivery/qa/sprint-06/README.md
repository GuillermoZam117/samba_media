# Set de pruebas — Sprint S6

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-06.md](../../sprints/sprint-06.md)
- **Gate:** [sprint-06-gate.md](../../sprints/sprint-06-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-06.md](../../uat/sprint-06.md)

## 1. Resumen por set

| Set | Casos planificados | Ejecutados | PASS | FAIL | Evidencia |
|---|---|---|---|---|---|
| Smoke | 3 | 0 | 0 | 0 | — |
| Unit | 3 | 0 | 0 | 0 | — |
| Integration | 3 | 0 | 0 | 0 | — |
| E2E | 3 | 0 | 0 | 0 | — |

## 2. Casos planificados

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S6-026-01 | [US-026](../../user-stories/US-026.md) | smoke | Desplegar el kiosco en una VM de prueba con SambaPOS y verificar versión reportada. | NO EJECUTADO | — |
| UNIT-S6-026-01 | [US-026](../../user-stories/US-026.md) | unit | Validación de parámetros/allowlist y comparación de versión del artefacto. | NO EJECUTADO | — |
| INT-S6-026-01 | [US-026](../../user-stories/US-026.md) | integration | Configuración inválida no altera la previa; fallo de despliegue conserva versión anterior. | NO EJECUTADO | — |
| E2E-S6-026-01 | [US-026](../../user-stories/US-026.md) | e2e | Técnico despliega, configura entidad/terminal y verifica estado desde el panel. | NO EJECUTADO | — |
| SMK-S6-027-01 | [US-027](../../user-stories/US-027.md) | smoke | El estado de salud del kiosco aparece en el panel con versión y conectividad. | NO EJECUTADO | — |
| UNIT-S6-027-01 | [US-027](../../user-stories/US-027.md) | unit | Parser de estados/errores de impresión y validación de recomendaciones. | NO EJECUTADO | — |
| INT-S6-027-01 | [US-027](../../user-stories/US-027.md) | integration | Impresora caída reporta error sin reenviar órdenes; rollback restaura versión y salud. | NO EJECUTADO | — |
| E2E-S6-027-01 | [US-027](../../user-stories/US-027.md) | e2e | Simular fallo de impresión, ejecutar diagnóstico y luego rollback con verificación. | NO EJECUTADO | — |
| SMK-S6-028-01 | [US-028](../../user-stories/US-028.md) | smoke | El panel lista kioscos con versión y salud y permite abrir el detalle. | NO EJECUTADO | — |
| UNIT-S6-028-01 | [US-028](../../user-stories/US-028.md) | unit | Validación de formularios/permisos de despliegue y rollback. | NO EJECUTADO | — |
| INT-S6-028-01 | [US-028](../../user-stories/US-028.md) | integration | Acción sin permiso devuelve 403; acción permitida queda auditada. | NO EJECUTADO | — |
| E2E-S6-028-01 | [US-028](../../user-stories/US-028.md) | e2e | Operador revisa diagnóstico y ejecuta rollback desde el panel con confirmación. | NO EJECUTADO | — |

## 3. Ejecución y evidencia

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/3 | — |
| Unit | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/3 | — |
| Integration | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/3 | — |
| E2E | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/3 | — |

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

- El set de pruebas del sprint S6 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
