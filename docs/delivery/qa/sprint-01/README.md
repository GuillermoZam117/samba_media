# Set de pruebas — Sprint S1

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-01.md](../../sprints/sprint-01.md)
- **Gate:** [sprint-01-gate.md](../../sprints/sprint-01-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-01.md](../../uat/sprint-01.md)

## 1. Resumen por set

| Set | Casos planificados | Ejecutados | PASS | FAIL | Evidencia |
|---|---|---|---|---|---|
| Smoke | 5 | 0 | 0 | 0 | — |
| Unit | 5 | 0 | 0 | 0 | — |
| Integration | 6 | 0 | 0 | 0 | — |
| E2E | 5 | 0 | 0 | 0 | — |

## 2. Casos planificados

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S1-005-01 | [US-005](../../user-stories/US-005.md) | smoke | Crear enrolamiento y canjearlo con un cliente de prueba devuelve token y dispositivo. | NO EJECUTADO | — |
| UNIT-S1-005-01 | [US-005](../../user-stories/US-005.md) | unit | Generador de códigos usa entropía suficiente; hash y comparación en tiempo constante. | NO EJECUTADO | — |
| INT-S1-005-01 | [US-005](../../user-stories/US-005.md) | integration | Código vencido, reutilizado y con intentos agotados devuelve 4xx; el dispositivo no se duplica. | NO EJECUTADO | — |
| E2E-S1-005-01 | [US-005](../../user-stories/US-005.md) | e2e | Admin crea código, dispositivo se enrola y el heartbeat inicial autentica con el token emitido. | NO EJECUTADO | — |
| SMK-S1-006-01 | [US-006](../../user-stories/US-006.md) | smoke | Agente instalado en VM Windows/Linux arranca como servicio y el heartbeat es aceptado por la API. | NO EJECUTADO | — |
| UNIT-S1-006-01 | [US-006](../../user-stories/US-006.md) | unit | Backoff exponencial con tope, jitter dentro de rango y parseo de configuración. | NO EJECUTADO | — |
| INT-S1-006-01 | [US-006](../../user-stories/US-006.md) | integration | Heartbeat actualiza last_seen y estado online; sin heartbeat pasa a stale/offline según umbral. | NO EJECUTADO | — |
| E2E-S1-006-01 | [US-006](../../user-stories/US-006.md) | e2e | Enrolar agente, cortar red, reconectar y reiniciar el equipo: la identidad se conserva y el heartbeat se reanuda. | NO EJECUTADO | — |
| SMK-S1-007-01 | [US-007](../../user-stories/US-007.md) | smoke | Crear comando permitido, el agente lo recibe, ackea y reporta SUCCEEDED. | NO EJECUTADO | — |
| UNIT-S1-007-01 | [US-007](../../user-stories/US-007.md) | unit | JSON canónico estable; firma válida aceptada y firma alterada rechazada; idempotencia por command_id. | NO EJECUTADO | — |
| INT-S1-007-01 | [US-007](../../user-stories/US-007.md) | integration | Dos workers/agentes compiten por el mismo comando: solo uno lo ejecuta y el otro recibe DUPLICADO/EN_PROCESO. | NO EJECUTADO | — |
| INT-S1-007-02 | [US-007](../../user-stories/US-007.md) | integration | Comando vencido o cancelado no se despacha y queda auditado. | NO EJECUTADO | — |
| E2E-S1-007-01 | [US-007](../../user-stories/US-007.md) | e2e | Operador envía screenshot firmado, el agente lo ejecuta, el resultado aparece en el panel y en auditoría. | NO EJECUTADO | — |
| SMK-S1-008-01 | [US-008](../../user-stories/US-008.md) | smoke | Screenshot en VM Windows con sesión y en Linux X11 devuelve imagen válida. | NO EJECUTADO | — |
| UNIT-S1-008-01 | [US-008](../../user-stories/US-008.md) | unit | Detección de capability screenshot/reboot y validación de parámetros. | NO EJECUTADO | — |
| INT-S1-008-01 | [US-008](../../user-stories/US-008.md) | integration | Comando screenshot sin display devuelve FAILED con error claro y no deja el comando colgado. | NO EJECUTADO | — |
| E2E-S1-008-01 | [US-008](../../user-stories/US-008.md) | e2e | Reboot en VM: comando pasa a RUNNING, dispositivo queda offline y al volver reporta SUCCEEDED/VERIFIED. | NO EJECUTADO | — |
| SMK-S1-009-01 | [US-009](../../user-stories/US-009.md) | smoke | Login, abrir lista de dispositivos y ver el dispositivo del piloto en estado online. | NO EJECUTADO | — |
| UNIT-S1-009-01 | [US-009](../../user-stories/US-009.md) | unit | Cálculo de estado con umbrales normal/crítico e histéresis. | NO EJECUTADO | — |
| INT-S1-009-01 | [US-009](../../user-stories/US-009.md) | integration | Heartbeat actualiza last_seen; al dejar de recibir pasa a stale y luego offline según configuración. | NO EJECUTADO | — |
| E2E-S1-009-01 | [US-009](../../user-stories/US-009.md) | e2e | Flujo operador: login → dispositivo → detalle → enviar screenshot → ver resultado y auditoría. | NO EJECUTADO | — |

## 3. Ejecución y evidencia

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/5 | — |
| Unit | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/5 | — |
| Integration | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/6 | — |
| E2E | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/5 | — |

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

- El set de pruebas del sprint S1 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
