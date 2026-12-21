# Set de pruebas — Sprint S0

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-00.md](../../sprints/sprint-00.md)
- **Gate:** [sprint-00-gate.md](../../sprints/sprint-00-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-00.md](../../uat/sprint-00.md)

## 1. Resumen por set

| Set | Casos planificados | Ejecutados | PASS | FAIL | Evidencia |
|---|---|---|---|---|---|
| Smoke | 4 | 0 | 0 | 0 | — |
| Unit | 4 | 0 | 0 | 0 | — |
| Integration | 5 | 0 | 0 | 0 | — |
| E2E | 4 | 0 | 0 | 0 | — |

## 2. Casos planificados

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S0-001-01 | [US-001](../../user-stories/US-001.md) | smoke | Bootstrap local levanta PostgreSQL y el healthcheck de servicios base responde 200. | NO EJECUTADO | — |
| UNIT-S0-001-01 | [US-001](../../user-stories/US-001.md) | unit | El harness ejecuta un test de ejemplo y reporta resultado y cobertura. | NO EJECUTADO | — |
| INT-S0-001-01 | [US-001](../../user-stories/US-001.md) | integration | CI ejecuta migraciones contra PostgreSQL limpio y valida la conexión de la aplicación. | NO EJECUTADO | — |
| E2E-S0-001-01 | [US-001](../../user-stories/US-001.md) | e2e | Un PR de prueba recorre lint, unit, integration y smoke en verde. | NO EJECUTADO | — |
| SMK-S0-002-01 | [US-002](../../user-stories/US-002.md) | smoke | Base de datos arranca, migra y el healthcheck de la API confirma conexión con rol de aplicación. | NO EJECUTADO | — |
| UNIT-S0-002-01 | [US-002](../../user-stories/US-002.md) | unit | Validadores de contexto de tenant rechazan contexto vacío o inválido. | NO EJECUTADO | — |
| INT-S0-002-01 | [US-002](../../user-stories/US-002.md) | integration | Test RLS con dos tenants: CRUD permitido en propio tenant y denegado en el otro. | NO EJECUTADO | — |
| INT-S0-002-02 | [US-002](../../user-stories/US-002.md) | integration | Migración desde cero y upgrade desde la versión anterior producen el mismo esquema. | NO EJECUTADO | — |
| E2E-S0-002-01 | [US-002](../../user-stories/US-002.md) | e2e | Flujo API autenticado como usuario del tenant A no lista ni obtiene recursos del tenant B. | NO EJECUTADO | — |
| SMK-S0-003-01 | [US-003](../../user-stories/US-003.md) | smoke | Login de usuario demo y acceso a endpoint autenticado responden 200; sin token responde 401. | NO EJECUTADO | — |
| UNIT-S0-003-01 | [US-003](../../user-stories/US-003.md) | unit | Resolución de permisos efectivos para roles y ámbitos solapados. | NO EJECUTADO | — |
| INT-S0-003-01 | [US-003](../../user-stories/US-003.md) | integration | Usuario de cliente A no puede operar recursos de cliente B; admin de plataforma requiere contexto explícito. | NO EJECUTADO | — |
| E2E-S0-003-01 | [US-003](../../user-stories/US-003.md) | e2e | Login, cambio de contexto y logout desde la sesión de API/UI sin filtrar token. | NO EJECUTADO | — |
| SMK-S0-004-01 | [US-004](../../user-stories/US-004.md) | smoke | Validación de OpenAPI y contract tests corren en CI y pasan con el contrato actual. | NO EJECUTADO | — |
| UNIT-S0-004-01 | [US-004](../../user-stories/US-004.md) | unit | Validador detecta referencia rota, campo requerido ausente y enum inválido. | NO EJECUTADO | — |
| INT-S0-004-01 | [US-004](../../user-stories/US-004.md) | integration | Endpoints de enrolamiento/heartbeat responden conforme al esquema OpenAPI. | NO EJECUTADO | — |
| E2E-S0-004-01 | [US-004](../../user-stories/US-004.md) | e2e | Un PR con cambio incompatible en un campo requerido es rechazado por el contrato. | NO EJECUTADO | — |

## 3. Ejecución y evidencia

| Set | Comando/enlace | Commit | Entorno | Resultado | Conteo | Evidencia |
|---|---|---|---|---|---|---|
| Smoke | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/4 | — |
| Unit | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/4 | — |
| Integration | Pendiente (sin CI/implementación) | — | — | NO EJECUTADO | 0/5 | — |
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

- El set de pruebas del sprint S0 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
