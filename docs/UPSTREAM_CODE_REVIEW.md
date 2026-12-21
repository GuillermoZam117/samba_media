# Spike de código y demos: CMS/player y device layer

- Fecha: 2026-12-19 (CMS/player) y 2026-12-20 (device layer)
- Alcance: revisión de código (solo lectura) de los clones en `references/` + demo local aislado de
  ScreenTinker y Tilecast.
- Versiones analizadas:
  - ScreenTinker `v3.4.0` (`21dc34c7b1742c447614a0e0646fcc9245f204e3`, MIT)
  - Tilecast `v1.6.0` (`9b4d72986844f4e918ceacabd9619ad29f95a4c3`, AGPL-3.0 core; SDKs Apache-2.0)
  - Vitrail `v1.1.0` (`bf448246e91ac8c6b77688d3da4b61d3ac370f08`, AGPL-3.0-or-later)
  - TomorrowOS `63f7222` + SDK `f2bedf8` + Runtime `247aa62` (Apache-2.0)
  - balena-supervisor `v20.1.2` (`840b4ddd`, Apache-2.0)
- Informes detallados con evidencia (rutas/líneas):
  - [`spikes/screentinker.md`](./spikes/screentinker.md)
  - [`spikes/tilecast.md`](./spikes/tilecast.md)
  - [`spikes/vitrail.md`](./spikes/vitrail.md)
  - [`spikes/tomorrowos.md`](./spikes/tomorrowos.md)
  - [`spikes/balena-supervisor.md`](./spikes/balena-supervisor.md)

## 1. Resumen ejecutivo

Los tres proyectos son reales, activos y con funcionalidad amplia de CMS/player de signage, pero
**ninguno cubre el núcleo diferenciador de Samba Media**:

- **Multi-tenant real cliente → proyecto/instalación → sitio → dispositivo** (solo Vitrail tiene RLS
  multi-org real; le falta “proyecto”; ScreenTinker es multi-tenant app-level sobre SQLite; Tilecast
  es una organización por instalación).
- **Agente OS separado del player** (servicio Windows / systemd) con heartbeat, comandos
  persistentes firmados (idempotencia, TTL, ACK/resultado, anti-replay), screenshot/reboot real,
  optimización reversible y bootstrap desatendido. **Ninguno lo tiene**: los comandos son del player
  o colas limitadas sin firma.
- **Version gating** (`min_agent_version` / `min_player_version`) en publicación/rollout.
- **Integraciones SambaPOS (kiosco satélite) y Shopify**, optimización de SO, acceso remoto gestionado.

En la segunda pasada (2026-12-20) se revisaron dos upstreams de **device layer**, no de CMS:

- **TomorrowOS (Apache-2.0):** Runtime JS que exige un host nativo no incluido (Windows/Tizen), SDK
  Node de un solo tenant, pairing determinístico/permanente, tokens en claro y comandos efímeros
  sin firma. **No se integra**; se toman forma de manifiesto, `active`/`previous` + rollback,
  capabilities, policy/schedules y nonce/`MessageChannel`.
- **balena-supervisor (Apache-2.0):** agente maduro para balenaOS/contenedores, no reutilizable en
  nuestro stack, pero **referencia principal** de target-state + reconcile, update locks,
  healthcheck/watchdog, reporte por diff, cache offline y API local. **Solo patrones.**

Veredicto:

- **No hacer fork profundo de ninguno como base del MVP.** Un fork multi-tenant propietario es
  incompatible con AGPL (Tilecast/Vitrail) y, en ScreenTinker (MIT), portar SQLite→PostgreSQL/RLS,
  cola en memoria→outbox firmado y helpers acoplados→agente separado equivale a una reescritura
  encubierta.
- **Construir el núcleo propio** (API/tenant, agente Go, comandos firmados, player kiosco,
  conectores) y **reutilizar patrones/piezas selectivas**:
  - **ScreenTinker (MIT)**: patrones y piezas aisladas reutilizables sin obligación copyleft
    (ota-rollout con olas/soak/auto-halt, SSRF guard con DNS pinning, capabilities de players,
    proof-of-play, diseño de helpers/UI).
  - **Tilecast (AGPL/Apache-2.0)**: patrones de enrolamiento/pairing, cola de comandos persistente
    con idempotencia/TTL/ACK, manifiesto + CAS offline, OTA firmado Ed25519/ML-DSA con canary,
    anti-downgrade y settlement; SDKs/contratos/OpenAPI Apache-2.0 directamente reutilizables con
    revisión de `LICENSING.md`.
  - **Vitrail (AGPL)**: patrones de **RLS PostgreSQL** (`signflow_app` + `SET LOCAL
    app.current_org_id` + worker `BYPASSRLS` + `FORCE RLS`), content store offline atómico
    (sha256, rename atómico, watermarks 85/70%, suelo 512 MB), `engine_guard` de rollback
    automático, PoP Ed25519/Merkle, webhook HMAC y SSRF guard.
- **Demo < 1 semana**: dos caminos válidos:
  1. **Más rápida para lucir contenido/UI**: usar Tilecast tal cual (demo ya operativo) o
     ScreenTinker (MIT) para contenido/player + construir alrededor solo un mini-agente OS y el
     puente SambaPOS.
  2. **Recomendada para validar el producto**: vertical slice propio y acotado (PostgreSQL/RLS,
     auth, enrolamiento one-time, heartbeat, `screenshot`/`reboot` firmados e idempotentes, player
     web kiosco con offline simple). Los tres análisis coinciden en que es factible en ~5–7 días
     con 1 dev si el alcance es estricto.
- **MVP estimado** (2 devs): ~6–12 semanas construyendo núcleo propio con patrones selectivos; si
  se envuelve Tilecast por API, ~4–6 meses; fork profundo: +2–4 meses y deuda perpetua. Ver
  `ADR_002_UPSTREAM_BASE.md`.

## 2. Demos ejecutados (evidencia local)

### ScreenTinker (`references/screentinker`, imagen `samba-media-screentinker:local`)

- Contenedor: `samba-media-screentinker`, `127.0.0.1:33001 -> 3001` y
  `100.65.223.7:33001 -> 3001` (IP Tailscale de `boxlab117`), volumen
  `samba_media_st_data`, `APP_URL=http://100.65.223.7:33001`. Build desde fuente OK (`Dockerfile` del repo).
- Evidencia:
  - `GET /api/status` → `200`, `version: 3.4.0`, features y métricas de runtime.
  - `POST /api/auth/register` con setup code → `201`, usuario `platform_admin` + JWT.
  - `GET /openapi.yaml` → `200` (`195` paths); `/docs` → `200`; dashboard → redirección a login.
  - `POST /api/devices/web-player` → `201` con `device`, `enrol_key`, `player_url`; la URL del
    player sirve `ScreenTinker Player` (`200`, ~756 KB); `GET /api/devices` lista el display.
- Credenciales demo local: `demo@samba.media` / `DemoPass123!` (solo demo local).
- Nota: el build y los contenedores consumen disco (~varios GB); ver comandos de limpieza al final.

### Tilecast (`references/tilecast`, proyecto Compose `samba-media-tilecast-demo`)

- Contenedores: `samba-media-tilecast-demo-server-1` (healthy, `127.0.0.1:38080 -> 8080` y
  `100.65.223.7:38080 -> 8080`) y `...-postgres-1` (PostgreSQL 17, healthy). Build desde fuente
  (`make demo` equivalente) OK.
- Config Tailscale (sin modificar el clon): override temporal
  `/tmp/opencode/tilecast-tailscale.override.yml` con
  `TILECAST_PUBLIC_URL=http://100.65.223.7:38080`, `TILECAST_DEMO_ALLOW_REMOTE=true` y el puerto
  publicado en `100.65.223.7:38080:8080`. Se levanta con
  `TILECAST_DEMO_PORT=38080 docker compose -p samba-media-tilecast-demo -f deploy/docker/compose.demo.yml -f /tmp/opencode/tilecast-tailscale.override.yml up -d --wait`
  desde `references/tilecast`.
- Evidencia:
  - `GET /readyz` → `200`; `GET /api/v1/auth/status` → `200`, `authMethod: demo`,
    `demoMode: true`, usuario Owner `Dana Whitfield` con sesión/CSRF reales.
  - `GET /api/v1/demo` → escenario `kitchen-sink` con `8` players simulados conectados
    (`13` screens sembradas).
  - Datos sembrados: `13` screens (`7 online`, `1 recent`, `2 stale`, `2 offline`, `1 disabled`),
    `5` playlists, `2` layouts, `1` campaign, `4` locations, `4` users.
  - Validado también por Tailscale (`Origin: http://100.65.223.7:38080`): `GET /api/v1/screens`
    (`13`), `/api/v1/demo` (`8` conectados) y `POST /api/v1/demo/reset` con `X-CSRF-Token` → `200`.
  - OpenAPI del repo: `428` paths; Studio sirve `Tilecast` en `/`.
- Modo demo: no persiste datos reales; los players son simulados (no descargan medios ni renderizan).

### Acceso desde un PC Windows por Tailscale (2026-12-19)

- `boxlab117` Tailscale IP: **`100.65.223.7`** (MagicDNS: `boxlab117.tail0e6bd5.ts.net`).
- **ScreenTinker:** `http://100.65.223.7:33001` — usuario `demo@samba.media` / `DemoPass123!`
  (solo entorno local/demo). Verificado desde la IP Tailscale: `/api/status` `200` (`3.4.0`),
  login `200` y dashboard `302 -> /app`.
- **Tilecast Demo Mode:** `http://100.65.223.7:38080` — entra automáticamente como Owner demo
  (`Dana Whitfield`); verificado `/readyz`, `/api/v1/auth/status`, `/api/v1/screens` (`13`) y
  mutación con CSRF vía esa IP.
- Usar la **IP** (no el nombre DNS) en Tilecast para que el `Origin` del navegador coincida con
  `TILECAST_PUBLIC_URL` y pasen las validaciones CSRF.
- Requisito: el PC Windows debe estar conectado al mismo tailnet (`sambaposcolima@`); comprobar
  con `tailscale status` / `tailscale ping 100.65.223.7` en Windows.
- Seguridad: ambos demos escuchan solo en loopback y en la interfaz Tailscale (no LAN/internet).
  Tilecast Demo Mode firma como Owner a cualquier visitante del tailnet y resetea datos al
  arrancar: es un demo desechable, no exponerlo fuera del tailnet ni reutilizar sus credenciales.

### Cómo detener/limpiar los demos

```sh
docker rm -f samba-media-screentinker
docker volume rm samba_media_st_data
docker image rm samba-media-screentinker:local

TILECAST_DEMO_PORT=38080 docker compose -p samba-media-tilecast-demo \
  -f references/tilecast/deploy/docker/compose.demo.yml \
  -f /tmp/opencode/tilecast-tailscale.override.yml down -v --remove-orphans
docker image rm tilecast/server:demo
```

## 3. Scorecard comparativo

Leyenda: ✅ cubre/fuerte · 🟡 parcial o requiere adaptación · ❌ ausente/deficiente para nuestro requisito.

| Criterio | ScreenTinker (MIT) | Tilecast (AGPL-3.0 core) | Vitrail (AGPL-3.0-or-later) |
|---|---|---|---|
| **Multi-tenant real** | 🟡 App-level `organizations→workspaces`, `workspace_id` en recursos, RBAC; SQLite sin RLS/PostgreSQL | ❌ Una instalación = una organización (`organization_id` único, sin tabla tenants/RLS); jerarquía org→locations→display groups→screens | ✅ RLS PostgreSQL real (`signflow_app`, `SET LOCAL app.current_org_id`, `FORCE RLS`, worker `BYPASSRLS`), RBAC/gobernanza; falta concepto “proyecto” |
| **Auth web / RBAC** | ✅ JWT/bcrypt, roles 6 niveles, MFA/passkeys/SSO/SCIM, PAT hasheados con scopes | ✅ Argon2id, sesiones HttpOnly/SameSite+CSRF, TOTP+passkeys, PAT/OAuth PKCE, RBAC por capabilities/roles/scopes | ✅ bcrypt, TOTP obligatorio admin, RBAC + gobernanza jerárquica, audit append-only |
| **Enrolamiento / auth dispositivos** | 🟡 Código 6 dígitos en pantalla + claim admin; `device_token`/`enrol_key`/`pairing_code` en texto plano | ✅ Pairing code 6 chars con hash, TTL 10 min, poll secret 32 B, token one-time, credencial `tc_device_<ulid>.<secreto>` hash SHA-256, revocación + cierre WS, Keystore/DPAPI/0600 | 🟡 Org tokens `sfp_` hash SHA-256 con scope/expiración/max_uses, batch pre-provision hasta 500, JWT player 60d con rotación/revocación; tokens en claro en disco; sin mTLS/atestación |
| **Comandos persistentes, idempotentes, firmados** | ❌ Cola **en memoria** con last-of-type; sin `command_id`/idempotencia/ACK persistente/firma; auditoría solo de aceptación; existen `shell` e `install_apk` | 🟡 Cola persistente `player_commands` con `UNIQUE(screen_id,idempotency_key)`, TTL 10 min, límite 50, ACK/resultado, auditoría, at-most-once (35 tipos); **sin firma/anti-replay**; sin reboot/screenshot de OS | ❌ `PUBLISH` efímero Redis→WebSocket: si el player está offline el comando se pierde; sin outbox, `command_id`, idempotencia, TTL, ACK/resultado estructurado ni firma; PIN solo para bulk destructivo |
| **Agente OS separado (servicio Windows/systemd)** | ❌ Helpers privilegiados acoplados al player (`st-helper` Pi, servicio SYSTEM Windows); sin bootstrap desatendido | ❌ No existe; `apps/supervisor` es solo para Tilecast Managed (host Linux: Docker Compose/TUF/backups) y `tilecastd` no-root | ❌ No existe; el proceso player ejecuta reboot/OS commands/PowerShell/dbus en sesión de usuario |
| **Contenido / player / offline** | ✅ Playlists con snapshot publicado, layouts/zonas, schedules, triggers, PoP, offline Service Worker + cachés nativas | ✅ Playlists, layouts, schedules con DST, takeovers, editorial, widgets V2, data sources, Website/YouTube; manifiesto versionado, activación atómica con tamaño+SHA-256, CAS offline LRU/resume, fallback | ✅ Muy completo: biblioteca, plantillas multi-zona, schedules, URL display con screenshot/fallback, content store `.part`→sha256→rename atómico, index.json, prefetch, watermarks 85/70% + suelo 512 MB, LAN sync |
| **Players Windows/Linux (madurez)** | 🟡 Web, Android nativo, Python/Qt nativo Pi/Win/mac, Tizen, Roku, BrightSign, SSSP3; validación variable | 🟡 Edge Linux (Rust/WPE systemd) producción acotada; Windows (Rust/WebView2/MSIX) completo pero qualification física pendiente; Android nativo; macOS sin calificar; Browser experimental | 🟡 Linux Electron 42 (el más maduro), Windows 11 Electron (validado VM por autor, sin servicio Windows), RPi Electron, Android Kotlin Device Owner; BrightSign nunca validado online en hardware; ChromeOS fuera de installer |
| **OTA / rollback / firma** | ✅ Olas 10/50/100, soak, auto-halt, rollback en Pi/Windows (no Android), breaker y kill switches; verifica SHA-256; **sin firma criptográfica** | ✅ Releases de player firmados Ed25519 + política ML-DSA-65, canary 1–50 con pausa automática, anti-downgrade, settlement; rollback automático side-by-side solo Edge; TUF solo Managed; sin OTA de agente | 🟡 Catálogo con tracks/plataformas/canales, estrategias immediate/gradual/scheduled con olas, pause/resume/cancel; rollback automático en `engine_guard` (Electron 5 min/boot-check) y Android; solo integridad SHA-256, **sin firma de bundles** ni anti-downgrade explícito |
| **Version gating (`min_agent_version`/`min_player_version`)** | ❌ Solo capabilities/versiones reportadas | ❌ Negociación de capabilities/schema v1–v21; sin versión mínima en manifiesto | 🟡 `min_player_version` en targeting de campañas/org y `min_firmware_version` BrightSign; sin `min_agent_version` |
| **Seguridad (fortalezas)** | ✅ CSP estricta, SSRF guard con DNS pinning, AES-GCM, timing-safe, auditoría, OWASP scan en CI; deuda estática alta (272 `innerHTML`, 234 SQL dinámico) | ✅ Argon2id, sesiones+CSRF, TOTP/passkeys, KEK AES-256-GCM fuera de BD, SSRF hardening, CSP por contexto, threat models; rate limit en memoria, HTTP LAN permitido, proceso único no escala horizontal | ✅ TOTP anti-replay, webhook HMAC-SHA256, SSRF guard, audit append-only, Electron `contextIsolation`; deuda: JWT admin en `localStorage`, sin CSP/cabeceras, `/api/docs` activo por defecto, `allow_insecure_tls`/WinRM cert ignore, HTTP :8080 por defecto, PoP TOFU |
| **API / extensibilidad** | ✅ REST OpenAPI 3.1 (`195` paths), PAT con scopes, triggers, Node Mesh, Zapier; sin plugins de servidor formales | ✅ OpenAPI (`428` paths) con clientes Go/TS, plugins API 3 con WASM (wazero) y packages OCI/Sigstore, webhooks HMAC, 21 widgets, SDKs Apache-2.0, CLI Go y MCP | ✅ ~473 rutas FastAPI `/api/v1`, claves API con scopes hash, webhooks HMAC, feed-proxy; sin sistema de plugins/SDK público |
| **SambaPOS / Shopify / optimización / remote access** | ❌ SambaPOS 0; Shopify solo como data source/experimentos POS; sin optimización ni acceso remoto | ❌ Sin SambaPOS ni Shopify; sin optimización de SO ni acceso remoto | ❌ Sin SambaPOS/Shopify; sin optimización de SO ni acceso remoto |
| **Licencia** | ✅ MIT (permisiva) | ❌ AGPL-3.0-only core/Studio/players/plugins; Apache-2.0 solo SDKs/contratos/OpenAPI | ❌ AGPL-3.0-or-later |
| **Mantenimiento / comunidad** | 🟡 325★/95 forks, v3.4.0, tests (1.174) y CI fuertes; mantenido por una persona, codebase grande y acoplado | 🟡 19★/6 forks, muy activo (push diario, 2.250 PRs en 5 meses), `v1.6.0`; monorepo enorme (Go+TS+Rust+Kotlin, 6+ toolchains) | 🟡 40★/8 forks, v1.1.0; proyecto nuevo (nov-2026), aparentemente un autor, comentarios en francés, muchos fixes reactivos; CI activa y 1.687 tests backend |
| **Operación / stack** | ✅ Node 22 + Express 5 + Socket.IO + SQLite; simple de operar | 🟡 Go + PostgreSQL 17 + filesystem local; un proceso (presencia WS y rate limits no escalan horizontal) | ❌ 12+ contenedores: FastAPI + PostgreSQL/pgvector + Redis + Celery + MinIO + Next.js 15 |
| **LOC / tamaño aprox.** | ~443K líneas server + players (Kotlin/Python/JS) | ~770K LOC sin tests (monorepo) | ~230–250K LOC propio; 131 migraciones |

### 3.1 Device layer: TomorrowOS vs balena-supervisor

Estos dos no compiten con Tilecast/ScreenTinker/Vitrail como CMS: aportan piezas del **agente/player**
que el CMS no cubre. La comparación es contra nuestro requisito de agente Go, no entre ellos.

| Criterio | TomorrowOS (Apache-2.0) | balena-supervisor (Apache-2.0) |
|---|---|---|
| Qué es | Hub/docs + SDK Node de CMS + Runtime JS que aloja apps en un host nativo | Agente on-device para balenaOS; gestiona contenedores OCI y estado deseado |
| Stack | Node/TS + JS en navegador; SQLite/Postgres/memoria | Node/TS + SQLite/Knex + Express; balenaEngine/Docker |
| Madurez | Developer preview; 4★ central, 1★ SDK, 0★ Runtime; sin tests; docs desincronizadas | v20.1.2; 157★/74 forks; 68 specs; releases frecuentes; mantenido por balena |
| Pairing/auth | Código 6 chars determinístico/permanente, token en claro, endpoints sin auth, un solo tenant | API keys con scopes global/app; bypass en `localMode`; no hay pairing de usuario |
| Comandos | WebSocket efímero, espera en memoria 60 s, sin firma/idempotencia/TTL | No es un bus de comandos; acciones locales vía API HTTP con locks |
| Target state | No; estado en `localStorage` del player | **Sí**: poll ETag/304, diff, apply serializado, cache offline |
| Update locks | No | **Sí**: locks RW + archivos, orden estable, huérfanos, `423`, override |
| Rollback | `active`/`previous` en el player; sin firma ni health real | Delegado al host OS; breadcrumb de reboot; sin self-update |
| API local | Bridge `MessageChannel` para apps embebidas | HTTP Express con scopes, health, estado, target local |
| Reutilizable como runtime | ❌ exige host nativo no incluido | ❌ Node/contenedores/balenaOS |
| Qué tomar | Manifiesto, `active`/`previous`, capabilities, policy/schedules, nonce/MessageChannel, ZIP path guard | Target-state/reconcile, locks, health/watchdog, diff report, cache, API local, migraciones |
| Veredicto | **Patterns only** | **Patterns only** (referencia principal del agente) |

Conclusión: **ninguno se forkear ni se integra como dependencia**. TomorrowOS sirve para el contrato
del player y vocabulario de pairing; balena-supervisor para el motor del agente. La seguridad
(pairing one-time, tokens hasheados, comandos firmados, OTA firmado) la ponemos nosotros.

## 4. Qué tomar / adaptar / construir (actualizado con código)

### Tomar como patrón o pieza aislada

- **Enrolamiento y pairing**: flujo de Tilecast (código corto con hash, TTL, poll secret, token
  one-time, credencial hasheada, revocación + cierre WS) y provisioning por tokens de Vitrail;
  añadir lo que falta a todos: atestación/almacenamiento seguro (TPM/Keystore/DPAPI) y firma de
  requests si se requiere.
- **Comandos persistentes**: modelo de Tilecast (`player_commands` con idempotency key, TTL, límite
  pendientes, ACK/resultado, at-most-once) + firma Ed25519/JCS/nonce/anti-replay propia + cola
  outbox PostgreSQL con lease; ampliar a comandos de agente OS (reboot, screenshot, etc.).
- **Contenido/offline**: content store de Vitrail (`.part`, SHA-256, rename atómico, pin/prefetch,
  watermarks y suelo de disco) y CAS/manifiesto de Tilecast; activación atómica + fallback a última
  versión válida.
- **OTA**: diseño de Tilecast (firma Ed25519/ML-DSA, canary con pausa automática, anti-downgrade,
  settlement, rollback side-by-side) y `engine_guard`/OtaUpdater de Vitrail; nosotros debemos
  firmar también bundles/agente y cubrir rollback general.
- **Agente target-state (balena-supervisor)**: poll con `ETag`/304, jitter 0–60 s, backoff de fetch
  y apply, cache local del target, diff current vs target, pasos idempotentes, apply serializado y
  cancelable, `failedUpdates` persistido y healthcheck para watchdog.
- **Update locks (balena-supervisor)**: locks por dispositivo/ámbito con orden estable, TTL,
  detección de huérfanos, `force` explícito y `423 Locked`; adaptado a PostgreSQL + lease local.
- **Reporte por diff (balena-supervisor)**: heartbeat liviano + reporte de estado con
  `shallowDiff`/prune, límite de frecuencia, cache del último reporte y `Retry-After`.
- **Player update (TomorrowOS)**: manifiesto `appId/version/packageUrl/entry` con validación estricta,
  slots `active`/`previous`, rollback por fallo de apertura, fallback a manifiesto en caché y
  comparación de versiones; añadir `sha256`, `sizeBytes`, firma, `minVersion` y anti-downgrade.
- **Capabilities/policy (TomorrowOS)**: mapa `{ "<method>": { "supported": bool } }`, gating de
  comandos y forma de policy con `revision`/`syncMode`/playlists/schedules/references acotadas.
- **Bridge de apps embebidas (TomorrowOS)**: nonce de lanzamiento + `MessageChannel` privado +
  verificación de `event.source`/origin, solo si en el futuro se embeben widgets de terceros.
- **Multi-tenant/RLS**: patrón de Vitrail (`signflow_app` no-superuser, `SET LOCAL
  app.current_org_id` en `after_begin`, worker `BYPASSRLS` acotado, migraciones `FORCE RLS`, tests
  de aislamiento); extender modelo con “proyecto/instalación” entre cliente y sitio.
- **Seguridad**: comparaciones timing-safe, rate-limit login, TOTP/backup codes, PIN para acciones
  destructivas masivas, webhook HMAC-SHA256 con anti-replay, SSRF guard con DNS pinning, KEK de
  secretos fuera de BD, auditoría append-only, CSP/headers y cookies HttpOnly.
- **UI/UX**: dashboard/Studio de Tilecast o ScreenTinker como referencia visual; editor de contenido
  complejo no construirlo completo en MVP.
- **Piezas MIT de ScreenTinker**: `ota-rollout` (olas/soak/auto-halt/breaker), `ssrf-guard`,
  `player-capabilities`, `proof-of-play`, `security-scan` — se pueden reutilizar/adaptar con
  atribución MIT; revisar acoplamiento antes de copiar.

### Construir sí o sí (núcleo Samba Media)

- Agente OS independiente en Go (servicio Windows / systemd Linux), heartbeat/telemetría,
  allowlist y matriz de privilegios, ejecución en Session 1 mediante broker/helper, journal
  pre-reboot, auto-update firmado y rollback.
- Motor de reconciliación target-state propio (documento firmado y versionado, diff, pasos
  idempotentes, locks, backoff, `safe mode` por boot loop) y API local loopback/Tailscale.
- Self-update A/B del agente con health check, `boot_count`, rollback a `previous` y reporte al
  servidor; no delegar el rollback al OS del cliente.
- Outbox/cola persistente de comandos firmados (Ed25519 sobre JSON canónico, `key_id`, TTL, nonce,
  `device_id`/`tenant_id`, idempotencia, lease `FOR UPDATE SKIP LOCKED`, DLQ) y auditoría completa.
- Version gating (`min_agent_version`/`min_player_version`) en manifiestos y rollout; anti-downgrade.
- Conectores SambaPOS (deploy/config/status/diagnóstico/rollback del kiosco; sin duplicar menú ni
  pagos) y Shopify opcional (fetch/mapeo/diff/publicación selectiva, respetar overrides).
- Perfiles de optimización curados con dry-run/impacto/aprobación/verificación/rollback.
- Bootstrap desatendido y acceso remoto (Tailscale/SSH/RDP/xrdp/RustDesk) como módulo operativo
  independiente del player.
- Multi-tenant cliente→proyecto→sitio→dispositivo con RLS/aislamiento y RBAC.

## 5. Esfuerzo estimado (referencia)

| Escenario | 1 dev | 2 devs | Notas |
|---|---|---|---|
| Demo 1 semana con demo existente (Tilecast/ScreenTinker) + mini-agente mínimo | Ajustado (5–7 días) | 3–4 días | No forkear; usar demo para contenido/UI y construir el slice de agente/comandos aparte |
| Demo 1 semana vertical slice propio (Postgres/RLS + auth + enrolamiento + heartbeat + screenshot/reboot firmados + player web kiosco offline) | Ajustado (~5–7 días) | 3–4 días | Alcance estricto, sin OTA/optimización/SambaPOS/Shopify |
| MVP con núcleo propio + patrones selectivos | ~12–16 semanas | ~6–10 semanas | Incluye agente robusto, comandos firmados, OTA firmado, conectores, optimización, hardening/piloto |
| MVP envolviendo Tilecast por API + capa propia | — | ~4–6 meses | Dependencia de API AGPL; instancias por cliente |
| MVP con fork profundo de Tilecast/Vitrail | — | +2–4 meses y deuda perpetua | AGPL + poda/adaptación multi-tenant/agente |

Las estimaciones son orientativas y dependen de aceptación de licencias, validación en hardware real
(Windows 11 + Linux Lubuntu/Mint) y alcance exacto del MVP.

## 6. Riesgos y pendientes

1. **Licencias**: decisión legal temprana sobre AGPL (Tilecast/Vitrail) vs MIT (ScreenTinker) vs
   build propio. No copiar código AGPL al producto sin cumplir obligaciones; documentar en
   `THIRD_PARTY_NOTICES.md`.
2. **Validación hardware**: ningún player de los tres está plenamente validado en nuestro parque
   (Windows 11/10/8.1 + Linux ligero, multi-monitor, DPI 150%, Session 0/1). Probar en 2–3 equipos.
3. **Seguridad**: todos tienen deuda (comandos sin firma, OTA sin firma en ScreenTinker/Vitrail,
   HTTP LAN, JWT localStorage en Vitrail, rate limits en memoria en ScreenTinker/Tilecast). Nuestro
   diseño debe cubrir firma, anti-replay, outbox y cookies/CSP.
4. **Alcance/diferenciador**: SambaPOS/Shopify/optimización/remote access no existen en ninguno;
   presupuestar tiempo propio y no asumir que un fork lo resuelve.
5. **Device layer**: TomorrowOS no es base (host nativo ausente, pairing/tokens inseguros, comandos
   efímeros); balena-supervisor no es portable (Node/contenedores/balenaOS) y su rollback lo hace
   el host OS, no el agente. Usar solo patrones y construir nuestras garantías.
6. **Demos locales**: contenedores e imágenes consumen disco; limpiar con los comandos de §2 cuando
   ya no se necesiten. No usar credenciales demo fuera del entorno local.

## 7. Próximos pasos

1. Revisar `ADR_002_UPSTREAM_BASE.md` (propuesto) y validar la decisión de construir núcleo propio +
   patrones selectivos.
2. Definir el alcance exacto de la demo de 1 semana (vertical slice propio vs demo Tilecast +
   mini-agente) y hardware objetivo (2–3 equipos).
3. Implementar el vertical slice: contratos OpenAPI/DDL, outbox de comandos firmados, agente Go
   mínimo, player web kiosco offline.
4. Implementar el motor target-state/reconcile, locks y self-update A/B del agente usando
   `docs/OS_AGENT_ARCHITECTURE.md` y `docs/spikes/balena-supervisor.md` como referencia.
5. Spike de hardware Windows/Linux (Session 0/1, kiosco Chrome, screenshot, reboot, red caída,
   update lock, rollback y boot loop).
6. Actualizar `WRAP_VS_BUILD.md`, `ONE_WEEK_DEMO_PLAN.md` y planes con la decisión final.
