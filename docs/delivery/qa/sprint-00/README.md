# Set de pruebas — Sprint S0

> **Estado:** **EJECUTADO Y EN VERDE** (local, 2026-12-22, commit `390ec4dddbfab5951f245f15563f336adf323e60`).
> **Gate:** **APROBADO** por aprobación explícita del sponsor/owner (equipo unipersonal, `docs/delivery/README.md` §7) — ver [sprint-00-gate.md](../../sprints/sprint-00-gate.md).

- **Sprint plan:** [sprint-00.md](../../sprints/sprint-00.md)
- **Gate:** [sprint-00-gate.md](../../sprints/sprint-00-gate.md)
- **UAT:** [uat/sprint-00.md](../../uat/sprint-00.md)
- **Evidencia cruda:** [evidence/sprint-00/RESULTS.md](../../evidence/sprint-00/RESULTS.md)

## 1. Resumen por set

| Set | Casos planificados | Ejecutados | PASS | FAIL | Evidencia |
|---|---|---|---|---|---|
| Smoke | 4 | 4 | 4 | 0 | `make smoke` (`28` aserciones) + `scripts/e2e-s0.sh` |
| Unit | 4 | 4 | 4 | 0 | `go test -count=1 ./...` + `go run ./cmd/openapi-check` |
| Integration | 5 | 5 | 5 | 0 | `go test -tags=integration -p 1 -count=1 ./...` |
| E2E | 4 | 4 | 4 | 0 | `./scripts/e2e-s0.sh` (`PASS=12 FAIL=0`) |

## 2. Casos planificados y resultado

| ID | Historia | Set | Caso | Estado | Evidencia |
|---|---|---|---|---|---|
| SMK-S0-001-01 | [US-001](../../user-stories/US-001.md) | smoke | Bootstrap local levanta PostgreSQL y healthcheck responde 200. | PASS | `make smoke`: `healthz 200` / `readyz 200` |
| UNIT-S0-001-01 | [US-001](../../user-stories/US-001.md) | unit | El harness ejecuta tests y reporta cobertura. | PASS | `go test ./...`; `make test-cover` (39.4% total) |
| INT-S0-001-01 | [US-001](../../user-stories/US-001.md) | integration | Migraciones contra PostgreSQL limpio y conexión app. | PASS | `db/migrations` integration; `make smoke` readyz `samba_app` |
| E2E-S0-001-01 | [US-001](../../user-stories/US-001.md) | e2e | Pipeline lint+unit+integration+smoke en verde. | PASS (local; CI workflow restaurado) | `scripts/e2e-s0.sh` E2E-S0-001-01 → `ci-local.sh`; `.github/workflows/ci.yml` |
| SMK-S0-002-01 | [US-002](../../user-stories/US-002.md) | smoke | DB arranca, migra y healthcheck con rol app. | PASS | `make smoke`: `readyz database/role = ready:ok:samba_app` |
| UNIT-S0-002-01 | [US-002](../../user-stories/US-002.md) | unit | Validadores de tenant rechazan contexto vacío/inválido. | PASS | `internal/tenant` tests (cobertura 100%) |
| INT-S0-002-01 | [US-002](../../user-stories/US-002.md) | integration | RLS dos tenants: CRUD propio sí, otro no. | PASS | `internal/store` + `internal/httpapi` integration (cobertura store 87.0%) |
| INT-S0-002-02 | [US-002](../../user-stories/US-002.md) | integration | Migración limpia y upgrade terminan igual. | PASS | `db/migrations/integration_test.go` (`go test -tags=integration`) |
| E2E-S0-002-01 | [US-002](../../user-stories/US-002.md) | e2e | Usuario tenant A no lista ni obtiene recursos tenant B. | PASS | `scripts/e2e-s0.sh` E2E-S0-002-01 (404 cross-tenant) |
| SMK-S0-003-01 | [US-003](../../user-stories/US-003.md) | smoke | Login demo + endpoint autenticado 200; sin token 401. | PASS | `make smoke`: login/me 200, me sin token 401 |
| UNIT-S0-003-01 | [US-003](../../user-stories/US-003.md) | unit | Resolución de permisos roles/ámbitos solapados. | PASS | `internal/auth/rbac_test.go` (cobertura auth 92.5%) |
| INT-S0-003-01 | [US-003](../../user-stories/US-003.md) | integration | Usuario A no opera recursos B; platform admin requiere contexto. | PASS | `internal/httpapi/integration_test.go` |
| E2E-S0-003-01 | [US-003](../../user-stories/US-003.md) | e2e | Login, contexto, logout sin filtrar token. | PASS | `scripts/e2e-s0.sh` E2E-S0-003-01 (token revocado 401, sin fuga) |
| SMK-S0-004-01 | [US-004](../../user-stories/US-004.md) | smoke | Validación OpenAPI y contract tests pasan. | PASS | `make smoke` OpenAPI + integration contract tests |
| UNIT-S0-004-01 | [US-004](../../user-stories/US-004.md) | unit | Validador detecta ref rota, requerido ausente y enum inválido. | PASS | `openapi/contract_test.go` (cobertura openapi 82.5%) |
| INT-S0-004-01 | [US-004](../../user-stories/US-004.md) | integration | Endpoints enrolamiento/heartbeat cumplen OpenAPI. | PASS | `internal/httpapi/contract_integration_test.go` + integration enrol/heartbeat |
| E2E-S0-004-01 | [US-004](../../user-stories/US-004.md) | e2e | Spec con requerido incompatible se rechaza con explicación. | PASS | `scripts/e2e-s0.sh` E2E-S0-004-01 (`required property became optional`) |

## 3. Ejecución y evidencia

| Set | Comando | Commit | Entorno | Resultado | Conteo |
|---|---|---|---|---|---|
| Lint/vet | `make lint` (`gofmt` + `go vet ./...` + `go vet -tags=integration ./...`) | `390ec4d` | local Linux | PASS | — |
| OpenAPI | `make openapi` (`go run ./cmd/openapi-check`) | `390ec4d` | local | PASS | openapi=3.1.0, paths=28, schemas=49, breaking=0 |
| Unit | `go test -count=1 ./...` | `390ec4d` | local | PASS | 12 paquetes ok |
| Integration/contract | `go test -tags=integration -p 1 -count=1 ./...` | `390ec4d` | PostgreSQL 16 local `127.0.0.1:55432` | PASS | 12 paquetes ok |
| Smoke | `make smoke` | `390ec4d` | API local `127.0.0.1:18081` + PostgreSQL dev | PASS | 28/28 |
| E2E | `./scripts/e2e-s0.sh` | `390ec4d` | local + API local | PASS | 12/12 aserciones (4 casos) |
| CI PR | `.github/workflows/ci.yml` (lint, OpenAPI, unit, integration+smoke) | `390ec4d` | GitHub Actions | Configurado; ejecución real pendiente al subir rama/PR | — |

## 4. Criterios de aceptación del set

- [x] Smoke 100% verde, reproducible, < 15 min, con comando/commit/entorno/fecha.
- [x] Unit 100% verde; cobertura de paquetes críticos ≥ 75% (auth 92.5%, tenant 100%, store 87.0%, httpapi 80.0%, openapi 82.5%); código nuevo de S0 son tests/scripts/CI (sin lógica de producción nueva), umbral ≥ 80% sobre lógica nueva: N/A.
- [x] Integration 100% verde; sin mocks de DB en rutas críticas.
- [x] E2E de flujos críticos S0 verde (pipeline local, aislamiento, auth/logout, contrato incompatible).
- [x] Fallos intermitentes registrados y corregidos (ninguno en la ejecución final).
- [x] Evidencia con commit, entorno, fecha y responsable.

## 4.1 Cobertura final (`make test-cover`, commit `390ec4d`)

| Paquete | Cobertura |
|---|---|
| internal/tenant | 100.0% |
| internal/auth | 92.5% |
| internal/store | 87.0% |
| openapi | 82.5% |
| internal/config | 80.0% |
| internal/httpapi | 80.0% |
| internal/seed | 77.9% |
| db/migrations | 75.4% |
| internal/testdb | 71.4% |
| cmd/openapi-check | 54.8% |
| cmd/migrate | 31.7% |
| cmd/api | 18.4% |
| cmd/seed / pkg/openapiclient | 0.0% |
| **Total (`go tool cover -func`)** | **39.4%** |

`cmd/*` y el cliente generado no se instrumentan con tests propios; el total no se usa como
criterio de aceptación del sprint. Deuda P2 registrada para S1: cubrir `cmd/seed` y ampliar
`cmd/api` cuando se añada el agente.

## 5. Defectos

- **Corregido en cierre S0:** CI de GitHub Actions eliminado por error → restaurado en `390ec4d`.
- **Corregido en cierre S0:** evidencia obsoleta/contradictoria y E2E-003 sin invalidación de token → evidencia regenerada y script reforzado.
- Sin P0/P1/P2 abiertos que bloqueen S0.

## 6. Conclusión para el gate

Smoke, unit, integration/contract y E2E S0 ejecutados en verde en `390ec4d` con evidencia
reproducible. UAT local ejecutada y aprobada por el sponsor (`uat/sprint-00.md`). **Gate S0: APROBADO.**
