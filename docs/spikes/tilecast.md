# Spike en profundidad: Tilecast v1.6.0 (`references/tilecast`, commit `9b4d729`, 2026-12-05)

Análisis de solo lectura del repositorio clonado. Todas las referencias son relativas a
`/home/guillermo.../samba_media/references/tilecast/` salvo que se indique otra cosa.
Los documentos del producto (`docs/*.md` de `samba_media`) se usaron como criterio de comparación.

---

## 0. Resumen ejecutivo del informe

- **Qué es**: monolito modular auto-hospedado en Go (Chi + PostgreSQL + goose) que sirve API v1,
  Studio React/TS embebido y un protocolo de players nativos. **Una instalación = una organización**
  (`docs/architecture.md:3`, `docs/access-control.md:396`, `docs/screen-scopes.md:221`).
- **Tamaño real**: ~770k líneas de código fuente **sin tests** (server Go ~145k, dashboard TS/TSX
  ~167k, packages ~211k —muy inflado por clientes generados—, Edge Rust ~53k, crates Rust ~46k,
  Android Kotlin ~39k, Supervisor Go ~30k, plugins/widgets ~34k, resto ~45k) y **1.800+ funciones de
  test Go**, 562 archivos de test TS y 669 tests Rust. Monorepo con 11 módulos Go, 143 migraciones
  SQL y ~50 workflows de CI.
- **Madurez de ingeniería**: alta en disciplina (contratos versionados, generación verificada,
  tests de integración con Postgres, e2e Playwright, threat reviews, ledger de calificación).
  Pero es un producto joven (primer commit 2026-07-11, 2.250 PRs en 5 meses) y en evolución muy
  rápida, lo que encarece cualquier fork.
- **Gaps frente a nuestro producto**:
  - **Multi-tenant real**: no existe ni como abstracción; `organization_settings` es singleton y
    todo el modelo asume una organización. Habría que forkear profundo o usar instancia-por-cliente.
  - **Agente OS**: **no existe**. Ni reboot, ni screenshot de sistema, ni optimización, ni
    orquestación SambaPOS, ni Tailscale/remote access. Lo más cercano es Edge (Linux: `tilecastd`
    systemd no privilegiado + helpers root solo para updates/red) y Windows (proceso de sesión de
    usuario, sin servicio Windows). La “captura” es preview del propio player, no screenshot OS.
  - **Comandos firmados / anti-replay criptográfico**: no hay firma por comando; autenticación por
    bearer token de dispositivo sobre TLS (HTTP plano aceptado en LAN); idempotencia por clave en BD
    y ejecución at-most-once en el player.
  - **Version gating tipo `min_agent_version`/`min_player_version`**: no existe como campo de
    manifiesto; se sustituye por negociación de capacidades (schema versions, capabilities nativas,
    `player_version_code`) y compatibilidad de releases por familia/arquitectura/SDK.
  - **Shopify / SambaPOS**: 0 líneas de producto (solo una dependencia transitiva `Shopify/goreferrer`
    en `go.work.sum`). Sí hay un punto de integración útil: **Integration Tokens + Manual Table
    Data Source** (`docs/integrations.md`) para empujar filas desde SambaPOS.
- **Lo mejor reutilizable**: Studio/UX, modelo de contenido (playlists/layouts/schedules/takeovers),
  player runtime compartido y player Edge Linux, CRATE CAS offline, modelo de pairing/enrolamiento
  con código de 6 caracteres + poll secret + token de un solo uso, modelo de updates firmados
  (Ed25519 → ML-DSA-65) con canary y rollback Edge, SDKs Apache-2.0 y contratos OpenAPI.
- **Licencia**: AGPL-3.0-only para server/Studio/players/plugins empaquetados; Apache-2.0 solo para
  SDKs, contratos y OpenAPI (`LICENSING.md`). Uso comercial como SaaS con modificaciones obliga a
  ofrecer el código correspondiente a los usuarios de red; un fork profundo AGPL es una decisión
  estratégica, no solo técnica.
- **Veredicto**: **no forkear profundo el core para el MVP multi-tenant**. Para la demo de 1 semana:
  usar Tilecast tal cual (Container/demo + Edge y Android/FireTV o Browser Player) y construir
  alrededor solo un agente mínimo y el puente SambaPOS→Manual Table. Para el MVP: construir la capa
  propia (multi-tenant/RLS, agente OS, firma de comandos, OTA/version gating, remote access) y
  reutilizar de Tilecast lo Apache-2.0/patrones, o —si se acepta AGPL y operar el código abierto—
  integrar por API con una instancia por tenant. Estimación: demo 1 semana factible con 1 dev;
  MVP multi-tenant con agente real: **4–6 meses con 2–3 devs** si se envuelve/integra, **+2–4 meses
  y deuda perpetua** si se intenta fork profundo.

---

## 1. Arquitectura y stack real; tamaño; ejecución; calidad

### 1.1 Stack y topología real
- **Server**: Go 1.27 (`apps/server/go.mod:3`, `go.work` con 10 módulos), `chi/v5`, `pgx/v5`,
  `goose/v3` (migraciones embebidas), `coder/websocket`, `go-webauthn`, `wazero` (WASM de plugins),
  `sigstore-go`, `oras-go` (OCI), `cavast/apkverifier`, `libp2p/zeroconf` (mDNS). Monolito único que
  sirve API + Studio compilado + estáticos del Browser Player (`docs/architecture.md:3-9`,
  `deploy/docker/Dockerfile`).
- **Frontend**: React 19 + TypeScript 6 + Vite 8 + TanStack Query/Table + Tailwind 4 + shadcn/base-ui
  + i18next + zod + SQLite? no: nada de estado servidor; `apps/dashboard/package.json`. 718 archivos
  `.tsx` aprox., 1.248 archivos en `apps/dashboard/src` (incluye 154 JSON de i18n/fixtures).
- **Players**:
  - **Android/TV**: Kotlin/Compose (~39k LOC) + host nativo Rust de Player Core + WebView confiable
    (`apps/player-android`).
  - **Linux Edge**: Rust (~53k LOC en `apps/edge` + ~15k C del renderer WPE) con
    `tilecastd` (systemd, usuario `tilecast`), renderer WPE WebKit 2.54, helper remoto web aislado
    (`tilecast-web`), `tilecast-edge-update` root por socket, `tilecast-networkd` root para Wi-Fi.
  - **Windows**: Rust (~8.4k LOC) + WebView2 Evergreen, proceso de usuario, DPAPI
    (`apps/player-windows`, `docs/tilecast-windows.md`).
  - **macOS**: en desarrollo (~1.2k LOC Rust + objc2).
  - **Browser Player**: experimental (React/TS ~8.5k LOC + companion extension), capacidades
    limitadas (`apps/player-web`, `apps/server/internal/devices/browser_capabilities.gen.go`).
  - **Linux legacy Electron**: retirado en 1.6; se conserva solo para migración (`apps/player-linux`).
- **Crates Rust compartidos** (`crates/`): `player-types`, `player-state` (SQLite, migraciones),
  `player-cas` (content-addressable storage verificado), `player-client` (transporte HTTPS/WSS con
  rustls+aws-lc-rs post-cuántico), `player-core`, `player-release`, `webview-host`.
- **Runtime de presentación compartido**: `packages/player-runtime` (Lit + XState + scheduler
  monotónico, ~38k LOC) y `packages/presentation-model`, empaquetados como artefacto exacto que
  hospedan Electron, WPE (Edge), WebView2 (Windows) y WebView Android.
- **Supervisor (Tilecast Managed)**: Go (~30k LOC, `apps/supervisor`), corre como servicio systemd en
  el host Linux del **servidor**, gestiona Docker Compose/backups/TUF; no es un agente de
  dispositivos. Estado: “Release readiness (qualification pending)… no es un método de instalación
  público” (`docs/tilecast-managed.md:11-27`).
- **Extensiones**: 5 plugins first-party (`plugins/`: countdown-bar, emergency-alerts, forms,
  menu-board, room-sign), 21 widgets (`widgets/`), data sources declarativos, SDKs TS+Go
  (`packages/*-sdk`), packages externos OCI con provenance Sigstore y runtime WASM aislado.

### 1.2 Tamaño aproximado (LOC sin tests, `find ... | wc -l`)
| Área | LOC aprox. | Notas |
|---|---:|---|
| `apps/server` | 145.050 | Go; 52.408 en `internal/httpapi` |
| `apps/dashboard` | 167.457 | TS/TSX + i18n |
| `packages/` | 210.874 | `api-client` 117k (Go generado), `api-schema` 38k (TS generado), `player-runtime` 38k, SDKs ~20k |
| `apps/edge` | 53.186 (+14.8k C) | Rust + renderer WPE |
| `crates/` | 46.004 | Rust compartido |
| `apps/player-android` | 39.301 | Kotlin + Rust JNI |
| `apps/supervisor` | 30.265 | Go |
| `plugins` + `widgets` | 33.960 | 21.4k + 12.6k |
| `apps/player-linux` | 15.670 | legacy Electron retirado |
| `apps/player-windows` / `macos` / `web` | 8.375 / 1.181 / 8.525 | Rust / Rust / TS |
| `apps/cli`, `e2e`, `browser-companion`, etc. | ~12k | |
| **Total aprox.** | **~770k** | sin tests; el repo pesa 181 MB sin node_modules |

### 1.3 Cómo se corre
- **Demo**: `make demo` → `deploy/docker/compose.demo.yml` (Postgres 17 + server con
  `TILECAST_ENV=demo`, puerto loopback 18080, seed `kitchen-sink`: 13 pantallas simuladas, 4
  locations, 4 grupos, 5 playlists, 2 layouts, 3 schedules, 2 plugins). Auth sigue activa; el server
  crea sesión demo de Owner automáticamente. **No usar con datos reales** (`docs/demo-mode.md:7`).
  Los “players” son simuladores que usan el protocolo real de pairing/enroll/heartbeat/commands,
  pero no descargan medios ni renderizan (`docs/demo-mode.md`).
- **Producción simple**: `deploy/docker/compose.yml` con imagen publicada
  `ghcr.io/gbyo/tilecast-server:${TILECAST_VERSION:-stable}` + Postgres 17 + `/data` (media, updates,
  backups, secrets). Opcional perfil cloudflared.
- **Dev**: `make bootstrap`, `make dev-server`, `make dev-dashboard`, `make check`/`make build`
  (Node dashboard + Go binario + Gradle Android), `make test` (TS + Go + Python + Rust opcional).
  Toolchain: Go 1.27, Node 22 (Docker usa node:26), Rust 1.98, Java 17, FFmpeg/FFprobe.

### 1.4 Calidad de código
- **Tests**: 489 archivos `*_test.go` (1.804 funciones `Test*`), 562 archivos de test TS, 669
  `#[test]` Rust. Tests de integración reales contra PostgreSQL 17 en CI
  (`.github/workflows/ci-server.yml`), con opción `-race`; Playwright e2e, visual baselines y
  accesibilidad (`e2e/`, `e2e/visual/`, `@axe-core/playwright`).
- **Contratos**: `make generated-check` falla si un archivo generado está desactualizado; OpenAPI
  único (`docs/openapi.yaml`, 26.051 líneas, **428 paths**) compuesto desde `docs/openapi/core.yaml`
  (24.784 líneas) + fragmentos de plugins; clientes generados Go/TS; lint/compat OpenAPI; esquemas
  JSON versionados de manifiesto v1…v21 (`packages/manifest-schema/`).
- **Migraciones**: 143 archivos SQL `NNNNN_*.sql` con goose embebido; se aplican al arrancar.
- **CI**: ~50 workflows (server, dashboard, edge, windows, android, ios, player-web, plugins,
  widgets, supervisor, container, OpenAPI, CodeQL, releases, TUF…).
- **Deuda/observaciones**: el repo no tiene cabeceras SPDX en archivos (0 coincidencias en
  `apps/server/internal`); 0 TODO/FIXME en server; fuerte dependencia de fixtures/golden y del modo
  demo para e2e. Build del dashboard requiere >2 GiB heap (Docker fija 4 GiB). El dashboard pesa
  167k LOC (probablemente con i18n) — más caro de mantener que el server Go.

---

## 2. Multi-tenancy y RBAC

### 2.1 Tenancy: NO hay multi-tenant
- Diseño explícito: “modular monolith with one organization per installation”
  (`docs/architecture.md:3`). “One installation serves one organization. Roles and scopes are not a
  tenancy boundary” (`docs/access-control.md:396`, `docs/screen-scopes.md:221`).
- Evidencia de esquema: `organization_settings` tiene `singleton BOOLEAN PRIMARY KEY DEFAULT TRUE
  CHECK (singleton)` (`apps/server/internal/database/migrations/00001_foundation.sql:2-4`), con
  columnas `id`, `installation_id` y `pairing_enabled` añadidas en `00002_device_pairing.sql:2-5`.
  Todas las tablas llevan `organization_id UUID NOT NULL REFERENCES organization_settings(id)`
  (p. ej. `screens` en `00002_device_pairing.sql:11-13`, `locations` en `00051...:2-4`), pero
  **siempre hay una sola fila de organización**. No existe tabla `organizations`, ni `tenants`, ni
  `projects`, ni `clients`, ni RLS (no hay `ENABLE ROW LEVEL SECURITY` en migraciones).
- Auth de usuarios: tabla `users` sin `organization_id`; `sessions`; `first setup` crea “the single
  organization and owner” bajo advisory lock (`docs/architecture.md`, sección Authentication).
- Jerarquía real existente: **organización → locations (sitios) → screens → display groups
  (mirror/span)**, con schedules/targets por screen/group/location y overrides de policy por
  screen/group/org (`docs/architecture.md` §Scheduling and Display Groups; `00051_reusable_locations.sql`,
  `00085_display_groups.sql`, `00139_schedule_location_targets.sql`). No hay cliente→proyecto.
- **Implicación**: para “cliente → proyecto → sitio → dispositivo/pantalla” con aislamiento real
  habría que añadir `tenant_id`/`client_id`/`project_id` + RLS o filtros sistemáticos en 143
  migraciones, ~145k LOC de server, 428 endpoints, authz (`internal/authz`), cache keys del
  dashboard, manifests, assets, y todos los queries de dominio. Es un **fork profundo**, no una
  capa encima.

### 2.2 RBAC y scopes (lo que sí existe, y es bueno)
- Modelo de 3 piezas: **capability** (vocabulario cerrado en `internal/auth/capabilities.go`),
  **role** (5 built-in protegidos: Owner/Administrator/Editor/Contributor/Viewer + roles custom
  `custom.*`), **scope** (screen access y content access). Documentado en `docs/access-control.md`.
- **Screen access** (`docs/screen-scopes.md`, migración `00131`): policy explícita `all|restricted`
  con grants por location o display group; “missing policy reaches nothing”; resolución en
  `internal/authz` (tabla `objectRules` en `internal/httpapi/authorization.go`, validada por tests).
- **Content access** (`docs/access-control.md:161-260`): restringe Media/Widgets por folders/tags.
- Delegación: nadie otorga más de lo que tiene; Owner reservado para `system.backups`,
  `integrations.manage`, `player.releases`, `plugins.deliveries.manage`; no auto-cambio de rol/scope;
  último Owner protegido.
- **Limitaciones documentadas** (críticas para aislamiento):
  - Reportes históricos de Activity (proof of play, uptime, compliance, incidents, audit log)
    **no están filtrados por screen access** (`docs/screen-scopes.md:208-218`,
    `docs/access-control.md:381`); “do not use screen access as a confidentiality boundary for
    historical reporting”.
  - Content access no cubre Data Sources, playlists ni Layouts; collections son library-wide
    (`docs/access-control.md:383-395`).
  - Roles y scopes son de organización, no de tenant.
- **Riesgos de aislamiento si se multi-tenant-ea por instancia**: cada instancia tiene su propio
  Postgres/DB y `/data`; es el único aislamiento “real” hoy, a costa de operar N servidores (o N
  stacks en un cluster) y una capa de control central propia (routing por tenant). SSO entre
  instancias, cuotas y upgrades quedan por construir.
- **Veredicto sección**: el RBAC intra-organización es sólido y probablemente superior a lo que
  construiríamos desde cero; el multi-tenant de clientes/proyectos **no existe**.

---

## 3. Enrolamiento/pairing y auth de dispositivos

### 3.1 Flujo exacto (código + docs)
1. `GET /api/v1/system/identity` público → `installation_id`, nombre de organización, API version,
   `pairing_enabled` (`internal/devices/service.go:55-76`; `docs/player-protocol.md:33-43`).
2. Player crea sesión: `POST /api/v1/player/pairing-sessions` con metadata validada
   (`validateMetadata`, `service.go:82-138`). Server genera:
   - **código visible de 6 caracteres** sobre alfabeto inequívoco de 31 símbolos
     `23456789ABCDEFGHJKMNPQRSTUVWXYZ` (`internal/devices/secrets.go:12,33-52`) → ~29,7 bits de
     entropía, hasheado SHA-256 e indexado único (`code_hash BYTEA UNIQUE`).
   - **poll secret** aleatorio de 32 bytes (base64url), guardado solo como hash
     (`poll_secret_hash`).
   - **TTL 10 minutos** (`PairingLifetime = 10 * time.Minute`, `devices/types.go:15`;
     `docs/player-protocol.md:42`). El Player usa `expiresAt - serverTime` para no depender de su
     reloj. Solo la sesión pendiente/aprobada más reciente por `player_installation_id` es
     accionable; crear una nueva expira las anteriores (`service.go:108`).
   - Límites de intentos: no hay contador por sesión, pero sí rate limit HTTP por IP: pairing
     10/min, auth 10/10min, resolución de códigos 30/10min, operaciones 60/min
     (`internal/httpapi/server.go:241-245`, `middleware.go:53-127`). El rate limit es **en memoria
     por proceso** (se reinicia con el server; no compartido entre réplicas).
3. Studio (Owner/Administrator; o cuenta restringida según reglas de `docs/screen-scopes.md:107-131`)
   resuelve el código, revisa metadata y aprueba/rechaza (`service.go:400-445`). La aprobación
   registra `approved_by_user_id`, `resulting_screen_id`, modo de pairing (nuevo, recovery, hardware
   replacement).
4. Player hace polling con `Authorization: Pairing <poll-secret>` (el código visible no puede
   pollear). El primer poll aprobado marca `claimed` y devuelve **enrollment token de un solo uso**
   (`docs/player-protocol.md:37-40`; `credentials.go:68`).
5. `POST /api/v1/player/enroll` canjea el token una sola vez: crea credencial
   `tc_device_<ulid-public-id>.<secreto-base64url-32B>`, guarda solo SHA-256 del secreto, limpia
   `enrollment_token_hash = NULL` (`credentials.go:156`; `secrets.go:80-98`), revoca credenciales
   previas si aplica (repair/replacement) en la misma transacción.
6. El Player guarda la credencial: Android Keystore AES-GCM; Windows DPAPI user-scoped; Edge archivo
   `0600` en `/var/lib/tilecast-edge/identity/device-credential`; Browser Player usa cookie de
   sesión HttpOnly/SameSite=Strict + clave P-256 en IndexedDB (`docs/device-credential-security.md`).

### 3.2 Revocación, rotación, auth de requests
- **Revocación**: `revoked_at` en `device_credentials`, cierra el WebSocket activo; requests
  posteriores reciben `device_credential_revoked`; el player borra la credencial y muestra nuevo
  código de pairing para el mismo server (`docs/device-credential-security.md:9-14`).
- **Rotación**: no hay rotación periódica de credencial; se rota al re-parear / “Repair and replace
  credential” / reemplazo de hardware. `disable` es reversible y conserva credencial; `revoke` es
  permanente (`docs/device-credential-security.md`).
- **Auth de player**: `Authorization: Bearer tc_device_...`; comparación en tiempo constante del
  SHA-256; las cookies de Studio nunca se aceptan en endpoints de player (`docs/player-protocol.md`
  §Authenticated connection). WebSocket `/api/v1/player/socket` protocolo v1.
- **Verificación de identidad del servidor**: el Player lee `/api/v1/system/identity` sin credencial
  antes de enviar la credencial; refresca cada 5 s en ráfagas; si cambia el `installation_id` se
  detiene y avisa mismatch; 401/403 se confirman con nueva lectura de identidad para no borrar una
  credencial válida tras un reset de BD o cambio de host (`docs/device-credential-security.md`
  §Identity changes). Diseño cuidado; límites reconocidos: sobre HTTP plano en LAN el ID es copiable
  y la ventana de 5 s permite a un servidor sustituto recibir la credencial (este no la conoce y
  responde 401).
- **Firma de requests**: no hay firmas por request/mTLS. La seguridad del canal depende de TLS
  (opcional: se admite HTTP local). No hay `HMAC`/nonce por request; la protección anti-replay es
  stateful (idempotencia en servidor, ejecución at-most-once en player).
- **Un solo uso**: sí para enrollment token y pairing poll claim; código visible queda ligado a la
  sesión aprobada/consumida. Repetición de enroll devuelve conflicto/`already claimed`.
- **Evidencia de calidad**: tests de integración de pairing (creación/expiración/aprobación/repair/
  replacement/revocation) en `internal/devices/*_integration_test.go`; tests de pairing en Edge
  (`apps/edge/tilecastd/tests/pairing.rs`) y Core.

---

## 4. Comandos remotos

### 4.1 Catálogo soportado (~35 tipos, `internal/httpapi/operations.go:28-50`)
- Player/gestión: `sync_now`, `reload_playback`, `identify_screen`, `clear_media_cache`,
  `clear_website_data`, `disable_playback`, `enable_playback`, `install_player_update`.
- Recuperación/watchdog: `retry_player_recovery`, `exit_safe_mode`, `recreate_renderer`,
  `recreate_playback_session`, `restart_activity`, `restart_player_process`,
  `resynchronize_player`, `run_player_self_test`, `retry_current_item`, `skip_current_item`.
- Energía: `power_assist_sleep`, `power_assist_wake`.
- Autostart Linux: `install_autostart`, `remove_autostart` (Android responde
  `unsupported_command`; en Edge también `unsupported_command` según `tilecast-edge-next.md`).
- AirPlay: `prepare_airplay_session`, `stop_airplay_session`, `test_airplay_support`.
- Display control (CEC/DDC): `display_power_on/off`, `display_set_input`, `display_set_volume`,
  `display_mute/unmute`, `display_set_brightness`, `display_probe`.
- Presentation Network: `provision_presentation_network`, `test_presentation_network` (solo
  identificadores/timeout; la credencial Wi-Fi se obtiene por canal autenticado propio).
- Browser Player: solo `sync_now`, `reload_playback`, `identify_screen`, `retry_current_item`,
  `skip_current_item` (`internal/devices/browser_capabilities.gen.go:41-47`);
  `PlatformSupportsCommand` rechaza el resto antes de encolar (`devices/commands.go:67-70`).
- **No existen**: shell, reboot, screenshot de sistema, shutdown, configuración de red/firewall/
  usuarios, optimización, start/stop del player como proceso OS.

### 4.2 Cola, entrega, ack, resultado, idempotencia, TTL
- Tabla `player_commands` (`migrations/00007_emergencies_and_player_commands.sql:36-59`):
  `state` en `pending|delivered|acknowledged|running|succeeded|failed|expired|cancelled`
  (nota: el catálogo v1 de nuestro doc usa más estados; mapea razonablemente), `idempotency_key`
  único por `(screen_id, idempotency_key)`, `payload jsonb`, `expires_at`, timestamps,
  `attempt_count`, `safe_result_code/message`.
- **Encolado**: único path `EnqueuePlayerCommand` (`devices/commands.go:35-116`) con advisory lock
  por pantalla, verificación de pantalla no archivada, capability de plataforma, idempotencia
  (reintento devuelve el comando original si tipo+payload coinciden; si no, `ErrCommandConflict`),
  límite de pendientes por pantalla (`TILECAST_MAX_PENDING_COMMANDS_PER_SCREEN`, default 50),
  inserción y auditoría (`command.created` + eventos específicos de cache/disable/enable). Notifica
  al player por WS (`commands.available`) y el player también pollea.
- **TTL**: default 10 min (`TILECAST_DEFAULT_COMMAND_EXPIRY_MINUTES`), configurable; updates 7 días
  (`httpapi/updates.go:493`, `:782`, `:1010`). `expires_at > created_at` constraint; el servidor
  expira/ignora vencidos.
- **Entrega/ack/resultado**: endpoints de player `GET /api/v1/player/commands`,
  `POST /player/commands/{id}/acknowledge`, `POST /player/commands/{id}/result` (`docs/api.md:472`);
  Studio lista por pantalla (`internal/httpapi/operations.go:421`).
- **Idempotencia en el player**: Player Core/Edge persisten `idempotencyKey` en SQLite (migración
  0003) y ejecutan **at-most-once**: marcan `executing` antes de ejecutar; si el proceso muere y
  encuentra un registro `executing`, reporta `command_interrupted` y no re-ejecuta; redelivery de
  clave completada devuelve el resultado almacenado (`docs/tilecast-edge-next.md`, sección
  Commands).
- **Auditoría**: inserciones en `audit_logs` con actor (o `system` si es package call), recurso
  `player_command`/`screen`; historial de comandos retenido 30 días por defecto
  (`TILECAST_COMMAND_RETENTION_DAYS`).

### 4.3 Firma/cripto/anti-replay
- **No hay firma criptográfica por comando** (nada de Ed25519/ML-DSA sobre payloads de comando).
  Los payloads contienen solo identificadores, versión/hash esperados, modo y expiración; no URLs,
  credenciales ni rutas (`docs/device-credential-security.md:38`). La integridad depende de TLS +
  bearer token de dispositivo. **No hay nonce/timestamp anti-replay por comando**; la protección es
  la clave de idempotencia + estado durable.
- **Riesgo**: un dispositivo comprometido o un token filtrado puede pedir/confirmar comandos de su
  propia pantalla; si se opera HTTP en LAN, el token es interceptable. No hay firma de servidor a
  player (el player confía en el canal + verificación de `installation_id`).

### 4.4 Qué falta para nuestro catálogo v1 (`docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`)
| Comando v1 | Estado en Tilecast | Gap |
|---|---|---|
| `heartbeat`/telemetría | Player heartbeat + WS + telemetría amplia (CPU/RAM/disco, versiones, display, proof of play) | No existe heartbeat de **agente OS** separado (solo player) |
| `screenshot` | Equivalente parcial: **live preview** del propio player (lease 60 s, JPEG ≤500 KB, 960×540; `docs/live-previews.md`) y **Watch Live** streaming efímero (MJPEG/H.264 por WS) | No es comando genérico, no captura pantalla del SO/otras apps, no es Windows service; captura Windows/Edge física pendiente de calificar |
| `reboot` | **No existe** | Construir agente OS con privilegios + política/aprobación + reincorporación |
| `start_player` / `restart_player` | `restart_player_process` (player se auto-reinicia), `recreate_playback_session`, `reload_playback`; arranque por systemd (Edge) o Startup task MSIX (Windows) | No hay agente que inicie/detenga el kiosco ni verifique proceso/sesión |
| `load_content` | Cambio de manifiesto server-side + `sync_now`/`reload_playback`; activación atómica tras verificar size+SHA-256 | No hay campo de versión mínima de agente/player en manifiesto |
| `get_player_state` | Heartbeat/telemetría + Activity + diagnóstico | Equivalente vía telemetría; no como comando |
| Firmados/anti-replay/TTL/idempotencia/auditoría | Idempotencia, TTL, auditoría, at-most-once ✅; firma por comando ❌; anti-replay cripto ❌ | Añadir firma de comando y claves de agente si el requisito es estricto |
| Version gating `min_agent_version`/`min_player_version` | No como campos de manifiesto; sí negociación de capacidades (schema versions 1–21, `nativePresentationCapabilities`, `webRuntimeVersion`) y chequeo `player_version_code` en casos puntuales (`internal/playlists/service.go:1360`) | Construir gating explícito de versiones de agente/player |

---

## 5. Contenido, player, offline y sync tipo Shopify

### 5.1 Modelo de contenido
- Entidades: media/assets + variantes (transcode/remux con FFmpeg/FFprobe, perfil H.264 1080p60),
  playlists con revisiones y drafts, layouts con revisiones inmutables y SHA-256 canónico,
  schedules con intervalos half-open y precedencia determinista (priority → specificity → start →
  id), campaigns, display groups (mirror/span), takeovers (operator/emergency/life_safety/
  automation) y quick present, content review/aprobaciones con snapshot canónico, content health,
  Activity/proof-of-play, incidents, notifications.
- **Scheduling** resuelto en servidor (`internal/scheduling`, `internal/playbackplan`), con
  explicación (`scheduling.Explain`); reglas de calendario con DST (ocurrencia temprana para start,
  tardía para end). Manifests por pantalla con selectividad estricta (solo schedules/playlists/
  layouts/assets/datasets relevantes a esa pantalla).
- **Publicación/revisión**: editorial con snapshots inmutables, historial append-only, rollback
  creando nueva revisión (no mueve punteros); drafts optimistas con revisión; restore crea draft.
- **Widgets/Data Sources/Apps**: 21 widgets V2, apps nativas (Clock/Date/QR/Ticker/Website/YouTube),
  data sources: Calendar, RSS, Atom, JSON, CSV, transit, air quality, weather, manual table, feeds
  de plugins; `internal/contentdefs` como catálogo de release; manifests v13–v17+ (hasta v21) con
  árbol nativo provider-neutral; widgets con capability exacta y presentación de compatibilidad
  para players viejos.
- **Website/YouTube**: URL normalizada en servidor sin fetch (evita SSRF), allowlist exact-host,
  variables `{screen.id}`, `{date}`, `{data.*}` en query; aislamiento web en helpers (Edge
  `tilecast-web`, WebView2 child views).

### 5.2 Manifiesto/hash/versionado/caché/offline
- **Manifest version por pantalla** persistido, avanza solo si cambia asignación o revisión
  relevante; reads idempotentes con ETag estable; WS solo avisa `manifest.changed`, polling de
  reconciliación como fallback (`docs/architecture.md` §Player enrollment and playback).
- **Player Core** guarda manifiesto y estado durable; un manifiesto pendiente solo se activa tras
  preparar/verificar todos los archivos requeridos (tamaño + SHA-256) y de forma durable; el
  manifiesto activo previo sigue disponible para offline; nunca reemplaza con layout inválido o
  incompleto.
- **CAS**: `crates/player-cas` — content-addressable store con verificación, objetos inmutables,
  descargas parciales con resume (`If-Range`), pins, eviction LRU con límites de caché y reserva de
  espacio, multi-source fetch, reconciliación tras crash, apertura segura (sin symlinks/FIFOs).
  Edge usa `edge-cas` como adaptador. Configuración de caché por pantalla/grupo (p. ej.
  `default_cache_bytes` 8 GiB, `minimum_free_storage_bytes` 1 GiB en `00001_foundation.sql:9-10`).
- **Modos de reproducción**: playlist fullscreen y layouts multi-zona con zonas de playlist, apps,
  assets y primitivas; websites/YouTube; fallback de imágenes para fuentes; safe mode/recovery
  ladder; active hours (rest surface); disabled surface; takeovers; **Span video walls**
  (`docs/span-video-walls.md`) con canvas lógico + viewport por panel, pre-corte de vídeo por panel
  en servidor; sincronización mirror/span con reloj compartido y playback epoch; multi-monitor
  nativo real: **no** hay un player manejando varios monitores como pantallas lógicas; se modela
  como varias pantallas/grupos (Span para muros).
- **Players offline**: reproducción desde estado local verificado; Edge/Windows/Android mantienen
  última activación válida; Browser Player solo mantiene última activación verificada (no evalúa
  schedules futuros offline, `browser_capabilities.gen.go:12-16`).

### 5.3 Sync tipo Shopify
- **No existe** integración Shopify (0 código de producto). Tampoco SambaPOS.
- Puntos de extensión utilizables:
  1. **Integration Tokens** (`Authorization: Bearer tci_...`, capabilities cerradas
     `data_source:write` y `activity:read`; `docs/integrations.md`) para reemplazar filas de un
     **Manual Table Data Source** desde un servicio externo (ideal para menú/precios desde
     SambaPOS hacia el widget `menu-board`).
  2. **Plugins/data sources**: plugin API 3 con conexiones OAuth2 salientes, feeds con caché e
     invalidación de manifests (`docs/plugin-feeds.md`, `docs/plugin-connections.md`), outbound HTTP
     con protección SSRF (`internal/outbound`).
  3. **Webhooks de notificación** salientes HMAC-firmados (`internal/notify/webhook.go`) y webhooks
     entrantes de plugins con verificación Standard Webhooks (`internal/webhookauth`).
  4. API REST completa (428 paths) con OAuth/PAT para orquestar publicación de contenido desde
     nuestro backend.
- Lo que **no** cubre: sincronización de catálogo Shopify (productos/precios/medios) con mapeo/diff/
  overrides, ni publicación selectiva multi-perfil; habría que construirlo como servicio externo o
  plugin.

---

## 6. Players soportados y madurez

| Plataforma | Estado real | Evidencia |
|---|---|---|
| **Android TV / Google TV / Fire TV** | Player principal maduro: Kotlin/Compose + Rust Core, Keystore, kiosco gestionado (device policy/lock task), accesibilidad opcional, watchdog/recovery ladder, actualización APK in-app con `PackageInstaller` (puede requerir confirmación del usuario según OS), boot recovery, preview PixelCopy | `apps/player-android`, `docs/android-development.md`, `docs/reliability-and-power.md` |
| **Linux Edge** | **Production-ready acotado**: decisión de producción 2026-11-30 para perfil de referencia **Debian 13 + Intel i915 DRM/KMS + HDMI** (experiencia de campo en escuela, no qualification exhaustiva). ARM64, otras GPUs, Wayland de escritorio, CEC/DDC/Wi-Fi/sync/rotated walls/capture requieren calificación pendiente; soak 24–72 h no ejecutado | `docs/tilecast-edge-qualification.md:8-40`, `docs/tilecast-edge-next.md:7` |
| **Linux Electron legacy** | Retirado en 1.6; solo migración/import legacy | `README.md`, `apps/player-linux` |
| **Windows 10/11 x64/ARM64** | Código completo (Rust + WebView2, DPAPI, single-instance, kiosk borderless, sleep inhibition, autostart MSIX, relaunch tras crash/reboot vía RegisterApplicationRestart, actualización MSIX). **PERO la qualification física está PENDIENTE**: todas las filas de stage 6 rendering y 1.0 physical release gates (reboot/autostart, fullscreen, offline cold boot, image/video, widgets, layouts, websites, YouTube, sync, takeover, preview, watch live, signed update, soak…) figuran `pending` en x64 y ARM64. Riesgos: sin file-chooser cancelable en WebView2 remoto, plugin externo no habilitado hasta calificar, power assist no soportado | `docs/tilecast-windows-qualification.md:21-43,93-120`, `docs/tilecast-windows.md` |
| **macOS** | En desarrollo (Rust + objc2 + webview-host), sin qualification | `docs/tilecast-macos.md`, `apps/player-macos` |
| **Browser Player** | Experimental: PWA + cookie segura + clave P-256, sin captura/screenshot, sin websites, sin sync playback, sin display control, sin updates nativos, offline condicional (persistent storage), sin evaluación futura de schedules | `apps/player-web`, `apps/server/internal/devices/browser_capabilities.gen.go` |

- **Kiosco/watchdog/autoarranque**: Android lock task + Accessibility/recovery; Edge systemd
  (`tilecast-edge.service` Type=notify + watchdog); Windows startup task MSIX + single instance +
  `RegisterApplicationRestart`; Browser Player no kiosco OS real.
- **Preview/live**: still preview por lease 60 s + Watch Live streaming MJPEG/H.264 por WS; Edge
  captura buffer WPE presentado; Windows implementado pero su calificación física (item 15) está
  pendiente; Android PixelCopy; Browser no soporta.
- **Validación Windows**: “production-ready” **no** está demostrado en el repo; el propio ledger
  exige evidencia física fechada por arquitectura y ninguna figura registrada.
- **Multi-monitor / video walls**: grupos Mirror (sync) y Span (canvas + viewports, hasta N
  pantallas/paneles preparados por servidor); no hay player multi-salida en un solo host; un panel
  Span requiere manifest schema 15+.

---

## 7. Agente OS / nivel sistema

### 7.1 ¿Existe un agente separado del player?
- **No como producto.** No hay binario “agent” con servicio Windows/systemd que haga heartbeat,
  comandos OS, reboot, screenshot, optimización o kiosco SambaPOS. `grep` de `sambapos` = 0,
  `shopify` = 0 (producto), `tailscale` solo aparece en detección de interfaz VPN del Supervisor
  (`apps/supervisor/internal/netinfo/netinfo.go:102`) y docs de Managed (`docs/tilecast-managed.md:536`).
- Lo más cercano:
  - **Edge (Linux)**: `tilecastd` corre como `User=tilecast` (no root) en systemd; el renderer WPE
    no tiene credencial; helper `tilecast-edge-update` root socket-activated solo para updates
    firmados/rollback; `tilecast-networkd` root para perfiles NetworkManager con nombre Tilecast;
    display control vía grupo `tilecast-display`/udev (CEC/DDC); idle inhibit vía logind; sesión
    gráfica/sesión bridge opcional. No gestiona servicios del SO, reboot, optimización, ni otros
    procesos.
  - **Windows**: `tilecast-windows.exe` es un proceso **por sesión de usuario**, no un servicio
    Windows. Hace sleep inhibition (`SetThreadExecutionState`), kiosco fullscreen, autostart vía
    startup task del MSIX, relaunch por `RegisterApplicationRestart`. No tiene privilegios de
    administrador ni ejecuta reboot/screenshot/servicios. Responde `unsupported_command` a
    `power_assist_*`.
  - **Supervisor (Managed)**: servicio systemd del **host del servidor** (no de dispositivos), con
    API local restringida, Compose, backups, red, TUF; no es agente de flota.
- **Captura tipo screenshot**: solo preview del contenido renderizado por el propio player (lease,
  960×540, 500 KB) y Watch Live; no captura escritorio/sistema ni apps ajenas.

### 7.2 Cómo se extendería
- **Opción recomendada (construir agente propio, Go)**: servicio Windows (LocalSystem/servicio
  dedicado con privilegios mínimos) y systemd Linux, separado del player, con:
  - enrolamiento y credencial propios (reutilizar patrón pairing de Tilecast o registro con token
    de un solo uso y rotación),
  - heartbeat/telemetría de SO, cola/polling de comandos allowlist (reboot, screenshot real,
    start/stop/restart del kiosco/player, set display, diagnóstico),
  - ejecución idempotente con TTL y auditoría, rollback de optimización,
  - auto-update firmado con rollback (reutilizar el modelo de release envelopes y/o TUF).
  Se puede integrar con Tilecast de dos formas: (a) extender el server Go con un dominio
  `agents`/`agent_commands` y endpoints propios (fork), o (b) construir un microservicio de agentes
  independiente que use el tenant/RBAC propio y, si acaso, llame a la API de Tilecast para asociar
  `screen_id`.
- **Kiosco SambaPOS**: el agente debe desplegar/configurar/verificar/rollback del cliente SambaPOS y
  su configuración de impresoras/terminal en la misma máquina; Tilecast no aporta nada de esto
  (el plugin `menu-board` y Manual Table Data Source solo sirven para *mostrar* menú en pantalla).
- **Remote access (Tailscale/SSH/RDP/RustDesk)**: inexistente; el agente/bootstrap propio debe
  aprovisionarlo (el repo solo tiene detección de prefijos VPN y guías de red del Supervisor).
- **Optimización**: inexistente salvo “System settings” del Supervisor para el servidor (tuning de
  env/upload/cache). No hay perfiles de optimización de dispositivos, dry-run ni rollback.

### 7.3 Qué no cubre Tilecast
- Servicio Windows con privilegios / Session 0 vs Session 1 / UAC — nada (la doc de nuestro
  proyecto lo advierte: `docs/WINDOWS_SESSION0_SESSION1_CHROME_KIOSK.md`).
- Screenshot del escritorio real, reboot/shutdown, shutdown de servicios, cambios de red/firewall/
  usuarios, políticas de energía del SO (solo sleep inhibition en Windows, CEC/DDC en Edge),
  optimización reversible de servicios/autostart/caches/swap, despliegue de SambaPOS, Tailscale/
  SSH/RDP, inventario de hardware del SO más allá del heartbeat.
- No hay agente para macOS ni Linux de escritorio arbitrario (solo Edge en perfil DRM).

---

## 8. OTA / actualizaciones

### 8.1 Mecanismo exacto
- **Modelo único** en `internal/updates` + `httpapi/updates.go` + `internal/releasesignature`:
  - **Fuente 1**: releases de GitHub del repo fijo `gbyo/tilecast` (paginado 5×100), por familia
    (`android`, `edge`, `windows`, `electron-linux` legacy) y arquitectura; canales `stable` /
    `beta` (pre-release); refresh si catálogo vacío o >15 min; GitHub OAuth device flow opcional o
    `TILECAST_GITHUB_TOKEN`.
  - **Fuente 2**: **upload directo** de 3 archivos (artefacto + `*.json` + `*.json.sig`) por Owner
    (`POST /api/v1/player-releases/upload`) o token CI (`TILECAST_RELEASE_PUBLISH_TOKEN`) o CLI
    (`apps/server/cmd/tilecast-release-verify`). Ambos convergen en un modelo verificado y caché
    privada bajo `/data/updates`.
- **Contrato de release** (`docs/player-updates.md`): JSON schema-1 firmado con `playerFamily`,
  version code/name, channel, artifact name/size/SHA-256, y campos extra por familia (Android:
  package `org.tilecast.player`, minSdk 23, signing cert SHA-256; Edge: hash del manifiesto de
  release y SBOM + schema DB; Windows: package MSIX). Version code = `(MAJOR*1e6+MINOR*1e3+PATCH)*100
  + slot` (slot 99 Stable, N Beta). Debe ser creciente por familia/arquitectura.
- **Firma**: históricamente **Ed25519** sobre los bytes exactos del JSON. `TILECAST_UPDATE_MANIFEST_PUBLIC_KEY`
  sobreescribe la clave pública Ed25519 embebida (`internal/config/trusted_update_key.go`) para
  builds custom. Desde 1.6.0 hay **política ML-DSA-65 pineada** en
  `internal/releasesignature/player-release-policy.txt`:
  `ML-DSA-65:100600099:<pubkey-base64>` (bridge cutoff 100600099; 2.625 bytes). `ConfiguredPolicy`
  (`signature.go:20-30`) permite override por `TILECAST_PLAYER_RELEASE_ML_DSA_POLICY` **solo si la
  política oficial embebida está vacía**; una vez embebida no se puede desactivar. `Verify`
  (`signature.go:84-110`): versiones `> cutoff` exigen firma `ML-DSA-65:<base64>`; versiones
  históricas usan Ed25519. El emisor (`cmd/tilecast-release-verify --sign-key --ml-dsa-policy`) usa
  `mldsa.SignDeterministic`. La clave ML-DSA-65 oficial está en el repo (pública); la privada solo
  en secretos de CI.
- **Verificación por plataforma**: Android valida firma del manifiesto + SHA-256 APK + package name
  + version code + minSdk + **certificado de firma APK** contra huella fija + `PackageInstaller`
  (sin cuenta Google Play). Edge valida envelope firmado + manifiesto de release interno + SBOM +
  archivo; instalador root `tilecast-edge-update` en `/opt/tilecast-edge/<version>/` con
  self-test, activación side-by-side, confirmación provisional y **rollback automático** por guard
  si no confirma en ventana (120 s de evidencia de reproducción/daemon vivo). Windows valida MSIX
  firmado (identidad publisher MSIX) + envelope + SHA-256.
- **Entrega**: comando `install_player_update` por la cola normal (TTL 7 días), payload con solo
  IDs/versión/hash/modo; descarga por rangos autenticados desde el **servidor propio** (nunca
  GitHub desde el player); modos `install_now`, `download_only`, `maintenance_window`; progreso de
  descarga reportado; Android tiene fallback de confirmación de usuario y marker durable de staging.
- **Settling**: Android/Windows se consideran éxito cuando el player reconecta con versión esperada,
  uptime ≥120 s, sin safe mode ni error de update (o reconciliación acotada <5 min); Edge solo
  mediante reporte explícito `succeeded` tras confirmación; un fallo de canary pausa el rollout.

### 8.2 Rollback, canary, anti-downgrade, A/B
- **Canary**: sí, cohorte canary determinista de 1–50 pantallas, fases `canary` → `full`, pausa
  automática si un canary falla o no reconecta en 10 min (`httpapi/updates.go:388-510, 539-580,
  973-1017`; `docs/player-updates.md`). Sin control de % progresivo automático más allá de la
  cohorte canary.
- **Anti-downgrade**: sí; el version code debe crecer por familia/arquitectura; firmas inválidas,
  downgrades, drafts, repos no fijos, assets no esperados, SDK incompatible y certificados
  incorrectos se rechazan (`docs/player-updates.md`). Cancelar un deployment no revierte lo ya
  instalado; no existe endpoint “rollback a versión anterior” en servidor (un downgrade se rechaza).
- **Rollback**: automático solo en Edge (side-by-side + guard, `docs/tilecast-edge-update-threat-review.md`);
  en Android/Windows un update fallido se reintenta o se publica una nueva versión superior. El
  servidor (Managed/Supervisor) tiene rollback de su propio stack vía backups/snapshots; no es OTA
  de players.
- **A/B**: Edge usa side-by-side de releases en `/opt/tilecast-edge/<version>` con activación y
  rollback; Windows MSIX/Android usan el mecanismo de la OS (sin A/B de particiones propio).
- **TUF / ML-DSA-65 en Managed**: `apps/supervisor/internal/release` + `deploy/managed/tuf/`
  (repo TUF con root de 5 claves ML-DSA-65 y umbral; `go-tuf/v2`), usado **solo** para releases de
  Tilecast Managed (Supervisor/server host), no para players. No existe `tilecast-tuf` como repo
  separado en este clon; el TUF vive en `deploy/managed/tuf`.
- **Estado de la política ML-DSA**: política oficial embebida con bridge `1.6.0` (code 100600099);
  la cualificación del bridge y de releases posteriores en dispositivos físicos sigue abierta según
  `docs/cryptographic-inventory.md` (“Qualify the bridge and subsequent release in Release process”).
- **Gaps para nuestro requisito OTA**: OTA del **agente OS** (no existe), canal de releases propio
  (hoy repo fijo `gbyo/tilecast` o upload), rollback generalizado Android/Windows, y version gating
  por `min_agent_version`/`min_player_version` en manifiesto de contenido.

---

## 9. Seguridad

### 9.1 Autenticación y sesiones
- Password Argon2id con salt único (`internal/auth/password.go:30-31`), longitud 12–1024
  (`auth/service.go:457`). Sesiones opacas en BD (solo SHA-256 del token), cookie HttpOnly,
  SameSite=Strict, `TILECAST_SESSION_TTL` default 24h (compose), CSRF token por sesión obligatorio
  para mutaciones; sesiones revocables; primer setup atómico con advisory lock.
- **MFA**: TOTP, passkeys WebAuthn (posible login sin usuario), recovery codes de un solo uso;
  challenge corto de un solo uso entre password y sesión; `go-webauthn/webauthn`; política de
  organización como flag de sesión (no bloqueo de login) (`docs/multi-factor-authentication.md`,
  `internal/auth/mfa.go`). Passkeys no disponibles en HTTP plano LAN (se reporta al arrancar).
- **Tokens de programa**: Personal Access Tokens (grant genérico, scopes `read/write/admin` como
  techo adicional), OAuth2 authorization code + PKCE S256 para clientes first-party (`tilecast-cli`,
  `tilecast-mcp`, `tilecast-ios`), integration tokens `tci_...` con capabilities cerradas
  (`docs/integrations.md`, `docs/api.md:240`). Roles/capabilities se resuelven en vivo en cada
  request.
- **Rate limits**: en memoria por proceso (`httpapi/middleware.go:53-127`): auth 10/10 min, pairing
  10/min, code 30/10 min, operations 60/min, install 60/min, webhook por dirección
  (`httpapi/server.go:241-249`). Setup code lockout 15 min (`auth/setupcode.go:26`); challenge MFA
  exhaustable. No hay rate limiting distribuido ni por cuenta persistente; keys por `RemoteAddr`
  (requiere `TILECAST_TRUSTED_PROXIES` bien configurado).

### 9.2 Secretos y KEK
- **Plugin secrets** (`internal/pluginsecrets`): KEK de 256 bits en archivo `TILECAST_SECRETS_KEY_FILE`
  (`/data/secrets/kek.json` por defecto), nunca en PostgreSQL/log/audit/backup; cada secreto se
  sella con AES-256-GCM bajo un DEK, y cada DEK se envuelve (wrap) con la KEK actual; rotación de
  KEK re-envuelve DEKs; AAD ligado a IDs de DEK/KEK; archivo soporta KEKs anteriores
  (`pluginsecrets/keyfile.go:6-14`, `envelope.go`). Backup: “Encrypted plugin secrets ride in the
  snapshot; the manifest names the…” (`internal/backup/dump.go:52`) → el backup contiene secretos
  cifrados; la KEK no está en el backup (hay que respaldarla aparte).
- **Presentation Network**: credenciales Wi-Fi cifradas AES-256-GCM con clave
  `TILECAST_PRESENTATION_NETWORK_KEY`; solo se entregan por endpoint autenticado de player; Studio/
  auditoría ven metadata redactada (`docs/architecture.md`, `internal/presentnet`).
- **Credenciales de dispositivo**: hash SHA-256, nunca en logs; almacenamiento OS (Keystore, DPAPI,
  archivo 0600). **GitHub token** en `/data/updates/github-oauth.json` permisos owner-only.

### 9.3 CSRF/XSS/SQLi/headers
- CSRF: obligatorio en mutaciones de sesión; bearer-auth no requiere CSRF (documentado).
- XSS: React escapa por defecto; CSP específicos para dashboard (`httpapi/middleware.go:24-27`:
  CSP, Referrer-Policy same-origin, X-Frame-Options DENY), preview frame, studio frame, plugin
  assets (`CSP default-src 'none'; sandbox`), player frames, install script. Plugins de Studio
  corren en iframes sandbox con CSP (`docs/widget-sandbox-threat-model.md`).
- SQLi: queries con placeholders `$n` vía pgx; filtros dinámicos construidos con listas
  controladas; no se observaron concatenaciones de input de usuario en los paths revisados.
- SSRF: `internal/outbound` (resolución DNS única por socket, chequeo de cada IP, TLS contra host
  original, redirects paso a paso, sin proxy de entorno), `internal/media` fuentes con chequeo de
  IP privada y límites de respuesta/redirect; URLs de websites se validan sin fetch.
- Uploads: finalización con hash/identificación, FFmpeg/FFprobe invocados sin shell con
  restricciones de protocolo local, paths generados, promoción atómica.
- Supply chain: releases con attestations Sigstore (`release-process.md`), packages OCI con
  provenance Sigstore, Android signer cert pineado, release policy ML-DSA-65, verificación de
  firmware? no.

### 9.4 Threat models y hallazgos
- Docs de threat model: `docs/widget-sandbox-threat-model.md`, `docs/tilecast-managed-threat-model.md`,
  `docs/tilecast-edge-airplay-threat-review.md`, `tilecast-edge-migration-threat-review.md`,
  `tilecast-edge-remote-web-threat-review.md`, `tilecast-edge-update-threat-review.md`,
  `docs/cryptographic-inventory.md` (inventario cripto y deuda post-cuántica con disposición de
  auditoría 2026-12-05).
- **Hallazgos relevantes/riesgos**:
  1. **Un solo tenant**: no hay aislamiento por cliente; Activity histórica y audit log no se
     filtran por screen scope → fuga de datos entre operadores restringidos (documentado).
  2. **HTTP plano soportado** (`TILECAST_COOKIE_SECURE=false` por defecto en compose,
     `TILECAST_WEBSITE_ALLOW_PRIVATE_HTTP` opcional): token de dispositivo viaja sin TLS en LAN;
     el propio threat doc reconoce copia del installation ID y ventana de 5 s.
  3. **Comandos sin firma** y **sin anti-replay criptográfico**; bearer de dispositivo de larga
     duración sin rotación programada; revocación manual.
  4. **Escalabilidad**: presencia WebSocket en memoria del proceso (`PresenceHub`), rate limiter en
     memoria, media en filesystem local (`/data/media`), updates en `/data/updates`: **no hay
     soporte multi-réplica/horizontal**; un solo server monolítico. `apps/server/internal/media`
     define interfaz de provider pero solo se implementa `LocalStorage`.
  5. **Edge/Wayland, Windows capture/WebView2, modo LAN HTTP**: superficies reconocidas como no
     calificadas.
  6. **Plugin externo/wasm**: runtime aislado wazero y sandbox de frames, pero la calificación de
     plugin externo en Windows está explícitamente deshabilitada hasta evidencia física
     (`docs/tilecast-windows.md`).
  7. Sin cabeceras SPDX por archivo (gestión de licencia depende de `LICENSING.md`).

---

## 10. Extensibilidad e integración

- **API HTTP v1** documentada en OpenAPI (`docs/openapi.yaml` 26k líneas, 428 paths; generado desde
  `core.yaml` + fragmentos de plugins), con versionado, paginación keyset, errores estructurados;
  lint Redocly y chequeo de compatibilidad en CI. Contratos TS generados (`packages/api-schema`) y
  cliente Go generado (`packages/api-client`, 117k líneas generadas).
- **Autenticación programática**: PAT, OAuth2 PKCE first-party, integration tokens estrechos
  (`data_source:write`, `activity:read`), `TILECAST_RELEASE_PUBLISH_TOKEN` solo para uploads CI.
- **CLI y MCP**: `apps/cli` (Go, 5.6k LOC) y MCP como consumidores del mismo cliente generado, con
  workflows semánticos; OAuth loopback para CLI/MCP, audit surface `cli`/`mcp`. OpenAPI describe
  transporte, no semántica CLI/MCP (`docs/programmable-control-plane.md`).
- **Webhooks**: notificaciones salientes HMAC-firmadas con reintentos y allowlist de IPs?
  (`internal/notify/webhook.go`); webhooks entrantes de plugins con Standard Webhooks/HMAC y
  timestamp/ID de entrega (`internal/webhookauth`); cola durable de callbacks de plugins con
  límites por plugin y `FOR UPDATE SKIP LOCKED` (`internal/plugindelivery`).
- **Plugins**: 5 bundled first-party (forms, emergency-alerts, countdown-bar, menu-board,
  room-sign) con Plugin Manifest API 3 (instancias, settings, schedules, targets, rutas propias,
  capabilities `plugin.<id>.<name>`, servicios de lectura `content.read@2`/`activity.read@1`);
  packages externos OCI con verificación Sigstore, service grants versionados, runtime WASM
  (`wazero`), feeds, OAuth2 connections, KV store con cuotas, webhooks y jobs realtime; `pluginctl`
  para scaffold/check/generate.
- **Widgets**: 21 widgets V2 con módulos `tilecast.widget.json` (componente React + schema + test),
  Storybook/visual tests; SDK Apache-2.0 (`widget-sdk`, `widget-kit`, `design-tokens`).
- **Data sources**: SDK propio (Apache-2.0) con adaptadores nativos (calendar, RSS, Atom, JSON,
  CSV, transit, air quality, weather, manual table) y feeds de plugins; clientes pueden declarar
  fuentes declarativas sin código.
- **API/SDKs Apache-2.0**: `plugin-sdk`, `widget-sdk`, `config-schema`, `widget-kit`,
  `data-source-sdk`, `package-sdk`, `package-guest-sdk`, `package-samples`, `api-client`,
  `api-schema`, `layout-schema`, `manifest-schema`, `settings-schema`, y los YAML OpenAPI
  (`LICENSING.md`).
- **Puntos de integración concretos para nuestro producto**:
  - **SambaPOS → pantalla**: servicio externo que lee SambaPOS y hace `PUT
    /api/v1/integration/data-sources/{id}/rows` sobre un Manual Table Data Source consumido por el
    widget `menu-board`; o plugin API 3 con feed propio. No requiere tocar el core y usa tokens
    acotados (buen fit para demo).
  - **Shopify**: servicio externo/plugin con OAuth connection + feed + publicación vía API de
    Tilecast; no hay sync de catálogo/medios nativo.
  - **Agente OS / optimización / remote access**: no hay hooks en el protocolo de players; hay que
    construir dominio/endpoints propios o servicio aparte. El evento/WS y la cola `player_commands`
    no están pensados para agentes con privilegios.
  - **SSO/OIDC**: `docs/architecture.md` dice que OIDC “may be added behind the authentication
    boundary”; hoy no es proveedor OIDC para usuarios (solo authorization server propio para sus
    clientes). Para multi-tenant con identidad corporativa habría que añadirlo.

---

## 11. Licencia AGPL-3.0 y `LICENSING.md`

- **Núcleo AGPL-3.0-only**: todo el repo excepto las rutas listadas en `LICENSING.md` (server,
  Studio, players first-party, Player Runtime, plugins/widgets/data sources empaquetados, deploy,
  Supervisor). **Apache-2.0**: SDKs y contratos (`packages/plugin-sdk`, `widget-sdk`,
  `config-schema`, `widget-kit`, `data-source-sdk`, `package-sdk`, `package-guest-sdk`,
  `package-samples/...`, `api-client`, `api-schema`, `layout-schema`, `manifest-schema`,
  `settings-schema`) y los OpenAPI YAML (`docs/openapi/core.yaml`, `docs/openapi.yaml`,
  `plugins/*/api/openapi.yaml`). Terceros mantienen sus licencias.
- **Implicaciones prácticas (no es asesoría legal)**:
  - Auto-hospedaje interno sin distribuir: sin obligación de publicar modificaciones.
  - **Uso en red (SaaS/clientes acceden por red)**: AGPL §13 obliga a ofrecer a esos usuarios el
    código fuente correspondiente de la versión modificada que opera el servicio (incluidas
    modificaciones propias del core y obras combinadas). Si se forkea el core para multi-tenant y se
    ofrece como servicio, hay que publicar el fork (o negociar licencia comercial con el titular).
  - **Integración por API** usando los SDKs Apache-2.0 no impone AGPL al integrador por sí sola,
    pero el binario combinado de Tilecast sigue siendo AGPL y cualquier modificación del core
    desplegada por red queda alcanzada. Los plugins/widgets que se **enlacen con el core** y se
    distribuyan como parte de Tilecast quedan AGPL; los packages independientes vía contratos
    Apache y OCI pueden ser propietarios si no forman obra combinada (evaluar caso a caso).
  - **Riesgo comercial**: si el requisito es multi-tenant propio + marca blanca + código cerrado,
    AGPL del core es incompatible con fork propietario; las alternativas limpias son (a) construir
    backend/agente/player propios usando solo piezas Apache-2.0 y patrones/UX, o (b) quedarse en
    la frontera API sin modificar el core (instancia por cliente) y asumir obligaciones de
    redistribución de binarios/imagen del core sin cambios (aun así revisar §13 y marca).
- **Riesgos de mantenimiento del monorepo**:
  - Tamaño y poliglotía: Go 1.27 + Node 22/26 + TS + Rust 1.98 + Java 17/Android Gradle + Swift/iOS
    + C/WPE + Python scripts; 50 workflows; 143 migraciones; 428 endpoints; 21 versiones de schema
    de manifiesto; ~770k LOC sin tests y >2.500 archivos de test. Un fork obliga a mantener todo
    ello o a portar parches en cada release.
  - **Velocidad upstream**: 2.250 PRs en ~5 meses, cambios de contrato frecuentes (manifest v1→v21,
    policy ML-DSA, retirement de Electron, Managed). Un fork diverge en semanas.
  - **Dependencias críticas**: `pgx`, `goose`, `wazero`, `sigstore-go`, `oras-go`, `go-webauthn`,
    `apkverifier`, `mldsa` (Go stdlib/paquete cripto usado en 1.6), `rustls` con `aws-lc-rs`,
    WPE WebKit 2.54 compilado desde fuente en Debian 13 (snapshot), GStreamer, FFmpeg, WebView2
    Evergreen, Android SDK/Gradle, MSIX/Windows SDK, OpenSSL 3.5+ para ML-DSA bootstrap Edge. Cada
    uno con matriz de versiones/plataformas propia.
  - **Observación de licencia**: no hay cabeceras por archivo (0 SPDX en `apps/server/internal`),
    la delimitación AGPL/Apache depende de `LICENSING.md`; si se reutiliza código conviene
    preservar el LICENSE y NOTICE/atribuciones y registrar commit/tag en `THIRD_PARTY_NOTICES.md`.

---

## 12. Veredicto: reutilizar / adaptar / construir

### 12.1 Matriz de reutilización
| Capacidad | Recomendación | Base en Tilecast | Esfuerzo/Nota |
|---|---|---|---|
| **Studio UI / UX / design system / i18n** | **Reutilizar como referencia o fork UI** (si se acepta AGPL) | `apps/dashboard` (167k LOC, React 19, accesible, e2e/visual tests) | Muy valioso; extraer patrones/componentes o usar instancia si AGPL ok |
| **Modelo de contenido**: playlists, layouts, schedules, takeovers, reviews, widgets, data sources | Reutilizar si se usa Tilecast; si se construye, portar concepto/contratos (Apache schemas) | `internal/{playlists,layouts,scheduling,editorial}`, `packages/*-schema` | Alto valor y madurez; acopla si se porta profundo |
| **Player Edge Linux (referencia DRM)** | **Reutilizar/adaptar** para demo y pilotos Linux compatibles | `apps/edge` + `crates/player-*` (Rust) | Production-ready solo en perfil Debian13+i915+HDMI; bueno para demo |
| **Player Android/TV** | Reutilizar en demo si hay dispositivo; no prioritario si el parque es Windows/Linux | `apps/player-android` | Maduro, pero añade toolchain Kotlin/Gradle |
| **Player Windows** | **No asumir producción**; usable para spike/demo con riesgo | `apps/player-windows` + `crates/webview-host` | Qualification física pendiente; sin servicio Windows ni reboot/screenshot |
| **Player navegador/kiosco propio** | Construir (ligero, Chrome/Edge kiosk) usando ideas de `packages/player-runtime` solo si se acepta AGPL; `player-web` no es kiosco OS real | `apps/player-web` experimental | Nuestro player navegador kiosco es requisito y además independiza del stack nativo |
| **Pairing/enrolamiento dispositivo** | **Reutilizar diseño** (o código si fork AGPL): código 6 chars + TTL 10 min + poll secret + enrollment token único + credencial `tc_device_...` hasheada + verificación installation_id | `internal/devices`, `docs/player-protocol.md` | Patrón sólido; añadir rate limit persistente y rotación si se construye |
| **RBAC intra-org** | Reutilizar concepto/implementación si se acepta AGPL; si no, replicar modelo capability+role+scope | `internal/auth`, `internal/authz`, migraciones 00129/00131 | Muy buen diseño; pero es org-wide, no tenant |
| **Multi-tenant cliente→proyecto→sitio→dispositivo** | **Construir de cero** (o instancia-por-cliente si no se forkea) | No existe | Fork profundo en core/BD/UI; RLS + tenant context; 2–4 meses extra |
| **Agente OS Windows/Linux (servicio, heartbeat, screenshot, reboot, optimización, SambaPOS, remote access)** | **Construir de cero** (Go) | No existe | Núcleo de nuestro diferenciador; ~6–10 semanas para MVP sólido |
| **Comandos remotos: cola, idempotencia, TTL, auditoría** | Reutilizar patrón (o extender `player_commands`) | `internal/devices/commands.go`, `player-core` | Añadir firma por comando, anti-replay y catálogo OS si se requiere |
| **Version gating / OTA firmado / canary / rollback** | **Reutilizar lecciones y cripto** (ML-DSA-65 + Ed25519 bridge, envelope, canary, settle) | `internal/updates`, `internal/releasesignature`, `docs/player-updates.md`, TUF Managed | Buen diseño para player; falta agente OS, canal propio y rollback general |
| **CAS/offline del player** | Reutilizar diseño (`player-cas`) o construir CAS simple | `crates/player-cas` | Muy maduro; portar ideas a player navegador/agente |
| **SambaPOS** | **Construir conector** (servicio externo → Manual Table Data Source vía integration token / plugin feed) | `docs/integrations.md`, widget `menu-board` | Rápido para contenido; orquestación de kiosco SambaPOS es parte del agente OS |
| **Shopify** | **Construir** servicio de sync opcional (API externa + feed/asset upload) | No existe | Fuera de demo/MVP temprano |
| **Observabilidad (Activity, proof of play, health, métricas Prometheus)** | Reutilizar si se usa Tilecast; si se construye, portar modelo de datos | `internal/activityreport`, `internal/notify`, endpoints Prometheus | Valioso; recordar limitación de scoping histórico |
| **SDKs/OpenAPI/CLI/MCP** | Reutilizar piezas Apache-2.0 (schemas, api-client, SDKs) | `packages/*` Apache-2.0 | Útil para integraciones y automatización |

### 12.2 Estrategia recomendada (3 caminos)
- **A) Demo 1 semana (recomendado)**: Tilecast Container/demo tal cual (`make demo`) para CMS,
  playlists, schedules, pairing, previews, offline y OTA de players; 1 pantalla Linux Edge
  (hardware/perfil compatible o VM con DRM/headless e2e) y/o Android TV/FireTV/Browser Player;
  construir un **mini-agente OS demo** (script/servicio que haga heartbeat/reboot/screenshot) solo
  si la demo exige explícitamente reboot/screenshot OS; y un **sync SambaPOS→Manual Table Data
  Source** con integration token para mostrar menú dinámico. Documentar que “screenshot” de
  Tilecast es preview del player y que no hay multi-tenant ni agente OS.
- **B) MVP con Tilecast envuelto por API (si AGPL y operar código abierto es aceptable)**:
  mantener Tilecast como CMS/player por tenant (instancia o namespace de datos por cliente),
  construir el **central multi-tenant propio** (clientes→proyectos→sitios→dispositivos, RBAC/RLS,
  auditoría, billing/planes si aplica), el **agente OS Go**, remote access (Tailscale/bootstrap),
  SambaPOS kiosk orchestration, y usar API/integration tokens/webhooks para contenido. Ventaja:
  reutiliza un player/CMS muy completo; desventaja: N instancias/upgrades y obligaciones AGPL del
  core (que no se modifica si se envuelve).
- **C) Construir producto propio con piezas Apache-2.0/patrones (si se exige código cerrado o
  multi-tenant nativo)**: backend Go/Postgres propio, React admin propio (inspirado en Studio),
  player navegador kiosco propio + agente Go; reutilizar solo Apache schemas/SDKs y las ideas
  (pairing, CAS, envelopes ML-DSA-65/Ed25519, canary, capabilities) sin copiar código AGPL. Más
  costoso en CMS/contenido, pero sin deuda de fork.
- **No recomendado**: **fork profundo del core AGPL para multi-tenant + agente OS + SambaPOS**. El
  costo de meter tenant/RLS en 143 migraciones, 145k LOC de server, 167k LOC de dashboard, 428
  endpoints y players, más mantener parches contra un upstream que hace 2.250 PRs en 5 meses,
  supera construir la capa propia.

### 12.3 Esfuerzo estimado
- **Demo 1 semana (1 dev, con Tilecast tal cual)**: **factible** si el alcance de la demo acepta:
  contenido/playlist/schedule/publicación + 2 pantallas (Edge y Android/FireTV/Browser) + pairing +
  offline/caché + preview/live + SambaPOS→Manual Table. Si se exige **reboot real del SO o
  screenshot del escritorio** en la demo, añadir 2–4 días para un mini-agente/helper privilegiado
  (o limitar a `restart_player_process` + preview).
- **MVP (según `PROJECT_ARCHITECTURE.md`, piloto 2–3 equipos)**: **4–6 meses con 2–3 devs** por el
  camino B (Tilecast envuelto + capa propia) y **5–8 meses** por el camino C (producto propio con
  player/agente propios), asumiendo que multi-tenant/RBAC/RLS, agente OS, enrolamiento/firma de
  comandos, OTA del agente, SambaPOS y remote access son desarrollo nuevo. El camino de fork
  profundo de Tilecast para multi-tenant añade **+2–4 meses** y un costo recurrente de merges.
- **Riesgos principales**:
  1. **AGPL-3.0** sobre server/Studio/players: obligaciones de código en uso de red y riesgo
     comercial si se quiere multi-tenant propietario.
  2. **Acoplamiento single-org** muy profundo; multi-tenant real no es configurable.
  3. **Ausencia total de agente OS** (reboot/screenshot/optimización/kiosco/remote access) y de
     orquestación SambaPOS; es el mayor trabajo de nuestro diferenciador.
  4. **Windows no calificado físicamente** (y macOS en desarrollo); si el parque es Windows, el
     player debe considerarse spike, no producción. Session 0/1 y kiosco requieren diseño propio.
  5. **Mantenimiento del monorepo**: 6+ toolchains, 50 workflows, 143 migraciones, cambios de
     contrato frecuentes; el fork se encarece rápido.
  6. **Escalabilidad/operación**: monolito con estado en proceso (WS presence, rate limits), media
     y updates en filesystem local; single-instance por instalación; backups/HA propios.
  7. **Seguridad**: comandos sin firma, anti-replay solo stateful; HTTP LAN permitido; histórico
     Activity/audit sin scoping; KEK fuera de backup.

---

## Anexo: evidencias clave (ruta:línea)
- Una organización: `docs/architecture.md:3`, `docs/access-control.md:396`, `docs/screen-scopes.md:221`.
- Singleton org: `apps/server/internal/database/migrations/00001_foundation.sql:2-4`, `00002_device_pairing.sql:2-13`.
- Limitaciones scopes: `docs/screen-scopes.md:208-218`, `docs/access-control.md:381-395`.
- Pairing TTL/alphabet: `apps/server/internal/devices/types.go:15`, `devices/secrets.go:12,33-98`, `docs/player-protocol.md:33-43`.
- Credencial/revocación/DPAPI/Keystore: `docs/device-credential-security.md:1-14,72-94`.
- Comandos: `apps/server/internal/httpapi/operations.go:28-50`, `devices/commands.go:35-116`, `migrations/00007_emergencies_and_player_commands.sql:36-59`, `docs/tilecast-edge-next.md` (Commands), `docs/api.md:472`.
- Updates/firma: `docs/player-updates.md`, `internal/releasesignature/signature.go:20-115`, `player-release-policy.txt`, `internal/config/trusted_update_key.go`, `httpapi/updates.go:388-580,973-1017`, `docs/cryptographic-inventory.md`, `docs/release-process.md:227-276`.
- Windows qualification pendiente: `docs/tilecast-windows-qualification.md:21-43,93-120`; Windows host: `docs/tilecast-windows.md:1-75`.
- Edge production acotado: `docs/tilecast-edge-qualification.md:8-40`, `docs/tilecast-edge-next.md:7`; procesos/root helpers: `apps/edge/README.md:1-45`, `apps/edge/packaging/README.md:49-50`.
- Preview/live/span: `docs/live-previews.md`, `docs/span-video-walls.md`.
- Seguridad: `httpapi/server.go:241-249`, `httpapi/middleware.go:53-127`, `auth/password.go:30-31`, `pluginsecrets/keyfile.go:6-14`, `docs/access-control.md`.
- Extensibilidad: `docs/openapi.yaml` (26.051 líneas/428 paths), `docs/integrations.md`, `docs/programmable-control-plane.md`, `docs/api.md:240`, `docs/packages.md`, `LICENSING.md`.
- Demo/dev: `Makefile`, `deploy/docker/compose.demo.yml`, `docs/demo-mode.md`, `deploy/docker/Dockerfile`, `mise.toml`, `go.work`.
- Ausencia SambaPOS/Shopify: `grep -rni "sambapos"` = 0; `grep -rni "shopify"` = solo `go.work.sum:129` (dependencia transitiva).
