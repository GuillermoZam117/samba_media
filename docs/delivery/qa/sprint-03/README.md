# Set de pruebas — Sprint S3

> **Estado de ejecución:** **NO EJECUTADO (0 pruebas)**.  
> **Motivo:** no existe código de aplicación, commit/rama, entorno staging/piloto ni pipeline ejecutado.  
> **Resultado para el gate:** set planificado pero **sin evidencia** — no cuenta como evidencia válida; gate RECHAZADO.

- **Sprint plan:** [sprint-03.md](../../sprints/sprint-03.md)
- **Gate:** [sprint-03-gate.md](../../sprints/sprint-03-gate.md)
- **Backlog:** [backlog.md](../../backlog.md)
- **UAT:** [uat/sprint-03.md](../../uat/sprint-03.md)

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
| SMK-S3-014-01 | [US-014](../../user-stories/US-014.md) | smoke | Crear perfil cliente y proyecto, resolver dispositivo y obtener configuración efectiva. | NO EJECUTADO | — |
| UNIT-S3-014-01 | [US-014](../../user-stories/US-014.md) | unit | Merge de escalares por especificidad; listas reemplazan salvo merge explícito. | NO EJECUTADO | — |
| INT-S3-014-01 | [US-014](../../user-stories/US-014.md) | integration | Override inválido conserva valor previo, registra advertencia y no rompe la resolución. | NO EJECUTADO | — |
| E2E-S3-014-01 | [US-014](../../user-stories/US-014.md) | e2e | Admin crea jerarquía de perfiles y consulta el perfil efectivo de un dispositivo. | NO EJECUTADO | — |
| SMK-S3-015-01 | [US-015](../../user-stories/US-015.md) | smoke | Subir una imagen, crear versión draft y obtener manifiesto firmado. | NO EJECUTADO | — |
| UNIT-S3-015-01 | [US-015](../../user-stories/US-015.md) | unit | Hash canónico estable y validación de tipo/tamaño/rutas. | NO EJECUTADO | — |
| INT-S3-015-01 | [US-015](../../user-stories/US-015.md) | integration | Manifiesto cambia al cambiar contenido; misma versión devuelve 304 con If-None-Match. | NO EJECUTADO | — |
| E2E-S3-015-01 | [US-015](../../user-stories/US-015.md) | e2e | Operador sube media, crea versión y el endpoint de manifiesto devuelve el paquete esperado. | NO EJECUTADO | — |
| SMK-S3-016-01 | [US-016](../../user-stories/US-016.md) | smoke | Publicar versión a un grupo de prueba y ver estado published. | NO EJECUTADO | — |
| UNIT-S3-016-01 | [US-016](../../user-stories/US-016.md) | unit | Comparación de versiones semver y selección de dispositivos compatibles. | NO EJECUTADO | — |
| INT-S3-016-01 | [US-016](../../user-stories/US-016.md) | integration | Dispositivo con versión menor es saltado y reportado; rollback devuelve versión previa. | NO EJECUTADO | — |
| E2E-S3-016-01 | [US-016](../../user-stories/US-016.md) | e2e | Admin publica, pausa y hace rollback; el estado y la auditoría reflejan cada paso. | NO EJECUTADO | — |
| SMK-S3-017-01 | [US-017](../../user-stories/US-017.md) | smoke | Operador abre panel de contenido y ve perfiles y medios. | NO EJECUTADO | — |
| UNIT-S3-017-01 | [US-017](../../user-stories/US-017.md) | unit | Validación de formularios de perfil/playlist y orden de items. | NO EJECUTADO | — |
| INT-S3-017-01 | [US-017](../../user-stories/US-017.md) | integration | Subida de media y creación de versión se reflejan en el panel sin recargar. | NO EJECUTADO | — |
| E2E-S3-017-01 | [US-017](../../user-stories/US-017.md) | e2e | Crear perfil, subir imagen, ordenar playlist, previsualizar, publicar y hacer rollback. | NO EJECUTADO | — |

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

- El set de pruebas del sprint S3 está **planificado** pero **no ejecutado**.
- Faltan smoke, unit, integration, e2e y cobertura; no existe evidencia reproducible.
- El gate del sprint se **RECHAZA**; no se admiten waivers para smoke rojo/ausente ni pruebas pendientes.
