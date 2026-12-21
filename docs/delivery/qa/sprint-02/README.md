# Set de pruebas — Sprint S2

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-02.md](../../sprints/sprint-02.md)
- **Gate:** [sprint-02-gate.md](../../sprints/sprint-02-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-02.md](../../uat/sprint-02.md)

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
| SMK-S2-010-01 | [US-010](../../user-stories/US-010.md) | smoke | Superadmin inicia sesión, ve la flota global y cambia de contexto sin errores. | NO EJECUTADO | — |
| UNIT-S2-010-01 | [US-010](../../user-stories/US-010.md) | unit | Validación de contexto obligatorio para operaciones de tenant. | NO EJECUTADO | — |
| INT-S2-010-01 | [US-010](../../user-stories/US-010.md) | integration | Consultas con contexto de cliente A no devuelven recursos de cliente B. | NO EJECUTADO | — |
| E2E-S2-010-01 | [US-010](../../user-stories/US-010.md) | e2e | Superadmin cambia de cliente, ve sus dispositivos y el cambio aparece en auditoría. | NO EJECUTADO | — |
| SMK-S2-011-01 | [US-011](../../user-stories/US-011.md) | smoke | Admin de cliente inicia sesión y ve su consola con proyectos y dispositivos. | NO EJECUTADO | — |
| UNIT-S2-011-01 | [US-011](../../user-stories/US-011.md) | unit | Resolución de permisos para operador, técnico, admin y auditor en su ámbito. | NO EJECUTADO | — |
| INT-S2-011-01 | [US-011](../../user-stories/US-011.md) | integration | Admin de cliente A no puede leer ni modificar recursos de cliente B; operador no puede gestionar usuarios. | NO EJECUTADO | — |
| E2E-S2-011-01 | [US-011](../../user-stories/US-011.md) | e2e | Admin crea proyecto/sitio, invita operador, operador envía comando permitido y ve resultado. | NO EJECUTADO | — |
| SMK-S2-012-01 | [US-012](../../user-stories/US-012.md) | smoke | Crear grupo, seleccionar dos dispositivos y enviar screenshot masivo con resultado por dispositivo. | NO EJECUTADO | — |
| UNIT-S2-012-01 | [US-012](../../user-stories/US-012.md) | unit | Expansión de targets elimina duplicados y respeta filtros de tenant/permiso. | NO EJECUTADO | — |
| INT-S2-012-01 | [US-012](../../user-stories/US-012.md) | integration | Si un dispositivo falla o está offline, los demás reciben el comando y el fallo queda reportado sin reintento infinito. | NO EJECUTADO | — |
| E2E-S2-012-01 | [US-012](../../user-stories/US-012.md) | e2e | Operador lanza acción masiva, ve progreso por dispositivo y descarga auditoría filtrada. | NO EJECUTADO | — |
| SMK-S2-013-01 | [US-013](../../user-stories/US-013.md) | smoke | Bootstrapper en VM Windows/Linux termina con resumen de estado y reporte al central. | NO EJECUTADO | — |
| UNIT-S2-013-01 | [US-013](../../user-stories/US-013.md) | unit | Validación de parámetros/secretos y funciones de verificación de servicios. | NO EJECUTADO | — |
| INT-S2-013-01 | [US-013](../../user-stories/US-013.md) | integration | Reejecutar bootstrapper no duplica usuario/servicio; fallo de un paso deja diagnóstico sin abrir puertos. | NO EJECUTADO | — |
| E2E-S2-013-01 | [US-013](../../user-stories/US-013.md) | e2e | Desde un PC de soporte se entra por SSH/RDP usando IP Tailscale y el firewall no expone puertos públicos. | NO EJECUTADO | — |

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

- El set de pruebas del sprint S2 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
