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
- **Sprint S1 (Enrolamiento, agente mínimo y comandos firmados):** **CERRADO — gate APROBADO**
  (2026-12-26; aprobación explícita del sponsor/owner, equipo unipersonal) tras replanificación
  de alcance aprobada por el PO/sponsor ([`sprint-01-scope-change.md`](docs/delivery/sprints/sprint-01-scope-change.md),
  no waiver). US-005..US-009 `Done`; UAT local dev/demo 10/10 PASS firmada. Evidencia:
  [`docs/delivery/evidence/sprint-01/RESULTS.md`](docs/delivery/evidence/sprint-01/RESULTS.md)
  y [`docs/delivery/sprints/sprint-01-gate.md`](docs/delivery/sprints/sprint-01-gate.md).
  Implementación local y automatización en verde (`2722e8e` + `2ce3d83` + tests `4db1fd6`):
  - US-005: enrolamiento one-time con hash de códigos/tokens, TTL/`max_attempts`, rate
    limit y auditoría; canje atómico y replay rechazado; rotación/revocación de token de
    dispositivo (`POST /v1/devices/{deviceId}/tokens/rotate|revoke`) con scope, cross-tenant
    auditado y auditoría.
  - US-006: agente Go mínimo (`agent/cmd/samba-agent`) con enrolamiento, identidad local
    `state.json` (`0600`), journal JSONL append-only, heartbeat con jitter/backoff,
    configuración `--env-file`/`SAMBA_AGENT_ENV_FILE`, builds Linux/Windows y empaquetado
    de servicio (systemd endurecido + polkit + scripts Linux; Windows Service con
    `-install-service`/`-uninstall-service`) validado localmente.
  - US-007: comandos firmados Ed25519 sobre JSON canónico, allowlist, outbox con lease/TTL,
    idempotencia por tenant, ACK/resultado/cancelación, auditoría y filtros/paginación de
    dispositivos (`migration 0004`).
  - US-008: polling y verificación de comandos en el agente; `screenshot` Linux
    X11 (fallback `ffmpeg`)/Wayland/headless y `reboot` Linux/Windows (base local); subida de
    PNG (`POST /v1/screenshots`, RLS, SHA-256, máx 25 MiB) y descarga autenticada
    (`GET /v1/screenshots/{id}`); estado local `commands.json`, `PRE_REBOOT` y reconciliación.
    Captura X11 real local cubierta con Xvfb+ffmpeg.
  - US-009: consola admin embebida en `/admin/` con CSP restrictiva (`img-src 'self' data:`),
    login/MFA, lista/detalle, filtros, consola de comandos con idempotencia, auditoría y
    render de captura autenticada como data URL; liveness `online/stale/offline` con
    umbrales/histéresis.
  - **Diferido formalmente a S8 (no waiver):** matriz OS real en VMs (broker Windows Session 1
    con IPC, captura Windows/Wayland real, instalación/operación del servicio y reboot real
    con offline→online) → **US-037** (8 SP); piloto real 1–2 equipos y UAT de campo →
    **US-038** (6 SP). S8 pasa a 38 SP / 15 días hábiles (Semanas 16–18); US-036 (release)
    depende de US-037 y US-038. SQLite local del agente sigue en US-024 (S5).
- **Sprints S2–S8:** planificados en el backlog, **no iniciados**. S2 queda habilitado para
  planificación tras el gate S1 APROBADO, pero no ha iniciado; S3–S8 dependen de los gates
  previos. Sus gates conservan la auditoría histórica 2026-12-20 (RECHAZADO).
- **Pendiente / fuera de S1:** `player/` sigue como placeholder (S4); la consola `admin/` ya es
  funcional para S1. No se declara release de producto: staging/producción y rollback
  operativo quedan en US-036 (S8), que depende de US-037/US-038 (matriz OS real y piloto).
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
├── db/migrations/             # Migraciones SQL embebidas (0001–0005) y runner Go
├── internal/
│   ├── auth/                  # JWT, TOTP MFA, hashing de contraseñas/secretos
│   ├── commands/              # Sobre de firma Ed25519 y JSON canónico de comandos
│   ├── config/                # Configuración por entorno
│   ├── httpapi/               # Router, middlewares, handlers, consola embebida y contract tests
│   ├── liveness/              # Clasificación online/stale/offline con histéresis
│   ├── seed/                  # Fixtures deterministas (2 tenants)
│   ├── store/                 # Persistencia pgx con transacciones tenant-scoped y auditoría
│   ├── tenant/                # Contexto de tenant/rol/ámbito y permisos
│   └── testdb/                # DB temporal para tests integration
├── openapi/                   # Contrato v1.yaml, baseline y loader/validador
├── pkg/openapiclient/         # Cliente Go tipado generado (oapi-codegen)
├── deploy/compose/            # Compose de desarrollo (PostgreSQL 16 + API opcional)
├── docs/                      # Arquitectura, ADRs, delivery/backlog, QA, UAT, gates, evidencia
├── scripts/                   # bootstrap, dev-api, generate, smoke, validate, e2e-s0, e2e-s1, ui-smoke
├── agent/                     # Agente Go (US-006/US-008): enrolamiento, heartbeat, comandos firmados y packaging de servicio
├── admin/                     # Consola operativa embebida (//go:embed) para /admin/
├── player/                    # Placeholder (Sprint S4)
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
| `make vuln` | Ejecuta `govulncheck ./...` sobre el grafo de dependencias. |
| `make lint` | Verifica `gofmt` y `go vet` (incluye build tag `integration`). |
| `make openapi` | Valida `openapi/v1.yaml`, ejemplos y compatibilidad con baseline. |
| `make generate` | Regenera `pkg/openapiclient/client.gen.go` y valida el contrato. |
| `make smoke` | Ejecuta smoke HTTP (auto-arranca la API si no está levantada). |
| `make validate` | Validación completa local. |

## API y contrato

- Contrato fuente: [`openapi/v1.yaml`](openapi/v1.yaml) (OpenAPI 3.1.0, 35 paths, 60
  schemas). Baseline de compatibilidad: [`openapi/v1.baseline.yaml`](openapi/v1.baseline.yaml).
- Cliente Go tipado generado: [`pkg/openapiclient/client.gen.go`](pkg/openapiclient/client.gen.go)
  (config en [`oapi-codegen.yaml`](oapi-codegen.yaml)).
- Superficie S0/S1:
  - Salud: `GET /healthz`, `GET /readyz` (raíz, fuera de `/v1`).
  - Consola operador embebida: `GET /admin` (`301` a `/admin/`) y `/admin/*` (assets con CSP
    restrictiva; ver [`admin/README.md`](admin/README.md)).
  - Auth: `POST /v1/auth/login`, `/auth/mfa/verify`, `/auth/refresh`, `/auth/logout`,
    `/auth/context`, `GET /v1/auth/me`.
  - Tenancy: `/v1/clients` (solo platform admin), `/v1/projects`, `/v1/sites`, `/v1/devices`
    (lista con filtros `status`, `projectId`, `siteId`, `limit`, `offset` y paginación
    `total/limit/offset`), `/v1/users`, `/v1/users/{userId}/memberships`.
  - Dispositivos: `POST /v1/enrollments`, `POST /v1/device/enroll`,
    `POST /v1/device/heartbeat` (incluye `pendingCommands` firmados),
    `POST /v1/devices/{deviceId}/tokens/rotate` y
    `POST /v1/devices/{deviceId}/tokens/revoke`.
  - Comandos S1: `POST /v1/commands` (screenshot/reboot, TTL e idempotencia),
    `GET /v1/commands`, `GET /v1/commands/{commandId}`,
    `GET /v1/commands/{commandId}/audit`, `POST /v1/commands/{commandId}/cancel`,
    `POST /v1/commands/{commandId}/ack`, `POST /v1/commands/{commandId}/result`.
  - Capturas S1: `POST /v1/screenshots?commandId=...` (deviceBearer, PNG ≤25 MiB, SHA-256) y
    `GET /v1/screenshots/{screenshotId}` (`commands:read`, RLS/cross-tenant).
  - Endpoints de sprints futuros ya presentes en el contrato (p. ej. `desired-state`,
    `content/manifest`, `agent/updates`) no forman parte del alcance S1.
- Errores estructurados (`ErrorResponse` con `error.code`/`error.message`/`requestId`),
  request ID, security headers, rate limit en login/enrolamiento, logs `slog` y shutdown
  graceful; límites de tamaño de payload y validación de allowlist en comandos.
- Comandos firmados con Ed25519 sobre JSON canónico (`internal/commands`), TTL 1–3600 s,
  clave `dev-1` fuera de producción y `COMMAND_SIGNING_KEY` obligatoria en producción.
- Sweeper de liveness de dispositivos configurable con `DEVICE_STALE_AFTER` (default 2m),
  `DEVICE_OFFLINE_AFTER` (default 10m), `DEVICE_HYSTERESIS` (default 5s) y
  `DEVICE_SWEEP_INTERVAL` (default 30s); transiciones auditables en `status`/`last_offline_at`.
- Aislamiento multi-tenant: RLS `FORCE` en tablas con `client_id`/`tenant_id`, rol de aplicación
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
| Unit | `go test -count=1 ./...` | Middlewares, validaciones, auth/TOTP/JWT, helpers de store, seed, migraciones embebidas, OpenAPI, agente (config/env-file/backoff/estado/cliente/firma/commands/executor/servicio), consola admin embebida y liveness. |
| Integration | `go test -tags=integration -p 1 -count=1 ./...` | PostgreSQL real: migraciones/roles/RLS, dos tenants, auth/MFA/refresh, enrolamiento/heartbeat, rotación/revocación de tokens, sweeper liveness, comandos firmados/outbox/auditoría/filtros, subtests de capturas (upload/descarga/cross-tenant/oversize), agente y RLS. |
| Contract | incluido en integration | Cada request/response HTTP real se valida contra `openapi/v1.yaml` con `kin-openapi` (35 paths/60 schemas). |
| Smoke | `./scripts/smoke.sh` | API arrancada contra PostgreSQL dev: health/ready, login/RBAC, aislamiento 403/404, logout, MFA challenge, dispositivos, OpenAPI check. |
| E2E S0 | `./scripts/e2e-s0.sh` | Pipeline local, aislamiento cross-tenant, login/contexto/logout y rechazo de spec incompatible. |
| E2E S1 | `./scripts/e2e-s1.sh` | Autocontenido: compila API/agente, levanta API en `18082`, valida `/admin/`, login, enrolamiento one-time, agente real + reinicio con estado persistido, `screenshot` firmado/idempotente (headless `FAILED` limpio y captura real X11 con Xvfb+ffmpeg → `SUCCEEDED`, subida/descarga PNG con SHA-256 verificado), auditoría y filtros. |
| UI smoke | `NODE_PATH=... node scripts/ui-smoke.cjs` | Opcional con Chrome/Playwright: login/MFA, lista/detalle, filtros/búsqueda, envío de comando, auditoría, cancelación, render de captura data URL, recarga y logout sin errores JS/CSP/red. |
| CI (PR) | `.github/workflows/ci.yml` | Lint/vet, OpenAPI + baseline, unit, integration/contract + smoke con PostgreSQL 16 y job `vuln` (`govulncheck`). |
| CI local | `scripts/ci-local.sh` | Orquesta lint/vet, OpenAPI, unit, integration y smoke; requiere PostgreSQL dev (`make bootstrap`). |

> Los tests integration usan PostgreSQL real en `127.0.0.1:55432` y crean bases
> temporales `samba_test_<hex>`; se ejecutan con `-p 1` porque el rol `samba_app` es
> cluster-wide y las migraciones lo modifican globalmente. `make validate` restaura al
> final la contraseña dev de `samba_app`; si ejecutas `make test-integration` por separado,
> ejecuta `make migrate` antes de `make api` o `make smoke`.
>
> Evidencia S1 local (re-ejecución 2026-12-26, commits de código `2722e8e` + `2ce3d83`;
> tests/cobertura `4db1fd6`): OpenAPI 35 paths/60 schemas, 17 paquetes unit `ok`, 17 paquetes
> integration/contract `ok`, smoke `28/28`, E2E S0 `12/12`, E2E S1 `78/78` (captura X11 real
> incluida), UI smoke `38/38`, tests de reboot/reconciliación 5/5, builds Linux/Windows del
> agente OK, `govulncheck` sin vulnerabilidades, cobertura 39.1% global / 82.9% en código
> nuevo/modificado (umbral ≥80% cumplido) y UAT local 10/10 firmada por el sponsor. Detalle y
> pendientes diferidos a US-037/US-038 (S8) en
> [`docs/delivery/evidence/sprint-01/RESULTS.md`](docs/delivery/evidence/sprint-01/RESULTS.md).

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
- Evidencia S0: [`docs/delivery/evidence/sprint-00/RESULTS.md`](docs/delivery/evidence/sprint-00/RESULTS.md).
- Evidencia S1 (cerrado): [`docs/delivery/evidence/sprint-01/RESULTS.md`](docs/delivery/evidence/sprint-01/RESULTS.md).

## Seguridad y contribución

- No commitear secretos; `.env` está ignorado. En producción usar gestor de secretos.
- Cambios de API/esquema/protocolo actualizan `openapi/`, `db/` y documentación en el
  mismo cambio; `openapi/v1.baseline.yaml` solo se actualiza tras aprobación del cambio.
- `references/` es solo lectura, ignorado por Git; no copiar código upstream sin revisar
  licencia y registrar atribución en [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
- Flujo de ramas/PR: una rama por historia, commits atómicos, PR con evidencia de tests;
  no se marca `Done` ni se pasa de sprint sin Sprint Gate aprobado.
# samba_media
