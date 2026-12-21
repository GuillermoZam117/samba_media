# Delivery, calidad y Sprint Gate

- Estado: **regla obligatoria del repositorio**.
- Aplica a: todos los sprints, demos, pilotos, releases y hotfixes.
- Autoridad: Product Owner (PO), Tech Lead y QA. La aprobación se registra en
  [`SPRINT_GATE_CHECKLIST.md`](./SPRINT_GATE_CHECKLIST.md).

## 1. Regla

**Un sprint no se cierra ni se pasa al siguiente hasta que el Sprint Gate esté aprobado.** No se
inicia planificación/ejecución del sprint N+1, no se despliega a producción, no se declara
demo/release y ninguna historia se marca `Done` mientras el gate del sprint N esté pendiente o
rechazado. Staging solo se usa para validación/UAT; no cuenta como release.

El gate es binario: **APROBADO** o **RECHAZADO**. "Aprobado con pendientes" no existe; si hay un
pendiente, se registra como waiver aprobado o el gate se rechaza.

## 2. Artefactos obligatorios por sprint

El repo debe contener estos artefactos o enlaces estables a ellos (Jira/Notion/Drive con acceso
verificable). La evidencia de ejecución debe ser reproducible.

| # | Artefacto | Contenido mínimo | Responsable | Aprueba |
|---|---|---|---|---|
| 1 | **Backlog** | Épicas, historias, prioridad, estado, dependencias y criterio de valor | PO | PO |
| 2 | **Sprint plan** | Objetivo, alcance, capacidad, calendario, dependencias, riesgos, buffer y plan de pruebas | PO + Tech Lead | PO + Tech Lead |
| 3 | **User stories** | ID, persona, necesidad, valor, criterios de aceptación, NFRs, dependencias, diseño/contrato y enfoque de prueba | PO | PO + Tech Lead |
| 4 | **Tasks por historia** | Responsable, estimación, estado, dependencias y tareas de prueba | Tech Lead | Tech Lead |
| 5 | **DoR** | Checklist firmado por historia antes de entrar a desarrollo | PO + Tech Lead | PO + Tech Lead |
| 6 | **DoD** | Checklist firmado por historia antes de considerarla terminada | Tech Lead + QA | Tech Lead + QA |
| 7 | **Set de pruebas** | Plan y ejecución de smoke, unit, integration y e2e, con resultados y evidencia | QA | QA |
| 8 | **Lista de UAT** | Casos, datos, entorno, resultado, defectos y firma del PO/cliente | PO | PO/cliente |

Ubicación canónica sugerida (si se usa otra herramienta, enlazar desde aquí):

```text
docs/delivery/
  backlog.md
  sprints/sprint-<NN>.md
  user-stories/US-<NNN>.md
  qa/sprint-<NN>/
  uat/sprint-<NN>.md
  SPRINT_GATE_CHECKLIST.md
```

## 3. Ciclo de una historia

```text
Backlog -> Ready (DoR) -> In progress -> In review -> Verified (DoD)
        -> UAT -> Done (Sprint Gate aprobado)
```

- `Ready`: cumple DoR y está comprometida en el sprint plan.
- `In review`: code review y pruebas automatizadas en curso.
- `Verified`: cumple DoD y tiene evidencia de smoke/unit/integration/e2e.
- `UAT`: el PO/cliente valida los criterios de aceptación en un entorno representativo.
- `Done`: solo después de aprobar el Sprint Gate. Antes de eso el estado máximo es `UAT`.

## 4. Definition of Ready (DoR) — mínimo obligatorio

Una historia no entra a un sprint si falta cualquiera de estos puntos:

- [ ] ID, título y descripción con persona, necesidad y valor.
- [ ] Criterios de aceptación en formato Given/When/Then, verificables y sin ambigüedad.
- [ ] Alcance y fuera de alcance explícitos.
- [ ] Diseño/UX o contrato de API/esquema enlazado (si aplica).
- [ ] Dependencias internas/externas identificadas y sin bloqueos abiertos.
- [ ] Requisitos no funcionales: seguridad, rendimiento, accesibilidad, observabilidad y auditoría
      cuando aplique.
- [ ] Enfoque de prueba definido (unit/integration/e2e/UAT) y datos de prueba disponibles.
- [ ] Impacto en datos/migraciones/rollback analizado.
- [ ] Estimación acordada y tareas creadas.
- [ ] Casos de UAT identificados y stakeholder disponible para firmar.
- [ ] La historia cabe en el sprint o está dividida.

## 5. Definition of Done (DoD) — mínimo obligatorio

Una historia no se considera terminada si falta cualquiera de estos puntos:

- [ ] Todos los criterios de aceptación se cumplen y se demostraron.
- [ ] Code review aprobado por alguien distinto de quien implementó.
- [ ] Unit tests añadidos/actualizados y verdes.
- [ ] Integration tests verdes (DB/API/contratos/cola según aplique).
- [ ] E2E del flujo afectado verde; smoke del entorno verde.
- [ ] Sin defectos P0/P1 abiertos; P2 con triage y aceptación explícita.
- [ ] Seguridad revisada: authz/tenant, validación de entrada, secretos, dependencias.
- [ ] Observabilidad y auditoría: logs, métricas, alertas y eventos de auditoría.
- [ ] Documentación, OpenAPI, esquema y migraciones actualizados en el mismo cambio.
- [ ] Migración y rollback probados cuando hay cambios de datos o despliegue.
- [ ] Desplegado en staging y listo para UAT (casos, datos y entorno preparados).
- [ ] Release notes/changelog y feature flag (si aplica).
- [ ] Sin `TODO` oculto ni deuda crítica sin historia de seguimiento.

## 6. Set de pruebas obligatorio

| Set | Qué cubre | Cuándo se ejecuta | Criterio de aceptación | Evidencia |
|---|---|---|---|---|
| **Smoke** | Rutas críticas: login, enrolamiento, heartbeat, publicar contenido, comando, health, rollback | Cada build/PR a `main` y cada despliegue | 100% verde; duración objetivo < 15 min; determinista | Reporte CI con commit, entorno y timestamp |
| **Unit** | Lógica aislada, validaciones, cálculos, máquinas de estado | Cada PR | 100% verde; cobertura de código nuevo/modificado ≥ 80% (o umbral acordado en el sprint plan, nunca menor sin waiver) | Reporte con cobertura |
| **Integration** | PostgreSQL/RLS, API/contratos, colas/outbox, migraciones, auth | Cada PR o nightly | 100% verde; sin mocks de DB en rutas críticas | Reporte con contenedor/entorno y logs |
| **E2E** | Flujos de usuario reales: enrolar, asignar, publicar, reproducir, comando, offline/reconexión, rollback | Pre-merge/nightly y staging | Flujos críticos verdes; fallos no bloqueantes con waiver | Video/screenshots/traza y reporte |
| **UAT** | Criterios de aceptación de negocio, usabilidad y operación | Antes de cerrar el sprint, en staging | Todos los casos ejecutados; PO/cliente firma | Checklist UAT firmada + defectos |

Reglas adicionales:

- Un test que no se puede reproducir no cuenta como evidencia.
- No se acepta "probado manualmente" en lugar de unit/integration/e2e cuando el flujo es
  automatizable.
- Los fallos intermitentes se registran y se corrigen; no se ignoran como "flaky".
- Todo bug encontrado en UAT se registra con severidad y dueño; P0/P1 bloquea el gate.

## 7. Aprobaciones del Sprint Gate

| Rol | Aprueba | No puede aprobar |
|---|---|---|
| **Product Owner** | Backlog, objetivo/alcance, criterios de aceptación, DoR (con Tech Lead), UAT | Su propia implementación |
| **Tech Lead** | DoR (con PO), DoD, arquitectura, calidad, estrategia de pruebas, rollback | Su propia implementación |
| **QA** | Evidencia de smoke/unit/integration/e2e, estado de defectos | Una historia sin evidencia reproducible |
| **Seguridad/Ops** | Solo si hay auth, secretos, infraestructura, migraciones o comandos de dispositivo | — |

La persona que implementa una historia no puede aprobar su propio DoD ni su UAT. Si el equipo es
de una sola persona, el gate requiere revisión externa o aprobación explícita del sponsor.

## 8. Evidencia

Cada aprobación debe incluir:

- commit SHA y rama;
- entorno (local/staging/piloto);
- comando o enlace al pipeline;
- fecha/hora y responsable;
- resultado (pass/fail/skip) y conteos;
- artefactos: logs, reportes, screenshots/video, resultados de UAT;
- defectos abiertos con severidad y enlace;
- waivers con motivo, impacto, mitigación y fecha de expiración.

## 9. Waivers

Un waiver solo aplica a ítems no críticos y debe registrarse en el checklist con:

- ítem y motivo;
- impacto y mitigación;
- responsable;
- fecha de expiración (máximo un sprint);
- historia de seguimiento para cerrarlo;
- aprobación de PO + Tech Lead + QA.

**No se puede waiverizar:** P0/P1, smoke rojo, fallo de seguridad, pérdida/corrupción de datos,
criterios de aceptación incumplidos ni UAT de una historia con impacto directo en cliente.

## 10. Gate rechazado

Si el gate se rechaza:

1. El sprint queda en estado `Gate pendiente` o `Rechazado`; no se inicia el siguiente.
2. Las historias no pasan de `UAT`; no se marcan `Done`.
3. Se corrige dentro del sprint o se renegocia alcance con el PO.
4. Se vuelve a ejecutar el checklist completo.
5. Solo con el gate aprobado se hace la retro, se cierra el sprint y se planifica el siguiente.

El trabajo de corrección no se compensa con capacidad del sprint siguiente ni se oculta en un
"hotfix" sin pruebas. El bloqueo de despliegue aplica a producción/release; staging sigue disponible
para correcciones y UAT.

## 11. Hotfixes y excepciones

Un hotfix de producción puede saltarse la planificación normal, pero **no el gate**. Como mínimo:

- smoke + unit/integration del área afectada;
- revisión de seguridad y rollback;
- UAT acelerada del PO/cliente;
- checklist de gate abreviado, firmado por PO + Tech Lead + QA;
- postmortem y prueba de regresión en el siguiente sprint.

## 12. Plantilla

Usar [`SPRINT_GATE_CHECKLIST.md`](./SPRINT_GATE_CHECKLIST.md) una vez por sprint, con una copia en
`docs/delivery/sprints/sprint-<NN>-gate.md` o enlace al sistema de gestión. Sin checklist firmado
no hay aprobación.
