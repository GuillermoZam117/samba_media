# Set de pruebas — Sprint S4

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-04.md](../../sprints/sprint-04.md)
- **Gate:** [sprint-04-gate.md](../../sprints/sprint-04-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-04.md](../../uat/sprint-04.md)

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
| SMK-S4-018-01 | [US-018](../../user-stories/US-018.md) | smoke | Player arranca en modo kiosco con un manifiesto publicado y muestra la primera diapositiva. | NO EJECUTADO | — |
| UNIT-S4-018-01 | [US-018](../../user-stories/US-018.md) | unit | Validación de manifiesto/hash rechaza paquetes alterados; resolución de modos URL/slides/mixto es determinista. | NO EJECUTADO | — |
| INT-S4-018-01 | [US-018](../../user-stories/US-018.md) | integration | Fallo durante la descarga no corrompe la versión previa en caché; el player sigue reproduciendo. | NO EJECUTADO | — |
| E2E-S4-018-01 | [US-018](../../user-stories/US-018.md) | e2e | Publicar playlist con dos imágenes y una URL, reproducir en player, cortar la red y verificar continuidad offline. | NO EJECUTADO | — |
| SMK-S4-019-01 | [US-019](../../user-stories/US-019.md) | smoke | Player reproduciendo reporta diapositiva actual y versión de contenido al central. | NO EJECUTADO | — |
| UNIT-S4-019-01 | [US-019](../../user-stories/US-019.md) | unit | Coalescencia/debounce de eventos y validación de payload de telemetría. | NO EJECUTADO | — |
| INT-S4-019-01 | [US-019](../../user-stories/US-019.md) | integration | Enviar dos veces restart_player no reinicia dos veces; el resultado queda auditado. | NO EJECUTADO | — |
| E2E-S4-019-01 | [US-019](../../user-stories/US-019.md) | e2e | Operador consulta estado del player, envía restart_player y ve el nuevo estado y proof-of-play. | NO EJECUTADO | — |
| SMK-S4-020-01 | [US-020](../../user-stories/US-020.md) | smoke | Publicar una nueva versión compatible y verificar que el player promueve el slot activo. | NO EJECUTADO | — |
| UNIT-S4-020-01 | [US-020](../../user-stories/US-020.md) | unit | Selección de slot inactivo, comparación de versiones y rechazo de rutas inseguras. | NO EJECUTADO | — |
| INT-S4-020-01 | [US-020](../../user-stories/US-020.md) | integration | Healthcheck fallido revierte a previous y reporta rolled_back; downgrade no firmado se rechaza. | NO EJECUTADO | — |
| E2E-S4-020-01 | [US-020](../../user-stories/US-020.md) | e2e | Publicar versión defectuosa, observar rollback automático a la versión anterior y auditoría. | NO EJECUTADO | — |
| SMK-S4-021-01 | [US-021](../../user-stories/US-021.md) | smoke | Los 2–3 equipos piloto aparecen online y reproducen el contenido publicado. | NO EJECUTADO | — |
| UNIT-S4-021-01 | [US-021](../../user-stories/US-021.md) | unit | Validación del checklist de compatibilidad de versión/entorno del piloto. | NO EJECUTADO | — |
| INT-S4-021-01 | [US-021](../../user-stories/US-021.md) | integration | Corte de red y reconexión: estado sincronizado sin duplicar comandos ni versiones. | NO EJECUTADO | — |
| E2E-S4-021-01 | [US-021](../../user-stories/US-021.md) | e2e | Flujo completo publicar→reproducir→offline→reconectar→rollback en equipos piloto. | NO EJECUTADO | — |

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

- El set de pruebas del sprint S4 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
