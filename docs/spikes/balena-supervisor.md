# Spike balena-supervisor (agente on-device, target state y update locks)

- Fecha: 2026-12-20
- Alcance: análisis estático en **solo lectura** del clon `references/balena-supervisor`.
- Versión: tag `v20.1.2`, commit `840b4ddd5f33eafdef7b25019d4e65899224a958` (2026-12-10).
- Licencia: Apache-2.0 (`LICENSE.md`), `package.json` declara `"license": "Apache-2.0"`.
- Tamaño del clon: ~7,1 MB. Node.js `^22`, TypeScript, SQLite/Knex, Express.
- No se modificó ningún archivo de `references/` ni del proyecto; no se ejecutó el supervisor ni sus tests.
- Informe relacionado: [`tomorrowos.md`](./tomorrowos.md) (device layer/pairing/runtime del player).

---

## 1. Resumen ejecutivo y veredicto

**Veredicto: PATTERNS ONLY. Es la mejor referencia que tenemos para el ciclo de reconciliación de estado deseado de un agente, los locks de actualización y el contrato de una API local de dispositivo; no es reutilizable como runtime.**

Por qué no se puede integrar directamente:

- Es un agente **Node/TypeScript** que gestiona **contenedores OCI** con balenaEngine/Docker (`README.md:1-10`). Nuestro agente será **Go** sobre Windows/Linux existentes y controlará un **player web kiosco**, no contenedores.
- Está profundamente acoplado a balenaOS: configuración de host (`config.txt`, `configfs`, `extra-uEnv`, `ODMDATA`), VPN, firewall, avahi/mDNS, blink de identificación, actualizaciones del host OS y rollback por servicios del host. Nada de eso aplica a un equipo de cliente con Windows 10/11 o Linux Mint/Lubuntu.
- No implementa **self-update del propio supervisor**: el supervisor se distribuye con la imagen de balenaOS y su ciclo de vida lo gestiona el host. No hay un patrón A/B de agente que copiar; solo la separación conceptual entre “actualizar el agente” y “aplicar el estado deseado”.
- Su modelo de estado deseado es un **target state de aplicaciones/servicios**, no de configuración de pantalla, contenido, perfil de player o comandos de OS.

Lo que sí vale mucho:

1. **Reconciliación target-state**: el servidor es la fuente de verdad; el agente hace polling con `ETag`/`If-None-Match`, acepta `304`, cachea el último target, calcula un diff contra el estado actual y aplica pasos idempotentes hasta converger (`src/api-binder/poll.ts:151-190`, `src/device-state/index.ts:548-716`).
2. **Serialización y cancelación de applies**: un `ExclusiveRunner` con prioridad normal/alta, cancelación por `AbortSignal`, y una regla explícita de no anidar llamadas para evitar deadlocks (`src/device-state/exclusive-runner.ts:1-140`).
3. **Backoff y jitter de flota**: jitter aleatorio de hasta 60 s sobre el intervalo de poll, backoff exponencial en fallos de fetch (15 s × 2^n, tope = intervalo), backoff exponencial en fallos de apply (500 ms × 2^n, tope = intervalo) y backoff separado para reportes (`poll.ts:194-230`, `device-state/index.ts:640-716`, `lib/backoff.ts:1-80`).
4. **Update locks**: locks RW en proceso por recurso, locks de archivo por app/servicio, orden de adquisición estable, detección de locks huérfanos, `force`/`lockOverride`, `UpdatesLockedError` → HTTP `423`, y bloqueo de reinicio mientras hay una actualización de host OS en curso (`lib/update-lock.ts:42-360`, `device-api/v1.ts:88-93`).
5. **Reporte de estado por diff**: no envía el estado completo en cada latido; poda y compara contra el último reporte, limita frecuencia (10 s cambios, 5 min métricas), cachea el último reporte en disco y respeta `Retry-After` (`api-binder/report.ts:21-160`).
6. **Healthcheck para watchdog**: `/v1/healthy` falla si no se hizo fetch del target dentro de 2× el intervalo, si un apply está trabado o si no hay conectividad; es la señal que usa el watchdog del host para reiniciar el agente (`device-state/index.ts:147-180`, `api-binder/index.ts:49-96`, `device-api/index.ts:30-36`).
7. **API local con scopes**: claves globales y por app, `Authorization: ApiKey|Bearer`, bypass explícito en modo local/no gestionado, y endpoints de diagnóstico/estado (`device-api/middleware/auth.ts:1-80`, `lib/api-keys.ts:1-120`).
8. **Persistencia y migraciones**: SQLite con Knex, migraciones al arrancar, reset de un lock de migración stale, transacciones y upsert (`db.ts:1-70`).

**Descartar por completo:** el runtime Node, la gestión Docker/OCI, los backends de configuración de balenaOS, VPN/blink/avahi/firewall, el modelo de apps/servicios, los locks con el binario `lockfile` y la idea de “un contenedor por servicio”. Nuestro dominio es distinto.

---

## 2. Qué es y cómo está construido

| Aspecto | Evidencia |
|---|---|
| Agente on-device que monitoriza y aplica cambios; habla con balenaCloud y gestiona el ciclo de vida de la app IoT | `README.md:1-10` |
| Usa la API remota de balenaEngine para instalar/arrancar/parar/monitorear apps OCI | `README.md:7-10` |
| Node.js + TypeScript; requisitos Node 22/Rust para `@balena/systemd` | `README.md:34-42`, `package.json:38` |
| Persistencia local SQLite vía Knex; migraciones en `src/migrations` | `src/db.ts:1-70`; `src/migrations/*` |
| API HTTP local con Express, routers v1/v2, healthchecks y auth por API key | `src/device-api/index.ts:1-110` |
| Estado deseado (target) y estado actual (current) como dos modelos separados | `src/device-state/target-state.ts:1-180`; `src/device-state/index.ts:548-716` |
| Tests: 68 archivos `*.spec.ts`, unit + integration (state engine, update-lock, poll, backoff, auth, etc.) | `test/unit`, `test/integration`; p. ej. `test/integration/state-engine.spec.ts`, `test/integration/lib/update-lock.spec.ts`, `test/unit/device-state/exclusive-runner.spec.ts` |
| Versión y changelog activos; v20.1.2 (2026-12-10) | `package.json:4`; `CHANGELOG.md:7-12` |

### 2.1 Secuencia de arranque

`Supervisor.init()` hace, en orden (`src/supervisor.ts:34-105`):

1. Inicializa DB, configuración, avahi y logging.
2. Lee configuración de arranque (`uuid`, `listenPort`, `apiEndpoint`, `apiTimeout`, `deviceApiKey`, `localMode`, etc.).
3. Inicializa contratos de compatibilidad con la versión de OS/kernel.
4. Inicializa firewall, API binder, device state y tags.
5. Si hay apps legacy, migra.
6. Arranca en paralelo: `deviceState.loadInitialState()`, el servidor HTTP local y `apiBinder.start()`.
7. Arranca el monitor de logs.

`loadInitialState()` (`device-state/index.ts:220-275`):

- Guarda la configuración inicial si no existe.
- Reporta estado inicial (versión, API port/secret, OS, MAC, provisioning).
- Si no está provisionado o no hay target, intenta cargar target desde archivo (`apps.json`).
- Si hay target, dispara `triggerApplyTarget({ initial: true })`.

Esto es directamente aplicable: **arranque offline con último target persistido** y **primer apply antes de tener red**.

---

## 3. Evidencia por área

### 3.1 Poll del estado deseado (target state)

Archivo: `src/api-binder/poll.ts`.

- Endpoint: `GET /device/v3/{uuid}/state` con `Authorization: Bearer <deviceApiKey>` (`:139-160`).
- **ETag/304**: envía `If-None-Match` con el ETag cacheado; si recibe `304`, no reemplaza el cache y, si aún no se emitió, emite el target cacheado; si ya se emitió, no hace nada y espera el siguiente intervalo (`:151-190`).
- **Jitter**: `pollInterval = Math.random() * maxApiJitterDelay + appUpdatePollInterval`; `maxApiJitterDelay = 60_000` (`:194-199`; `lib/constants.ts:82`).
- **Backoff de fetch**: `pollInterval = Math.min(appUpdatePollInterval, 15000 * 2 ** fetchErrors)`; incrementa `fetchErrors` y resetea a 0 al éxito (`:219-230`).
- **Cache**: guarda `{etag, body, emitted}`; `get()` devuelve una copia del body cacheado (`:36-42`, `:236-243`).
- **Instant updates**: `startPoll()` lee `instantUpdates`; si está desactivado, salta el primer GET y espera un intervalo (`:251-277`).
- **Config dinámica**: escucha cambios de `appUpdatePollInterval` (`:257-263`).
- Si falla la carga de configuración, espera 10 s y reintenta `startPoll()` (`:270-275`).

**Lección para Samba Media:** el agente no debe pedir “comandos” y ejecutar a ciegas; debe pedir **estado deseado versionado** y reconciliar. El ETag/304 y el jitter son baratos y evitan carga innecesaria en flotas grandes.

### 3.2 Motor de apply (reconciliación)

Archivo: `src/device-state/index.ts:548-716`.

- `applyTarget()` corre dentro de `triggerApplyTarget()` o `withExclusiveApply()`; el comentario advierte que no debe llamarse fuera de esos contextos (`:544-547`).
- Bucle:
  1. Lee `currentState` y `targetState` en paralelo.
  2. Calcula pasos de configuración de dispositivo; si no hay, calcula pasos de aplicación.
  3. Si todos los pasos son `noop` y hay un breadcrumb de reboot, agrega un paso `reboot`.
  4. Si no hay pasos, termina: resetea `failedUpdates`, marca `lastSuccessfulUpdate`, reporta `update_failed=false`, `update_pending=false`, `update_downloaded=false` (`:620-635`).
  5. Si hay pasos, reporta `update_pending=true` y los ejecuta en paralelo con `Promise.all` (`:638-657`).
  6. Si todos son `noop`, aplica backoff: 1 s si vienen del application manager, exponencial hasta 10 min si vienen de device config (`:640-651`).
  7. Cualquier error que no sea `UpdatesLockedError` o cancelación se envuelve y se propaga.
- En error (`:676-716`):
  - Emite `apply-target-state-error` y `apply-target-state-end`.
  - Incrementa `failedUpdates` y reporta `update_failed=true`.
  - Calcula `delay = min(2^failedUpdates * backoffIncrement, maxPollTime)`; `backoffIncrement = 500` ms (`lib/constants.ts:73`).
  - Si es `UpdatesLockedError`, loguea el motivo y reintenta; si no, loguea el error.
  - Espera el delay con `AbortSignal` y reintenta recursivamente.
- `healthcheck()` (`:147-180`):
  - Falla si hay un apply en curso que no está descargando y excede `2 * maxPollTime`.
  - Es usado por `/v1/healthy` junto con el healthcheck del API binder.
- `triggerApplyTarget()` y `withExclusiveApply()` (`:720+`) serializan applies; `withExclusiveApply` se usa para acciones de usuario (restart/purge) con prioridad alta.

**Lección:** separar “calcular diff” de “ejecutar pasos”, hacer los pasos idempotentes, serializar applies, cancelar por señal y reintentar con backoff acotado. El estado final se reporta al servidor, no se asume.

### 3.3 Reporte de estado actual

Archivo: `src/api-binder/report.ts`.

- `PATCH /device/v3/state` con bearer (`:52-83`).
- **Diff**: `getCurrentForReport(lastReport)` + `prune(shallowDiff(lastReport, currentState, 2))`; si el diff está vacío, no envía (`:92-96`).
- **Frecuencia**: máximo un reporte cada 10 s (`maxReportFrequency`); métricas cada 5 min (`maxMetricsFrequency`); si no toca métricas y el diff solo contiene métricas, no envía (`:26-30`, `:99-110`).
- **Cache**: escribe el último reporte en `state-report-cache` con `writeAndSyncFile`; al arrancar lo lee y valida con io-ts; si no es válido, empieza vacío (`:31`, `:142-175`).
- **Backoff**: `withBackoff` con `minDelay=15 s`, `maxDelay=appUpdatePollInterval`, y `Retry-After` del servidor si existe (`:75-80`, `:127-135`).
- **Coalescencia**: `stateChangeDeferred` evita perder cambios que llegan mientras un reporte está en vuelo; al terminar, si hubo cambios, vuelve a reportar (`:199-259`).
- Reporta métricas de sistema solo si `hardwareMetrics` está habilitado; si no, envía `null` para no mezclar (`device-state/index.ts:330-370`).
- `isSignificantChange` filtra ruido de métricas (`device-state/index.ts:330-370`).

**Lección:** el heartbeat no debe ser un POST ciego cada N segundos con todo el estado. Conviene diff + frecuencia + cache + coalescencia. Para Samba Media, separar heartbeat de salud (latido pequeño) de reporte de estado (diff) y de métricas (baja frecuencia).

### 3.4 Update locks

Archivo: `src/lib/update-lock.ts`.

- **Dos niveles**:
  - Lock RW en proceso por recurso (`takeGlobalLockRWDisposer('target')`, `'getTarget'`, etc.) para serializar operaciones dentro del proceso (`lib/process-lock.ts:1-60`).
  - Lock de archivo por app/servicio (`updates.lock`, `resin-updates.lock`) para coordinar con el host/otros procesos (`update-lock.ts:18-40`).
- **Adquisición**:
  - `takeGlobalLockOrFail(appId, maxWaitMs)` espera o falla con `UpdatesLockedError` si otro proceso tiene el lock (`:75-120`).
  - `Lockable.from(appId, services).lock({force, maxWaitMs})` toma el lock global, busca locks huérfanos, crea directorios y toma locks faltantes con el binario `lockfile -r 0` (`:122-235`).
  - Si `force`, borra el lock existente antes de tomarlo (`:197-201`).
  - Si algo falla, libera todos los locks tomados para no dejar estado parcial (`:225-235`).
- **Orden estable**: `withLock()` ordena los `appIds` antes de lockear para evitar deadlocks (`:256-270`).
- **Huérfanos**: `leftoverLocks()` busca locks con owner `LOCKFILE_UID=65534`; `cleanLocksForApp()` los limpia (`:334-372`).
- **Reboot seguro**: `abortIfHUPInProgress()` revisa breadcrumbs `rollback-health-breadcrumb` y `rollback-altboot-breadcrumb`; si existen y no es `force`, lanza `UpdatesLockedError('Waiting for Host OS update to finish')` (`:42-58`).
- **Errores**: `UpdatesLockedError` se traduce a HTTP `423` en acciones de dispositivo (`device-api/v1.ts:88-93`); `/v1/update` devuelve `202` si encola, `204` si no hay cambios (`device-api/v1.ts:151-156`).
- **Lock override**: configuración `lockOverride` permite forzar el lock; se usa en shutdown/reboot (`device-state/index.ts:430-465`).

**Lección:** un lock no es solo un mutex; es una **política de seguridad operativa**. En Samba Media debe existir un lock por dispositivo y por ámbito (`agent`, `player`, `content`, `os`), con motivo, expiración, auditoría y respuesta `423` cuando una operación incompatible intenta ejecutarse. No copiar el binario `lockfile`; usar filas en PostgreSQL + lease local en el agente.

### 3.5 Reboot, rollback y boot loop

- **Breadcrumb de reboot**: `setRebootBreadcrumb()` crea `reboot-after-apply`; `isRebootRequired()` compara el `mtime` del archivo con el boot time; si el breadcrumb es más nuevo que el boot, se requiere reboot (`lib/reboot.ts:11-37`).
- **Rollback**: el supervisor **no** implementa rollback de su propia versión. El rollback de host OS lo hacen servicios del host (`rollback-health`, `rollback-altboot`) y el supervisor solo evita reiniciar mientras están en curso (`update-lock.ts:42-58`).
- **Boot loop**: no hay un contador explícito de boots fallidos en el supervisor; el control está en el host OS (rollback por health/altboot). El agente reporta `update_failed` y reintenta con backoff, pero no decide “safe mode” por sí mismo.
- **Healthcheck/watchdog**: `/v1/healthy` es la señal para que el watchdog del host reinicie el supervisor si no puede reconciliar (`device-api/index.ts:30-36`; `device-state/index.ts:147-180`).

**Lección:** para Samba Media necesitamos **más** que balena: contador de boots fallidos, `safe mode`, y rollback de agente/player decidido por el servidor. Balena es buena referencia de “breadcrumb + healthcheck + no reiniciar durante update”, no de self-update.

### 3.6 API local y autenticación

Archivo: `src/device-api/index.ts`, `src/device-api/middleware/auth.ts`, `src/lib/api-keys.ts`.

- Express con `x-powered-by` deshabilitado, logging, `/ping`, `/v1/healthy` antes del middleware de auth (`index.ts:24-46`).
- **Auth**:
  - Extrae API key de `?apikey=` o `Authorization: ApiKey|Bearer` (`auth.ts:70-86`).
  - Carga scopes de la DB; `global` o `app` (`api-keys.ts:25-60`).
  - Si `unmanaged` o `localMode`, **no exige auth** y permite todo (`auth.ts:36-46`). Es una decisión de producto de balena (modo local de confianza), no una buena práctica para exposición LAN.
  - Si no hay key válida → `401` (`auth.ts:58-63`).
- **Endpoints útiles** (`docs/API.md`):
  - `GET /ping`, `GET /v1/healthy`.
  - `POST /v1/update` (forzar poll/apply; `202`/`204`).
  - `POST /v1/reboot`, `POST /v1/shutdown` (`423` si hay update lock).
  - `GET /v2/state/status` (`applying`/`applied`, contenedores, imágenes, progreso, release).
  - `GET/POST /v2/local/target-state` solo en modo local; permite control LAN sin cloud.
  - `GET /v2/device/name`, tags, VPN, logs, journal.
- **Timeout** de API configurable (`apiTimeout`) y listen en puerto/addr configurables (`index.ts:75-96`).

**Lección:** una API local es útil para diagnóstico y control directo, pero debe estar bindeada a loopback/Tailscale, con token propio y sin bypass por “modo local” salvo que el usuario lo habilite explícitamente. Nuestro “control directo” puede usar esta forma, pero la fuente de verdad sigue siendo el servidor.

### 3.7 Persistencia y migraciones

- SQLite + Knex; `db.initialized()` resetea `knex_migrations_lock` a 0 antes de migrar, para recuperarse de un crash durante una migración (`db.ts:21-31`).
- `transaction(cb)` y `upsertModel(model, obj, id, trx)` (`db.ts:47-70`).
- El target state se guarda en DB y se cachea en memoria; `target-state-cache.ts` invalida el cache al cambiar `apiEndpoint`/`localMode` (`target-state-cache.ts:1-120`).
- El reporte actual se cachea en archivo (`report.ts:31`, `:142-175`).

**Lección:** migraciones idempotentes al arrancar, transacción para “guardar target + config”, y cache invalidable. En Go: `embed` de migraciones SQL + `PRAGMA journal_mode=WAL` + `busy_timeout` + tabla de versión.

### 3.8 Tests

- 68 archivos `*.spec.ts`; unit e integration.
- Casos directamente relevantes:
  - `test/integration/state-engine.spec.ts` (motor de estados).
  - `test/integration/lib/update-lock.spec.ts` (locks, huérfanos, force).
  - `test/integration/api-binder/poll.spec.ts` (poll/ETag/backoff).
  - `test/unit/device-state/exclusive-runner.spec.ts` (serialización/cancelación).
  - `test/unit/lib/backoff.spec.ts`.
  - `test/unit/device-api/middleware.spec.ts` (auth/scopes).
- Esto es una señal de madurez muy superior a TomorrowOS; el código es serio y probado. Pero sigue siendo un agente para un dominio (contenedores/balenaOS) que no es el nuestro.

---

## 4. Qué no aplica a Samba Media

| Pieza de balena-supervisor | Por qué no aplica |
|---|---|
| Gestión de contenedores OCI/balenaEngine | Nuestro agente controla servicios/OS/player, no contenedores en el dispositivo. |
| Backends de configuración de balenaOS (`config.txt`, `configfs`, `extra-uEnv`, `ODMDATA`) | No existen en Windows/Linux de cliente. |
| VPN, firewall, avahi/mDNS, blink | Nuestro acceso remoto es Tailscale/SSH/RDP y el blink no es un requisito. |
| Modelo de apps/servicios/releases/compose | Nuestro modelo es cliente→proyecto→sitio→pantalla/dispositivo + contenido/player/agente. |
| Rollback de host OS (`rollback-health`, `rollback-altboot`) | Nuestro rollback debe ser de agente/player/contenido, no de una imagen de OS inmutable. |
| Locks con binario `lockfile` y UID 65534 | Usaremos locks en PostgreSQL + lease local; no hay múltiples contenedores compitiendo por el mismo volumen. |
| Node/TS/Express/SQLite/Knex | Nuestro agente es Go; el backend es PostgreSQL. |
| Bypass de auth en `localMode`/`unmanaged` | No queremos una API local abierta; exigimos token y bind a loopback/Tailscale. |

---

## 5. Tomar / Adaptar / Descartar

### Tomar (como patrón, reescribir en Go/PostgreSQL)

| Qué | Evidencia | Uso propuesto |
|---|---|---|
| Poll de estado deseado con `ETag`/`If-None-Match` y `304` | `poll.ts:151-190` | `GET /device/desired-state` con `If-None-Match`/`revision`; el agente aplica solo si cambió. |
| Cache local del último target y arranque offline | `poll.ts:36-42`; `device-state/index.ts:220-275` | El agente persiste el último target firmado en SQLite y lo aplica al boot sin red. |
| Jitter + backoff de fetch | `poll.ts:194-230` | Intervalo base configurable + jitter (p. ej. 0–60 s) + backoff exponencial con tope. |
| Motor de apply por pasos idempotentes + diff | `device-state/index.ts:548-716` | `reconcile(desired, current)` produce pasos `noop|apply|reboot|rollback`; cada paso idempotente y con timeout. |
| Serialización/cancelación de applies | `exclusive-runner.ts:1-140` | Un solo reconcile por dispositivo; cancelar si llega un target más nuevo; prioridad alta para acciones de usuario. |
| Backoff de apply y `failedUpdates` | `device-state/index.ts:676-716` | Contador de fallos consecutivos; backoff acotado; reset al recibir target nuevo o converger. |
| Reporte por diff + cache + coalescencia | `report.ts:21-259` | `POST /device/state` con diff; heartbeat separado y liviano; cache del último reporte. |
| Healthcheck para watchdog | `device-state/index.ts:147-180`; `api-binder/index.ts:49-96` | `/healthz` local: target fresco, apply no trabado, player vivo, disco disponible; watchdog reinicia. |
| Update locks por ámbito + `423` | `update-lock.ts:42-360`; `device-api/v1.ts:88-93` | Tabla `device_update_locks` + chequeo antes de comandos destructivos/OTA; `423 Locked` con motivo. |
| Orden estable de locks | `update-lock.ts:256-270` | Adquirir locks en orden determinista (`device_id`, `scope`) para evitar deadlocks. |
| Reboot breadcrumb con comparación contra boot time | `lib/reboot.ts:11-37` | Journal `PRE_REBOOT` + `boot_id`; al arrancar, reconciliar y no repetir el reboot. |
| API local con scopes | `device-api/*`; `api-keys.ts` | API local de diagnóstico/control bind loopback/Tailscale, token con scopes, sin bypass. |
| Migraciones al arrancar + reset de lock stale | `db.ts:21-31` | Migraciones embebidas idempotentes; recuperación de migración interrumpida. |

### Adaptar (mismo concepto, garantías nuestras)

| Qué | Cambio obligatorio |
|---|---|
| Target state como objeto de apps/servicios | Nuestro target es un documento versionado con `config`, `player`, `content`, `agentUpdate`, `locks` y `revision`; validado con JSON Schema y firmado. |
| Poll cada `appUpdatePollInterval` | Mantener polling, pero añadir push/WebSocket opcional para baja latencia y mantener polling como fallback. |
| `UpdatesLockedError` → `423` | Mantener semántica, pero lock con `expires_at`, `reason`, `locked_by` y liberación automática; no confiar en un archivo. |
| `failedUpdates` en memoria | Persistir en SQLite/PostgreSQL; sobrevivir reboot; contar boots fallidos y activar `safe mode`. |
| Rollback delegado al host OS | Implementar rollback propio de agente/player/contenido: slots `active`/`previous`, health check, anti-downgrade y decisión del servidor. |
| Healthcheck que solo mira el estado del motor | Añadir salud del player (proceso, ventana, último frame/proof-of-play), disco, red y temperatura. |
| Auth local con bypass en `localMode` | Sin bypass; token local rotativo, bind a loopback/Tailscale, y auditoría. |
| Reporte de estado completo con io-ts | JSON Schema/Go structs + `sha256`/`revision`; diff y límites de tamaño. |

### Descartar (no copiar ni portar)

- Runtime Node/TS, Express, Knex, SQLite y todo el código de `src/compose/*`, `src/config/*`, `src/network.ts`, `src/lib/{avahi,blink,firewall,dbus}.ts`.
- Modelo de apps/servicios/releases/compose y gestión de contenedores.
- Locks con `lockfile`/UID 65534 y breadcrumbs de host OS.
- `localMode`/`unmanaged` como bypass de autenticación.
- Cualquier dependencia de balenaCloud (`/device/v3/*`) o de balenaOS.
- La idea de que el host OS hace el rollback: nuestro producto debe resolverlo en el agente/servidor.

---

## 6. Mapeo a nuestro agente Go

### 6.1 Módulos propuestos

```text
agent/
  cmd/samba-agent/main.go        # servicio Windows / systemd
  internal/config/              # config local, token, endpoints
  internal/enroll/              # código one-time, canje, almacenamiento seguro
  internal/transport/           # HTTPS, auth, retry, ETag, backoff, jitter
  internal/state/               # target cache, current state, diff, revision
  internal/reconcile/           # apply engine, steps, locks, timeouts
  internal/player/              # proceso kiosco, health, restart, screenshot
  internal/osadapter/           # Windows/Linux: reboot, display, services, metrics
  internal/update/              # agente A/B, verificación, rollback, safe mode
  internal/journal/             # SQLite: migraciones, command journal, boot events
  internal/localapi/            # HTTP loopback/Tailscale, token, health, diagnostics
  internal/telemetry/           # heartbeat, state diff, logs truncados
```

### 6.2 Máquina de estados del agente

```text
BOOT
  -> LOAD_CONFIG
  -> OPEN_JOURNAL (migraciones)
  -> LOAD_TARGET_CACHE
  -> IF target: RECONCILE (offline permitido)
  -> ENROLL (si no hay token)
  -> ONLINE (poll + heartbeat)
  -> APPLYING (target nuevo)
  -> DEGRADED (fallos, sin red, player caído)
  -> SAFE_MODE (N boots fallidos / update roto)
  -> UPDATING_AGENT (slot previous)
  -> ROLLBACK (health falla)
```

Reglas:

- `BOOT` incrementa `boot_count`; un heartbeat exitoso y un player sano lo resetean.
- Si `boot_count >= 3` sin heartbeat exitoso, entrar en `SAFE_MODE` y no aplicar updates automáticos.
- `UPDATING_AGENT` escribe journal `PRE_REBOOT`/`PRE_ACTIVATE` antes de cambiar el slot.
- Al arrancar, si el slot activo no pasa health check, volver a `previous` y reportar `rolled_back`.

### 6.3 Contrato de estado deseado (borrador)

```json
{
  "revision": 42,
  "issuedAt": "2026-12-20T10:00:00Z",
  "expiresAt": "2026-12-27T10:00:00Z",
  "deviceId": "uuid",
  "config": { "display": {}, "power": {}, "network": {} },
  "player": { "version": "1.4.2", "url": "https://...", "sha256": "...", "entry": "index.html" },
  "content": { "version": 7, "manifestUrl": "https://...", "sha256": "..." },
  "agentUpdate": { "version": "0.9.0", "url": "https://...", "sha256": "...", "signature": "...", "keyId": "..." },
  "locks": [ { "scope": "content", "reason": "update", "expiresAt": "..." } ],
  "signature": "...",
  "keyId": "..."
}
```

El agente valida: `deviceId` coincide, `revision` es monótona, `expiresAt` no vencido, firma Ed25519 sobre JSON canónico, `sha256` de cada artefacto, y `minAgentVersion`/`minPlayerVersion`. Si algo falla, conserva el target anterior y reporta `TARGET_INVALID`.

### 6.4 Reconciliación

```text
reconcile(desired, current):
  if desired.revision <= current.revision and not force:
    return noop
  steps = []
  if current.agent.version != desired.agentUpdate.version:
    steps += download_verify_agent(desired.agentUpdate)
  if current.player.version != desired.player.version:
    steps += download_verify_player(desired.player)
  if current.content.version != desired.content.version:
    steps += download_verify_content(desired.content)
  if current.config.hash != desired.config.hash:
    steps += apply_config(desired.config)
  if steps empty:
    return converged
  for step in steps (idempotente, timeout, lock):
    execute(step)
    journal(step)
  health = check_player_health()
  if not health:
    rollback_previous()
    report("ROLLED_BACK", health)
  else:
    report("APPLIED", desired.revision)
```

### 6.5 Update locks

- Tabla `device_update_locks` con `device_id`, `scope`, `reason`, `locked_by`, `locked_at`, `expires_at`, `released_at`.
- Antes de `reboot`, `update_agent`, `update_player`, `update_content` o `purge`, el servidor y el agente chequean locks.
- Si hay lock incompatible → `423 Locked` con `reason` y `retryAfter`.
- El agente mantiene un lock local (archivo/DB) para que un reinicio del proceso no deje dos applies.
- Lock con TTL y heartbeat: si el agente muere, el lock expira; no se limpia “a mano”.

### 6.6 Self-update y rollback

- Dos slots: `active` y `previous` (directorios versionados).
- Descargar a `.part`, verificar `sha256` + firma, extraer a slot inactivo, escribir marker `pending`, reiniciar el servicio, health check, promover a `active`; si falla, volver a `previous`.
- `boot_count` y `last_successful_boot_at` en SQLite; si 3 boots sin health, `SAFE_MODE` y reportar.
- El servidor puede ordenar `rollback` explícito; el agente nunca hace downgrade silencioso.
- El agente no se actualiza a sí mismo mientras hay un lock `os`/`content` crítico.

### 6.7 API local

- Bind a `127.0.0.1` y, si el usuario lo habilita, a la IP Tailscale; nunca `0.0.0.0`/LAN por defecto.
- Token local rotativo con scopes (`health`, `diagnostics`, `player`, `update`), guardado en el almacén seguro del OS.
- Endpoints mínimos: `GET /healthz`, `GET /state`, `POST /reconcile`, `POST /player/restart`, `POST /screenshot`, `GET /logs?tail=200`.
- Sin bypass de auth; el modo local solo cambia el bind, no la seguridad.

---

## 7. Integración recomendada en nuestros contratos

### 7.1 OpenAPI (`openapi/v1.yaml`)

- **`GET /device/desired-state`** (nuevo): devuelve el target firmado con `revision`, `ETag` y `304`; el agente envía `If-None-Match`.
- **`POST /device/state`** (nuevo): reporte por diff (`revision`, `applied`, `failedStep`, `playerHealth`, `bootId`, `agentVersion`, `playerVersion`, `capabilities`).
- **`POST /device/heartbeat`**: mantenerlo liviano; añadir `bootId`, `uptimeSeconds`, `agentUpdateStatus`, `playerHealth`, `capabilities`, `lockStatus`.
- **`POST /agent/updates`**: ampliar el manifiesto con `sha256`, `sizeBytes`, `signature`, `keyId`, `minAgentVersion`, `publishedAt`, `revision`, `action` (`none|update|rollback`), `slots` (`active|previous`).
- **`POST /agent/updates/{updateId}/report`** (nuevo): `downloaded|verified|activated|failed|rolled_back`, `error`, `bootId`.
- **`POST /commands/{commandId}/ack|result`**: documentar `423 Locked` y gating por `capabilities`/`minVersion`.

### 7.2 PostgreSQL (`db/schema.postgres.sql`)

- `devices`: `protocol_version`, `capabilities_json`, `capabilities_reported_at`, `last_boot_at`, `last_offline_at`, `boot_count`, `last_successful_boot_at`, `safe_mode`.
- `enrollment_codes`: `attempts`, `max_attempts`, `last_attempt_at`.
- `content_versions`: `revision bigint`, `sync_mode`, `signature`, `key_id`.
- Nueva `device_desired_states`: `device_id` PK, `revision bigint`, `state_json`, `sha256`, `signature`, `key_id`, `issued_at`, `expires_at`, `updated_at`.
- Nueva `device_deployments`: `device_id`, `component` (`agent|player|content`), `slot` (`active|previous`), `version`, `sha256`, `status`, `failure_reason`, `installed_at`, `activated_at`, `rolled_back_at`; único `(device_id, component, slot)`.
- Nueva `device_update_locks`: `device_id`, `scope`, `reason`, `locked_by`, `locked_at`, `expires_at`, `released_at`; único parcial por `(device_id, scope)` donde `released_at IS NULL`.
- `agent_updates`: `signature`, `key_id`, `size_bytes`, `status`, `published_at`, `rollback_of`, `channel`.
- Nueva `agent_update_targets`: `update_id`, `device_id`, `status`, `attempts`, `last_error`, `activated_at`, `rolled_back_at`; único `(update_id, device_id)`.

### 7.3 Documentación

- `OS_AGENT_ARCHITECTURE.md`: añadir la arquitectura target-state/reconcile, locks, self-update/rollback, health/watchdog y API local.
- `ALGORITHM.md`: añadir pseudocódigo de reconciliación, reporte por diff, locks y rollback.
- `V1_COMMAND_CATALOG_AND_ENROLLMENT.md`: añadir gating por capabilities y estados de update del agente.
- `THIRD_PARTY_NOTICES.md`: atribución Apache-2.0 si se reescribe un fragmento derivado; dejar claro que no se copió código.

---

## 8. Riesgos y mitigaciones

| Riesgo | Evidencia | Mitigación |
|---|---|---|
| Copiar el modelo de contenedores/apps | `README.md:7-10`; `src/compose/*` | Mantener el dominio de pantallas/contenido/player; no portar `compose`. |
| Complejidad de locks de archivo | `update-lock.ts:122-235` | Locks en DB con TTL y lease; no binario `lockfile`. |
| Bypass de auth en modo local | `auth.ts:36-46` | Sin bypass; token local + bind loopback/Tailscale. |
| Dependencia de host OS para rollback | `update-lock.ts:42-58` | Rollback propio de agente/player/contenido. |
| Poll frecuente en flota grande | `poll.ts:194-230` | Jitter + ETag + backoff + push opcional. |
| Reportes gigantes | `report.ts:92-110` | Diff, límite de tamaño, compresión, muestreo de métricas. |
| Apply bloqueado por un paso | `device-state/index.ts:548-716` | Timeout por paso, cancelación, healthcheck y watchdog. |
| Lock huérfano | `update-lock.ts:334-372` | `expires_at` + reconciliación al boot. |
| Migración interrumpida | `db.ts:21-31` | Migraciones idempotentes + reset de lock stale. |

---

## 9. Esfuerzo y veredicto

**Madurez:** 5/5 como agente de referencia (código serio, tests, mantenedor corporativo, releases frecuentes), 1/5 como base directamente reutilizable para Samba Media (stack/dominio incompatibles).

**Esfuerzo estimado (1 dev):**

- Llevar los patrones a docs/contratos (OpenAPI, schema, ALGORITHM, OS_AGENT): **1–2 días**.
- Implementar target-state + reconcile + journal + locks en Go: **4–6 días**.
- Self-update A/B + health + rollback + safe mode: **4–6 días**.
- API local + healthcheck + telemetría diff: **2–3 días**.
- Pruebas (caída de red, reboot, lock, rollback, boot loop): **3–4 días**.
- Total realista: **~3 semanas** para un agente MVP robusto, sin contar player/contenido.

**Veredicto final:** **PATTERNS ONLY**. Es la referencia principal para el **agente** (target-state, reconcile, locks, health, API local, migraciones); no se copia código ni se adopta su runtime. Complementa a TomorrowOS, que aporta vocabulario/UX de pairing, forma de manifiesto y máquina de updates del player, pero cuya implementación de seguridad no se reutiliza.

---

## 10. Licencia, procedencia y atribución

- Clon: `references/balena-supervisor`, tag `v20.1.2`, commit `840b4ddd5f33eafdef7b25019d4e65899224a958` (2026-12-10).
- Licencia: Apache-2.0 (`LICENSE.md`; `package.json:5`). Copyright del proyecto balena-supervisor/balenaOS.
- No se copió código al proyecto; este informe es análisis y descripción de patrones.
- Si en el futuro se reescribe un fragmento derivado (p. ej. una función de backoff con jitter), incluir aviso en `THIRD_PARTY_NOTICES.md` con la licencia Apache-2.0, el copyright y una nota de cambios, y no usar marcas de balena.
- No se ejecutaron tests ni el supervisor; no se modificó `references/`.
