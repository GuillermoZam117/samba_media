# Samba Media

Plataforma multi-tenant para administrar pantallas/dispositivos de negocio (signage,
menú digital), agente de sistema operativo y kiosco satélite de SambaPOS.

> **Regla de entrega obligatoria (Sprint Gate):** ningún sprint se cierra, acepta ni pasa
> al siguiente hasta que el Sprint Gate esté aprobado por Product Owner, Tech Lead y QA con
> todos sus artefactos (backlog, sprint plan, user stories, tasks, DoR, DoD, set
> smoke/unit/integration/e2e ejecutado con evidencia y UAT firmada). Ver
> [`AGENTS.md`](AGENTS.md), [`docs/delivery/README.md`](docs/delivery/README.md) y
> [`docs/delivery/SPRINT_GATE_CHECKLIST.md`](docs/delivery/SPRINT_GATE_CHECKLIST.md).

## Estado actual

- **Sprint S0 (Fundación, contratos y CI):** **CERRADO — gate APROBADO** (2026-12-22,
  aprobación explícita del sponsor/owner; equipo unipersonal). Evidencia:
  [`docs/delivery/evidence/sprint-00/RESULTS.md`](docs/delivery/evidence/sprint-00/RESULTS.md)
  y [`docs/delivery/sprints/sprint-00-gate.md`](docs/delivery/sprints/sprint-00-gate.md).
- **Sprint S1 (Enrolamiento, agente mínimo y comandos firmados):** **EN CURSO**; gate S1
  aún no evaluado/aprobado y ninguna historia de S1 está `Done`.
  - US-005: enrolamiento one-time, hash de códigos/tokens, rate limit, canje atómico y
    auditoría implementados y probados.
  - US-006: agente mínimo Go (`agent/cmd/samba-agent`) con enrolamiento, identidad
    persistente (`0600`), journal append-only, heartbeat con jitter/backoff y build
    cruzado Linux/Windows; pendiente servicio instalado/SQLite local.
  - US-006/US-009: sweeper de liveness `online/stale/offline` con umbrales/histéresis y
    migración `0003`; pendiente UI de panel y comandos firmados.
  - Pendientes principales de S1: US-007 (comandos firmados/outbox),
    US-008 (`screenshot`/`reboot`), US-009 (UI/panel) y UAT/piloto.
- **Sprints S2–S8:** planificados en el backlog, **no iniciados**; bloqueados hasta
  aprobar el gate de S1.
- **Pendiente:** comandos/OS agent completo (`agent/`), consola admin (`admin/`) y player
  web (`player/`) — `admin/` y `player/` siguen como placeholders.
- **Nota:** [`docs/delivery/AUDIT_REPORT.md`](docs/delivery/AUDIT_REPORT.md) es la
  auditoría histórica del 2026-12-20; el estado vigente está en los gates de cada sprint.

## Estructura del repositorio

```text
.
├── AGENTS.md                  # Reglas del repo (Sprint Gate obligatorio)
├── cmd/
│   ├── api/                   # Servidor HTTP de la API
│   ├── migrate/               # Runner de migraciones embebidas + EnsureAppLogin
│   ├── seed/                  # Seed determinista de desarrollo/UAT
│   └── openapi-check/         # Validación de OpenAPI, ejemplos y baseline
├── db/migrations/             # Migraciones SQL embebidas (0001–0003) y runner Go
├── internal/
│   ├── auth/                  # JWT, TOTP MFA, hashing de contraseñas/secretos
│   ├── config/                # Configuración por entorno
│   ├── httpapi/               # Router, middlewares, handlers y contract tests
│   ├── liveness/              # Clasificación online/stale/offline con histéresis
│   ├── seed/                  # Fixtures deterministas (2 tenants)
│   ├── store/                 # Persistencia pgx con transacciones tenant-scoped
│   ├── tenant/                # Contexto de tenant/rol/ámbito y permisos
│   └── testdb/                # DB temporal para tests integration
├── openapi/                   # Contrato v1.yaml, baseline y loader/validador
├── pkg/openapiclient/         # Cliente Go tipado generado (oapi-codegen)
├── deploy/compose/            # Compose de desarrollo (PostgreSQL 16 + API opcional)
├── docs/                      # Arquitectura, ADRs, delivery/backlog, QA, UAT, gates
├── scripts/                   # bootstrap, dev-api, generate, smoke, validate
├── agent/                     # Agente Go mínimo (US-006): enrolamiento y heartbeat
├── admin/ player/             # Placeholders (sprints posteriores)
├── references/                # Clones upstream solo lectura (ignorado por Git)
├── Dockerfile                 # Imagen multi-stage de la API
├── .github/workflows/ci.yml   # CI: lint, vet, OpenAPI, unit, integration + smoke
└── scripts/ci-local.sh        # Equivalente local del pipeline CI
```

## Requisitos

- Go **>= 1.26** (el repo fija `go 1.26.0`).
- Docker + Docker Compose v2 (para PostgreSQL local y smoke).
- `curl` y `jq` (script de smoke).
- Opcional: `oapi-codegen` v2.9.0 (se invoca vía `go run`, no requiere instalación global).

## Inicio rápido (desarrollo local)

```bash
cp .env.example .env        # opcional: valores por defecto de dev ya funcionan
make bootstrap              # PostgreSQL 127.0.0.1:55432 + migraciones + samba_app + seed
make validate               # gofmt + go vet + OpenAPI + unit + integration/contract
make smoke                  # smoke HTTP contra la API local (auto-arranca en 127.0.0.1:18081)
```

`make bootstrap` solo gestiona el proyecto Compose `samba-media-dev` y publica PostgreSQL
en loopback (`127.0.0.1:55432`); no toca contenedores de otros proyectos.

Para ejecutar la API manualmente:

```bash
make api                    # 127.0.0.1:18081 usando el rol samba_app (RLS activo)
curl -s http://127.0.0.1:18081/healthz
curl -s http://127.0.0.1:18081/readyz
```

## Comandos principales

| Comando | Descripción |
|---|---|
| `make bootstrap` | Levanta PostgreSQL dev, aplica migraciones, habilita login `samba_app` y siembra datos demo. |
| `make api` | Ejecuta la API en `127.0.0.1:18081` con `DATABASE_URL` del rol `samba_app`. |
| `make migrate` / `make migrate-status` | Aplica migraciones / consulta versión actual y última. |
| `make seed` | Aplica seed determinista (rechaza `APP_ENV=production`). |
| `make build` | Compila `bin/api`, `bin/migrate`, `bin/seed`, `bin/openapi-check`, `bin/samba-agent`. |
| `make test` | Tests unitarios (sin base de datos). |
| `make test-integration` | Tests integration + contract contra PostgreSQL real (`-p 1`). |
| `make test-cover` | Todos los tests con perfil de cobertura. |
| `make lint` | Verifica `gofmt` y `go vet` (incluye build tag `integration`). |
| `make openapi` | Valida `openapi/v1.yaml`, ejemplos y compatibilidad con baseline. |
| `make generate` | Regenera `pkg/openapiclient/client.gen.go` y valida el contrato. |
| `make smoke` | Ejecuta smoke HTTP (auto-arranca la API si no está levantada). |
| `make validate` | Validación completa local. |

## API y contrato

- Contrato fuente: [`openapi/v1.yaml`](openapi/v1.yaml) (OpenAPI 3.1.0, 28 paths, 49
  schemas). Baseline de compatibilidad: [`openapi/v1.baseline.yaml`](openapi/v1.baseline.yaml).
- Cliente Go tipado generado: [`pkg/openapiclient/client.gen.go`](pkg/openapiclient/client.gen.go)
  (config en [`oapi-codegen.yaml`](oapi-codegen.yaml)).
- Superficie S0:
  - Salud: `GET /healthz`, `GET /readyz` (raíz, fuera de `/v1`).
  - Auth: `POST /v1/auth/login`, `/auth/mfa/verify`, `/auth/refresh`, `/auth/logout`,
    `/auth/context`, `GET /v1/auth/me`.
  - Tenancy: `/v1/clients` (solo platform admin), `/v1/projects`, `/v1/sites`, `/v1/devices`,
    `/v1/users`, `/v1/users/{userId}/memberships`.
  - Dispositivos: `POST /v1/enrollments`, `POST /v1/device/enroll`,
    `POST /v1/device/heartbeat`.
- Errores estructurados (`ErrorResponse` con `error.code`/`error.message`/`requestId`),
  request ID, security headers, rate limit en login/enrolamiento, logs `slog` y shutdown
  graceful.
- Sweeper de liveness de dispositivos configurable con `DEVICE_STALE_AFTER` (default 2m),
  `DEVICE_OFFLINE_AFTER` (default 10m), `DEVICE_HYSTERESIS` (default 5s) y
  `DEVICE_SWEEP_INTERVAL` (default 30s); transiciones auditables en `status`/`last_offline_at`.
- Aislamiento multi-tenant: RLS `FORCE` en tablas con `client_id`, rol de aplicación
  `samba_app` (`NOSUPERUSER`, `NOBYPASSRLS`), funciones `SECURITY DEFINER` de auth
  propiedad de `samba_auth` (`NOLOGIN`, `BYPASSRLS`), y auditoría de accesos denegados.
  Diferencia 403 (recurso existe en otro tenant) de 404 sin exponer datos.

## Datos de desarrollo (seed)

Solo para dev/demo/UAT. El seed se niega a ejecutarse con `APP_ENV=production`.

- Clientes: `Cliente Demo A` (`11111111-1111-4111-8111-111111111111`) y
  `Cliente Demo B` (`22222222-2222-4222-8222-222222222222`).
- Usuarios:
  - `admin@samba.test` — platform superadmin (MFA obligatorio).
  - `admin-a@samba.test` — `client_admin` de Cliente Demo A (MFA obligatorio).
  - `operator-a@samba.test` — `operator` de Cliente Demo A.
  - `operator-b@samba.test` — `operator` de Cliente Demo B.
  - `tech-a@samba.test` — `technician` acotado a Proyecto Norte / Sucursal Centro.
- Contraseña por defecto: `DemoPass123!` (`SEED_PASSWORD`).
- Secretos TOTP dev: `JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP` (`admin@samba.test`) y
  `KRSXG5CTMVRXEZLUKRSXG5CTMVRXEZLU` (`admin-a@samba.test`), configurables con
  `SEED_ADMIN_MFA_SECRET` y `SEED_ADMIN_A_MFA_SECRET`.
- **Nunca** reutilizar estos valores fuera de desarrollo local.

## Pruebas

| Set | Comando | Qué cubre |
|---|---|---|
| Unit | `go test -count=1 ./...` | Middlewares, validaciones, auth/TOTP/JWT, helpers de store, seed, migraciones embebidas, OpenAPI, agente (config/backoff/estado/cliente) y liveness. |
| Integration | `go test -tags=integration -p 1 -count=1 ./...` | PostgreSQL real: migraciones/roles/RLS, dos tenants, auth/MFA/refresh, enrolamiento/heartbeat, sweeper stale/offline, auditoría append-only. |
| Contract | incluido en integration | Cada request/response HTTP real se valida contra `openapi/v1.yaml` con `kin-openapi`. |
| Smoke | `./scripts/smoke.sh` | API arrancada contra PostgreSQL dev: health/ready, login/RBAC, aislamiento 403/404, logout, MFA challenge, OpenAPI check. |
| E2E S0 | `./scripts/e2e-s0.sh` | Pipeline local, aislamiento cross-tenant, login/contexto/logout y rechazo de spec incompatible. |
| CI (PR) | `.github/workflows/ci.yml` | Lint/vet, OpenAPI + baseline, unit e integration/contract + smoke con PostgreSQL 16. |
| CI local | `scripts/ci-local.sh` | Orquesta lint/vet, OpenAPI, unit, integration y smoke; requiere PostgreSQL dev (`make bootstrap`). |

> Los tests integration usan PostgreSQL real en `127.0.0.1:55432` y crean bases
> temporales `samba_test_<hex>`; se ejecutan con `-p 1` porque el rol `samba_app` es
> cluster-wide y las migraciones lo modifican globalmente. `make validate` restaura al
> final la contraseña dev de `samba_app`; si ejecutas `make test-integration` por separado,
> ejecuta `make migrate` antes de `make api` o `make smoke`.

## Documentación

Índice completo en [`docs/README.md`](docs/README.md). Puntos de entrada:

- Arquitectura: [`docs/PROJECT_ARCHITECTURE.md`](docs/PROJECT_ARCHITECTURE.md),
  [`docs/OS_AGENT_ARCHITECTURE.md`](docs/OS_AGENT_ARCHITECTURE.md).
- Decisiones: [`docs/ADR_STACK.md`](docs/ADR_STACK.md),
  [`docs/ADR_002_UPSTREAM_BASE.md`](docs/ADR_002_UPSTREAM_BASE.md),
  [`docs/WRAP_VS_BUILD.md`](docs/WRAP_VS_BUILD.md).
- Entrega y Sprint Gate: [`docs/delivery/README.md`](docs/delivery/README.md),
  [`docs/delivery/SPRINT_GATE_CHECKLIST.md`](docs/delivery/SPRINT_GATE_CHECKLIST.md),
  [`docs/delivery/AUDIT_REPORT.md`](docs/delivery/AUDIT_REPORT.md).
- Backlog por sprint: [`docs/delivery/backlog.md`](docs/delivery/backlog.md).
- Evidencia S0: [`docs/delivery/evidence/sprint-00/`](docs/delivery/evidence/sprint-00/README.md).
- Evidencia S1 (en curso): [`docs/delivery/evidence/sprint-01/RESULTS.md`](docs/delivery/evidence/sprint-01/RESULTS.md).

## Seguridad y contribución

- No commitear secretos; `.env` está ignorado. En producción usar gestor de secretos.
- Cambios de API/esquema/protocolo actualizan `openapi/`, `db/` y documentación en el
  mismo cambio; `openapi/v1.baseline.yaml` solo se actualiza tras aprobación del cambio.
- `references/` es solo lectura, ignorado por Git; no copiar código upstream sin revisar
  licencia y registrar atribución en [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
- Flujo de ramas/PR: una rama por historia, commits atómicos, PR con evidencia de tests;
  no se marca `Done` ni se pasa de sprint sin Sprint Gate aprobado.
# samba_media
