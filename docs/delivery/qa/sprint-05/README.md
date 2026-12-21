# Set de pruebas — Sprint S5

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-05.md](../../sprints/sprint-05.md)
- **Gate:** [sprint-05-gate.md](../../sprints/sprint-05-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-05.md](../../uat/sprint-05.md)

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
| SMK-S5-022-01 | [US-022](../../user-stories/US-022.md) | smoke | Agente recibe target firmado, aplica la configuración y reporta applied con la revisión. | NO EJECUTADO | — |
| UNIT-S5-022-01 | [US-022](../../user-stories/US-022.md) | unit | Validación de firma/deviceId/expiresAt/revisión; 304 lógico; generación de pasos idempotentes. | NO EJECUTADO | — |
| INT-S5-022-01 | [US-022](../../user-stories/US-022.md) | integration | 304 no reaplica; target nuevo cancela el apply en curso; un solo apply concurrente. | NO EJECUTADO | — |
| E2E-S5-022-01 | [US-022](../../user-stories/US-022.md) | e2e | Cambiar configuración en el panel y observar convergencia y reporte por diff en el agente. | NO EJECUTADO | — |
| SMK-S5-023-01 | [US-023](../../user-stories/US-023.md) | smoke | Agente/player aplican un update firmado y reportan activated. | NO EJECUTADO | — |
| UNIT-S5-023-01 | [US-023](../../user-stories/US-023.md) | unit | Validación de firma/keyId/sha256, anti-downgrade y límites de extracción. | NO EJECUTADO | — |
| INT-S5-023-01 | [US-023](../../user-stories/US-023.md) | integration | Healthcheck fallido revierte a previous; 3 boots fallidos activan safe_mode. | NO EJECUTADO | — |
| E2E-S5-023-01 | [US-023](../../user-stories/US-023.md) | e2e | Actualizar agente/player en VM, simular fallo y verificar rollback y reporte al central. | NO EJECUTADO | — |
| SMK-S5-024-01 | [US-024](../../user-stories/US-024.md) | smoke | Con lock activo, un reboot responde 423/blocked; al liberar, se ejecuta una vez. | NO EJECUTADO | — |
| UNIT-S5-024-01 | [US-024](../../user-stories/US-024.md) | unit | Adquisición/expiración/renovación de locks, validación de scopes y token local. | NO EJECUTADO | — |
| INT-S5-024-01 | [US-024](../../user-stories/US-024.md) | integration | Lock vencido libera y reintenta el comando una sola vez; API local rechaza sin token o desde LAN. | NO EJECUTADO | — |
| E2E-S5-024-01 | [US-024](../../user-stories/US-024.md) | e2e | API local autenticada responde health y estado; reiniciar agente conserva journal y locks. | NO EJECUTADO | — |
| SMK-S5-025-01 | [US-025](../../user-stories/US-025.md) | smoke | El agente sobrevive un reinicio en medio de un apply y converge al estado deseado. | NO EJECUTADO | — |
| UNIT-S5-025-01 | [US-025](../../user-stories/US-025.md) | unit | Journal e idempotencia de pasos ante reejecución. | NO EJECUTADO | — |
| INT-S5-025-01 | [US-025](../../user-stories/US-025.md) | integration | Red intermitente y dos applies concurrentes no duplican efectos; migración conserva datos. | NO EJECUTADO | — |
| E2E-S5-025-01 | [US-025](../../user-stories/US-025.md) | e2e | Upgrade local desde la versión previa y ejecución de suite de caos en VM Windows/Linux. | NO EJECUTADO | — |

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

- El set de pruebas del sprint S5 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
