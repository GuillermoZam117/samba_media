# Spike ScreenTinker v3.4.0 — análisis de código (solo lectura)

Repo analizado: `/home/guillermozam117/lab/projects/samba_media/references/screentinker`
Tag/commit: `v3.4.0` (`21dc34c7b1742c447614a0e0646fcc9245f204e3`, clon shallow de 1 commit).
Método: lectura de código, grep y conteos; **no se modificó ningún archivo** del repo ni se ejecutaron sus tests.
Contexto de producto: `SUMMARY_FOR_DEV.md`, `docs/PROJECT_ARCHITECTURE.md`, `docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`, `docs/WRAP_VS_BUILD.md`, `docs/ONE_WEEK_DEMO_PLAN.md`.
Nota: las rutas de evidencia son relativas a `references/screentinker/` salvo que se indique lo contrario.

---

## 0. Veredicto en una página

| Pregunta | Respuesta corta |
|---|---|
| ¿Es un proyecto real y maduro? | Sí. ~443K líneas JS en `server/` (1.934 archivos), 1.174 archivos de test, CI multi-versión, 123 docs. No es README-ware. |
| ¿Encaja como base directa de nuestra plataforma? | **No como base directa.** Es un monolito self-hosted sobre SQLite con multi-tenancy a nivel de aplicación, sin RLS; el agente OS está acoplado al player; no hay SambaPOS, Shopify-sync, optimización OS ni Tailscale; comandos sin firma ni idempotencia persistente; inscripción por código de 6 dígitos reclamado por admin, no token one-time de bootstrap. |
| ¿Sirve como referencia/adaptación? | **Sí, alto valor.** Patrones y piezas reutilizables: `player-capabilities`, ola de rollout OTA con halt/rollback (`ota-rollout`), guard SSRF, `security-scan` OWASP, modelo de contenido/publicación, SW offline con prune seguro, proof-of-play, hooks/plugins, diseño de switches por dispositivo. |
| Licencia | MIT (`LICENSE:1-3`), permisiva; permite copiar/adaptar con atribución. |
| Esfuerzo demo 1 semana | **No forkear.** Demo vertical propio sobre stack objetivo; ScreenTinker como referencia en paralelo. Un fork/wrap de ScreenTinker no llega a mostrar SambaPOS/Shopify/optimización/Tailscale/version-gating y consume la semana en integración. |
| Esfuerzo MVP | **6–10 semanas (2 devs)** para MVPs real con agente/player separados, Postgres, enrolamiento one-time, comandos firmados/idempotentes, contenido/player kiosco y 2–3 integraciones; ScreenTinker no reduce el camino crítico salvo en patrones/UX/player web si se acepta acoplamiento a su protocolo. |
| Riesgo principal | Mantenimiento one-person (`SECURITY.md`), codebase enorme acoplado (12.681 líneas en `player/index.html`), SQLite, secretos de dispositivo en texto plano y comandos privilegiados (`shell`, `install_apk`). |

---

## 1. Arquitectura, stack y calidad

### 1.1 Stack
- **Runtime:** Node `>=22.14.0` (`server/package.json` engines). CommonJS en servidor, ES modules/vanilla JS en frontend, **sin build step** para el dashboard/player.
- **Servidor:** Express 5 + Socket.IO (`server/server.js`, 4.655 líneas como entrypoint; monta rutas desde `server/routes/` — 118 archivos — y `server/config/api-surface.js`).
- **Persistencia:** SQLite vía `better-sqlite3` con fallback a `node:sqlite` (Node 22.14/22/24 en CI, `.github/workflows/ci.yml:186-278`). **No PostgreSQL, no RLS.** Esquema base en `server/db/schema.sql` (886 líneas, 48 tablas base) + ~54 pasos de migración inline en `server/db/database.js` (6.693 líneas); ~235 nombres únicos de `CREATE TABLE` medidos entre `schema.sql` y `database.js` (más tablas creadas dinámicamente por módulos).
- **Tiempo real:** Socket.IO (`server/ws/deviceSocket.js`, `dashboardSocket.js`, `meshSocket.js`); cola de comandos y estado de presencia **en memoria** (`server/lib/command-queue.js`).
- **Dependencias servidor:** 31 de producción (`@aws-sdk/*`, `@azure/*`, `@simplewebauthn/server`, `@node-saml/node-saml`, `bcryptjs`, `express`, `helmet`, `jsonwebtoken`, `ldapts`, `multer`, `nodemailer`, `otplib`, `socket.io`, `stripe`, `unzipper`, etc.) y 5 dev (`server/package.json`).
- **Players:** web (`server/player/`), Android nativo Kotlin (`android/`), nativo Python+PySide6/Qt (`native/`, Pi/Windows/macOS), Tizen, webOS, BrightSign, Roku, Samsung SSSP3, Vega, iOS/manager.
- **Integraciones/identidad:** OIDC/SAML/LDAP/SCIM, passkeys/WebAuthn, MFA/TOTP, Stripe, S3/Azure Blob, Google Drive, AI upstream, go2rtc opcional.

### 1.2 Tamaño y calidad
- **LOC medidos (aprox., excluyendo `node_modules`/`vendor`):**
  - `server/**/*.js`: 1.934 archivos, ~443.553 líneas.
  - `server/player`: ~27.433 líneas (`index.html` 12.681, `sw.js` 856, `kiosk-player.js` 939, `legacy.html` generado).
  - `frontend/js`: 229 archivos, ~233.241 líneas (vanilla JS, sin framework/build).
  - `android`: 156 `.kt`, ~34.411 líneas (45.779 contando todas las extensiones).
  - `native`: ~31.233 líneas Python/QML, 203 archivos.
  - Otros players: Tizen 11.129, Roku 5.989, BrightSign 5.491, SSSP3 3.580, iOS-manager 3.055, android-admin 2.301, iOS 865, webOS 553, Vega 545.
  - `server/lib/mesh`: 9.861 líneas; `server/lib/plugins`: 2.491 líneas.
- **Tests:** 1.174 `server/test/*.test.js` (node --test), 50 `native/tests/test_*.py`, 118 tests Kotlin en Android; CI con 4 shards × varias versiones de Node, job SSSP3, Roku (compile + vectors + protocol e2e + simulator), Android unit tests, `npm audit --omit=dev --audit-level=high` (`.github/workflows/ci.yml:425-427`), CodeQL (`.github/workflows/codeql.yml:27,47`), y checks de contrato OpenAPI (`.github/workflows/ci.yml:333-343`).
- **Cultura de regresiones:** los comentarios citan GHSA/issue numbers y bugs concretos; hay tests guard como `test_every_mutating_route_passes_resolveTenancy` y `security-static.test.js`. Señal fuerte de calidad de mantenimiento.
- **Deuda visible:** `server/test/security-baseline.json` registra hallazgos estáticos conocidos: `dom-html-sink` 272, `sql-dynamic` 234, `server-html-interp` 107, `url-sink` 68, `regex-dynamic` 20, `security-header-off` 18, `ssrf-outbound` 13, `auth-skip` 11, `open-redirect` 10, `weak-hash` 6, `insecure-random` 5, `timing-compare` 4, `code-eval` 2, `cmd-injection` 1, `jwt-unsafe` 1. El propio scanner (`server/scripts/security-scan.js:7-17`) lo describe como "tripwire, no prueba" y deuda a reducir.
- **Historial:** el clon es shallow (1 commit). No se puede evaluar ritmo de commits con `git log`; `CHANGELOG.md` sí muestra releases continuas 3.1.5 → 3.4.0 con notas extensas (640 KB).

**Crítica:** arquitectura sólida para self-hosted single-node, pero el diseño asume un solo proceso Node con estado en memoria (presencia, colas, rate limits) y SQLite local; escalar a SaaS multi-tenant real exige sustituir persistencia y repensar sesiones/colas, no es un flag.

---

## 2. Multi-tenancy y RBAC

### 2.1 Modelo
- Jerarquía: **Organización → Workspace → recursos** (devices, content, playlists, layouts, widgets, schedules, video walls, etc.).
  - Diseño documentado en `docs/multi-tenancy-design.md` (status V1): organización = entidad de billing; workspace = tenant; `teams` colapsa en `workspaces`.
  - Migración: `scripts/migrate-multitenancy.js`, invocada al boot en `server/db/database.js:92-93`. Tablas `organizations`, `workspaces`, `workspace_members`, `organization_members`.
- **No existe** la jerarquía cliente → proyecto/instalación → sitio de nuestro contexto; solo org→workspace. Hay agrupaciones adyacentes (`device_groups`, `teams`, `corporate`) que no son tenants.

### 2.2 Resolución y RBAC
- `server/lib/tenancy.js` (286 líneas): resolución central `resolveTenancy` (`:131`) con precedencia header `X-Workspace-Id` (`:18`), query `workspace_id`, JWT `current_workspace_id` (`:20`); `accessContext` (`:64`), `resourceAccess` (`:115`), `tokenCreatorReaches`; recursos sin workspace o ajenos responden 404.
- Roles (`server/lib/permissions.js:10-48`): `workspace_viewer|workspace_editor|workspace_admin` y `org_owner|org_admin`; helpers `canRead/canWrite/canAdmin` y roles plataforma (`isPlatformRole`, `isPlatformStaff`, `platform_admin|platform_operator`).
- **Superficie API particionada por diseño** en `server/config/api-surface.js`: `PUBLIC_ROUTERS` (alcanzables por API token, `:28`), `JWT_ONLY_ROUTERS` (`:97`), `AGENCY_ROUTERS` (`:314`). Montaje en `server/server.js:2564-2763`. Tests guard impiden que un router JWT-only se cuele en la spec pública (`.github/workflows/ci.yml:333-343`).
- **API tokens (PAT):** `server/middleware/apiToken.js:1-25`; prefijo `st_`, 32 bytes random, guardado como SHA-256, scopes `read|write|full` (más `agency`, `billing:read`), atados a **un** workspace; el token **nunca** hereda poderes de plataforma (rol efectivo forzado a `user`), permisos de workspace salen del owner. `routes/tokens.js:1-6` es JWT-only: un token no puede gestionar tokens (sin auto-escalada). Excepciones deliberadas: `POST /api/provision/pair` y `POST /api/devices/web-player` aceptan token `full` (`apiToken.js:11-14`, `server.js:1916-1926`).

### 2.3 Crítica multi-tenant
- **Aislamiento app-level, no de base de datos.** No hay PostgreSQL ni Row-Level Security; el aislamiento depende de que cada ruta pase por `resolveTenancy`/`resourceAccess`. Hay defensas (tests guard, auditorías, `api-surface`), pero el propio código cita varios incidentes cross-tenant históricos (comentarios `F01`, `F07`, `F12`, `#827`). Para un SaaS con requisitos fuertes de aislamiento, RLS en Postgres es el estándar y aquí no existe.
- **Billing/reseller** está integrado (orgs, Stripe, `billing:read`), pero atado a su modelo y schema.
- **Reutilización:** el concepto org→workspace y la partición de superficie API son buenos insumos de diseño; el código de `tenancy.js`/`apiToken.js` es específico de su schema SQLite.

---

## 3. Enrolamiento y autenticación de dispositivos

### 3.1 Flujo real
1. El player/web/Android se registra por WebSocket y recibe un `pairing_code` de 6 dígitos que **muestra en pantalla** (generado client-side; `server/lib/pair-lockout.js:3-5`; inserción en `server/ws/deviceSocket.js:2080-2099`).
2. Un **admin autenticado en el dashboard** reclama el código vía `POST /api/provision/pair` (`server/server.js:3834-4060`): valida 6 dígitos (`:3860` con `lib/numeric-code.js`), busca `devices.pairing_code` (`:3885`), limpia `pairing_code` y asigna owner/workspace (`:3966`). La ruta antigua `POST /api/provision` responde 410 (`routes/provisioning.js`).
3. Al registrar el WS se genera `device_token` de 32 bytes aleatorios por display (`deviceSocket.js:2080-2099`) y se guarda en `devices.device_token`; la autenticación de dispositivos valida con `crypto.timingSafeEqual` (`deviceSocket.js:477-485`).
4. **Enrol key** (`server/lib/enrol-key.js`): URL bearer de 32 bytes para players sin storage durable (vMix/CEF que borra perfil, web player); rotable desde el dashboard, re-emite credenciales a quien la presente (`resolveEnrolKey`, `lib/enrol-key.js:55+`).
5. **View-only access** (`docs/view-only-access.md`, `server/lib/view-access.js`): link `https://server/view/<token>` para ver sin emparejar; token hasheado + cifrado con secretbox; sin comandos; solo workspace admin.
6. **Emparejamiento por mesh** (`server/lib/mesh/pairing.js`, `routes/mesh-enroll.js`): códigos para nodos hijos.

### 3.2 Protecciones
- TTL de código: 15 minutos por liveness (`PAIRING_TTL_SEC = 15 * 60`, `last_heartbeat||created_at`, `isCodeExpired` en `server/lib/pair-lockout.js:12,91-99`).
- Lockout: 5 fallos por IP → 15 min (`MAX_FAILS = 5`, `LOCKOUT_MS`, `pair-lockout.js:10-13`); rate limit 5/min en pairing (`server/lib/pair-lockout.js:5-7`, `server.js:1907-1970`).
- Claim limpia workspace/contenido previo del dispositivo (comentario F07 en el flujo de pairing).
- `deviceTokenAuth` (`server/middleware/deviceTokenAuth.js`) para HTTP de dispositivos: Bearer + `device_id`, comparación timing-safe.

### 3.3 Brechas frente al catálogo v1 objetivo (`docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`)
- **No es** "admin crea solicitud → token one-time con TTL corto y límite de usos → bootstrap del agente lo consume". Es un código de 6 dígitos mostrado por la pantalla y reclamado por un humano logueado. La seguridad depende de lockout/rate-limit + TTL por liveness, no de un token largo de un solo uso emitido por el central. Entropy baja (10^6) compensada por lockout; no apto para enrolamiento desatendido sin operador.
- **Secretos de dispositivo en texto plano en SQLite:** `devices.pairing_code` (`server/db/schema.sql:65`), `devices.device_token` (columna añadida en `server/db/database.js:203`), `devices.enrol_key` (`database.js:1879`). El código lo justifica deliberadamente (poder releer la URL de vMix, `lib/enrol-key.js:27-33`; `database.js:1871-1881`), pero es un riesgo si se roba el archivo SQLite/backups: bearer tokens de larga vida sin hash. No hay cifrado at-rest de la DB más allá de `secretbox` para secretos de terceros.
- No hay certificados de dispositivo/mTLS, ni prueba de posesión de clave, ni rotación automática programada.
- Version gating en enrolamiento (rechazar agente/player bajo mínimo): **no existe** en el flujo de pairing; solo se registra `client_version`/`app_version` (`server/db/database.js:138`; `server/lib/liveness.js:52,71,96-100`).
- UI de "dispositivo sin asignar con tenant destino" no existe; la asignación ocurre en el claim del admin.

---

## 4. Comandos remotos

### 4.1 Catálogo y gating
`server/lib/device-command.js` (515 líneas) define:
- `ALLOWED_COMMANDS` (`:25`): ~35 tipos (`screen_on/off`, `launch`, `update`, `reboot`, `shutdown`, `refresh`, `power_menu`, `lock_now`, `kiosk_lock/unlock`, `set_time`, `set_timezone`, `status_bar`, `block/unblock_uninstall`, `shell`, `install_apk`, `os_update`, `os_health_check`, `set_volume/brightness/system_brightness/screen_timeout`, `set_server_url`, `set_power_schedule`, `http_request`, `upload_logs`, `camera_view`, `set_debug`, `enable_system_capture`, `settings`, `clear_update_cache`, `identify`).
- Subconjuntos: `LOCAL_API_COMMANDS` (`:131`, solo refresh/screen/volume/brightness), `WRITE_SCOPE_COMMANDS` (`:147`, cinco comandos "deshacibles" que un token `write` puede enviar), `MESH_COMMANDS` (`:191`), `ADMIN_ONLY_COMMANDS` (`:242`: shell, install_apk, set_server_url, http_request, kiosk_unlock, unblock_uninstall, status_bar, set_time, update, os_update, etc.).
- `canRunAdminCommands(actor, device)` (`:260`): exige rol workspace admin u org admin (no editor); tokens PAT evalúan el rol real del owner del token (comentario en `ws/dashboardSocket.js:41-50`).
- `validateCommand(type, payload)` (`:449`) valida payload por tipo; `deliverCommand` (`:292`) re-chequea privilegios (`:313`) y emite `device:command` por Socket.IO o relay mesh.
- Switches por display: `devices.remote_enabled` y `devices.terminal_enabled` (`server/lib/device-remote-access.js:1-20`), con `shell`/PTY rechazados si terminal off.
- Gating por **capacidades declaradas** del player: `server/lib/player-capabilities.js` (998 líneas), con baseline optimista por plataforma para players legacy y capacidades runtime (p. ej. Android gana screenshot con accessibility, pierde Tier-2 sin device owner; `android/.../telemetry/PlayerCapabilities.kt:123,145,170,243,247,254`).
- Rutas: `POST /api/devices/:id/command` (`server/routes/devices.js:1402`, entrega en `:1420`), `POST /api/device-groups/:id/command` (`routes/device-groups.js:680,706`), video walls (`routes/video-walls.js:298`), workspace broadcast (`routes/workspaces.js:999`), socket dashboard (`ws/dashboardSocket.js:630`), endpoints (`routes/device-endpoints.js:246`).

### 4.2 Transporte, cola y auditoría
- Entrega: `device:command` por Socket.IO si online; si offline se encola vía `server/lib/command-queue.js` (268 líneas).
- **Cola solo en memoria:** `pendingCommands = new Map()` y `pendingPlaylistUpdate = new Map()` (`command-queue.js:28-29`); `perDevice = new Map()` (`:113`); TTL por defecto de config (`:116`) — comandos embedded hasta 7 días (comentario `:124`), reconexión 30s para otros; **last-of-type wins**; límites 64 KB payload / 256 KB device; sweep 30s. **Se pierde todo al reiniciar el proceso.**
- **Sin firma criptográfica de comandos**, sin `command_id`/idempotencia, sin ACK/resultado persistente por comando, sin estados `CREATED→…→VERIFIED` ni reintentos con backoff del catálogo objetivo. No hay tablas `commands`/`command_results`; solo logs de actividad y tablas específicas (`plugin_state`, `mesh_write_ops`).
- Resultados de ejecución vuelven por eventos ad-hoc (`device:shell-result`, `device:http-result`, `device:trigger-status`, `device:onvif-result`, etc., `ws/deviceSocket.js:4275-4310`) y se reenvían al dashboard, no quedan como historial consultable del comando.
- **Auditoría:** un row por acción aceptada vía `logActivity` en REST y en socket dashboard (`ws/dashboardSocket.js:35-75`); **no guarda payload** (shell/URLs con secretos) ni resultado/éxito de ejecución (`server/services/activity.js`, tabla `activity_log` en `schema.sql:481`). El catálogo objetivo pide auditoría con resultado/evidencia.

### 4.3 Crítica
- Hay comandos peligrosos (`shell`, `install_apk`, `http_request`, `set_server_url`, `unblock_uninstall`) más allá de "sin shell general en v1"; están mitigados por `ADMIN_ONLY_COMMANDS`, doble chequeo en `deliverCommand`, capability gating y switches, pero un PAT `full` de un admin o una sesión admin comprometida equivalen a ejecución remota como usuario del player (y `install_apk`/paquete en Pi/Windows llega a root/SYSTEM vía helper, ver §9).
- La falta de firma/idempotencia/persistencia es **gap arquitectónico**, no detalle: con SQLite y cola en memoria no hay garantía de entrega exactly-once ni supervivencia a reinicios, y no hay forma de auditar el resultado de un reboot/screenshot/install.
- `camera_view`, `onvif_relay`, `identify` no se encolan (correcto); el resto sí, incluido `reboot`/`update`.

---

## 5. Contenido y player

### 5.1 Modelo de contenido
- Tablas núcleo (`server/db/schema.sql`): `content` (`:106`, incluye `remote_url` para URL/streams), `assignments` (`:130`), `layouts` (`:156`), `schedules` (`:257`), `play_logs` (`:359`), `playlists` (`:409`), `playlist_items` (`:428`), `screenshots` (`:145`), `api_tokens` (`:625`), `data_sources` (`:695`). En `database.js`: `triggers` (`:1426`), etc. Tablas adicionales: widgets, layout_zones, playlist_item_schedules, revisions, approvals, content_folders, slide_decks, experiments, corporate, mirrors/campaigns, proof-of-play offline (`client_event_id` en `play_logs`, `database.js:4430+`), screen verification.
- **Publicación:** `POST /api/playlists/:id/publish` (`routes/playlists.js:2073`), snapshot publicado (`published_snapshot`, `published_playback_order`), preview payload (`:1869`), smart-preview (`:1590`), revisiones y aprobaciones (`lib/approvals`, comentarios `routes/playlists.js:443-551`). Soporta playlists anidadas, corporate/agency y overrides por zona.
- **Distribución:** el servidor construye payload (`buildPlaylistPayload`) y lo **empuja** por WS (`device:playlist-update`); el player mantiene caché; hay updates pendientes en memoria (`pendingPlaylistUpdate`, `command-queue.js:28`). No es un manifiesto firmado con hash/versión mínima de agente/player como pide nuestro contrato (`min_agent_version`/`min_player_version`): grep de `min_agent|min_player` sin resultados de gating; solo `min_version` en hardware submissions y `MESH_MIN_NODE_VERSION`.
- **Proof-of-play:** `play_logs` con throttle por item/zona (`ws/deviceSocket.js:118-170,2734-2784`), `client_event_id` para re-flush idempotente offline.
- **Preview/screenshot:** snapshot JPEG por WS (handler `device:screenshot` en `ws/deviceSocket.js:4293`; petición `device:screenshot-request` `:3094,3107`), tabla `screenshots`, endpoint `GET /api/devices/:id/screenshot` (`server/server.js:2066-2102`) con auth Bearer-only (sin `?token=` por GHSA), chequeo de workspace y política de preview (`lib/device-preview.js`: auto/manual/off, `docs/device-preview.md`), límite 10 MB (`server.js:113`).
- **URLs remotas:** `server/lib/remote-url.js:1-30` separa validación SSRF (server-fetch) de URLs que solo abre el player (HLS/RTSP/HDMI), permitiendo redes privadas para IPTV local con `validatePlayerOpenedUrl`.

### 5.2 Player web y offline
- `server/player/index.html` (12.681 líneas, inline JS/CSS) + `sw.js` (856) + `kiosk-player.js` (939) + `kiosk-logic.js` en `server/lib/` y `tizen/js/`. `legacy.html` generado para TVs viejas (`scripts/build-legacy-player.js --check`).
- **Service Worker:** versionado por comentarios `v28` (`sw.js:1-30`), `skipWaiting`/limpieza de caches ajenos (`:63-74`), precache/prune por playlist con guard explícito de "lista vacía no pruna" (`:261,284-294,489`), readiness offline reportado al server (`:264`), fuentes y sitios embebidos cacheados. Estrategia: Cache API + prune-to-playlist para arranque en frío offline.
- **Kiosco:** modo kiosco web con sesiones interactivas (`server/player/kiosk-player.js`, `rd_trigger_cfg`, etc. en `index.html:724,2004-2040`); en Android, `DevicePolicyManager`/device-owner + lock task (`android/.../admin/ProvisioningActivity.kt:4,36-39`, `service/*`); en Linux systemd `Conflicts=getty@tty1` + `Restart=always` (`native/packaging/linux/screentinker-pi.service`); en Windows watchdog en `winhelper/service.py`.
- **Watchdog de liveness cliente:** `LivenessWatchdog` con umbral 45s±10s y backoff exponencial con jitter anti-estampida (Android `service/LivenessWatchdog.kt:1-35`; Python `native/screentinker_native/logic/liveness_watchdog.py`); ack de heartbeat uniforme emitido antes del auth guard (`ws/deviceSocket.js:4284-4292`).
- **Caché nativa:** `native/screentinker_native/logic/cache_validation.py`, preload/offline queue (`logic/preload.py`, `offline_play_queue.py`); Android `data/ContentCache.kt` con verificación de bytes totales en disco, reanudación, y rechazo de assets que exceden lo prometido (`ContentCache.kt:35-42,289-316,369`).

### 5.3 Crítica contenido/player
- Modelo de contenido es **muy rico y probado** (layout/zona/widget/playlist/schedule/triggers/experiments/proof-of-play), difícil de igualar en 1 semana; buen catálogo de patrones para nuestro diseño.
- Pero está fuertemente acoplado a Socket.IO + payloads propietarios + tablas SQLite; reutilizar el player web con otro backend implica reimplementar su protocolo o adaptar el código (12K líneas en un HTML).
- No hay gate de versión mínima en publicación ni manifiesto firmado; el "rollback de contenido" existe como revisión/snapshot de playlist (y `revision-retention`), no como despliegue atómico verificado en dispositivo con reporte de hash.
- Offline está resuelto con calidad en web SW, Android ContentCache y native; no está claro un contrato de integridad por paquete (hash por asset sí vía SW/SHA; el paquete de playlist no va firmado).
- SambaPOS/Shopify: **grep `sambapos` = 0 coincidencias**; no hay conector de kiosco SambaPOS. Shopify existe solo como **data source resolver** y experimentos POS (`server/lib/data-sources/shopify-resolver.js:55-73`, `pos-common.js`), no como sincronización de catálogo/medios CMS.

---

## 6. Players soportados

| Plataforma | Implementación | Evidencia / notas |
|---|---|---|
| Web / navegador kiosco | Vanilla JS + SW (27K LOC en `server/player`) | `player/index.html`, `sw.js`, `kiosk-player.js`; base también para BrightSign/webOS/Tizen/Vega/SSSP3 |
| Android nativo | Kotlin, ExoPlayer, device-owner, accessibility, shell, install_apk, os_update | 156 `.kt`, ~34K LOC; `android/app/src/main/java/com/remotedisplay/player/`; `PlayerCapabilities.kt`, `ProvisioningActivity.kt`, `SystemControl.kt` |
| Raspberry Pi / Linux | Python + PySide6/Qt, systemd, st-helper sudoers | `native/screentinker_native/` (31K LOC py/qml), `native/packaging/linux/` |
| Windows | Python/Qt player + servicio SYSTEM `ScreenTinkerHelper` (watchdog, pipe privilegiado, instala installer con sha256) | `native/screentinker_native/winhelper/service.py:1-25,336,471,501`; `winhelper` soporta `players` list = 1 player por monitor (`:20`, `:336`, `:540`) |
| macOS | Nativo beta, sin self-update | `docs/macos-player.md` vía `native/README.md`; `routes/mac-update.js` solo download |
| Tizen | Web wrapper (11K LOC) | `tizen/` |
| webOS | Web wrapper (553 LOC) | `webos/` |
| BrightSign | Bridge BrightScript + web player (5.5K LOC) | `brightsign/`, `docs/player-parity.md`; no device-owner, sin brillo por ventana |
| Roku | BrightScript nativo (6K LOC), limitado (still frames rasterizadas por server) | `roku/`, CI propio (`ci.yml:283-316`) |
| Samsung SSSP3 | Paquete web/nativo ligero (3.6K LOC) | `samsung-sssp3/`, CI job propio |
| Vega | Web wrapper (545 LOC) | `vega/` |
| iOS player/manager | 865 / 3.055 LOC | `ios/`, `ios-manager/` |
| Android admin | 2.301 LOC | `android-admin/` |
| E-ink / embedded | Player embebido por perfiles (`lib/embedded-profiles.js`, `devices.screen_profile`) | `schema.sql:80` aprox.; notas en `player-parity.md` |

- **Matriz de capacidades reales:** `docs/player-parity.md` y `server/lib/player-capabilities.js` (baseline por plataforma, `commandAllowed`, gating por capability declarada). Es una de las mejores piezas para copiar conceptualmente.
- **Multi-monitor:** no es un player único que mapee salidas físicas por pantalla; se resuelve con **una instancia de player por monitor** en Windows (`winhelper/service.py:20,336,540`), grupos/video walls/mirrors a nivel servidor, y multi-zona dentro de un player. `docs/player-parity.md` documenta límites por plataforma.
- **Remote/live view:** preview por screenshot (~1/s en live, `docs/live-video.md:1-13`), live video opcional vía sidecar **go2rtc** WebRTC, screen-share P2P WebRTC (`lib/screen-share.js:1-25`, 1.293 líneas), Talk, Remote tablet-like (touch/keys), Terminal interactivo y `view-only-access`. **No es acceso remoto de escritorio OS (RDP/SSH/VNC) ni Tailscale.**

---

## 7. Agente de SO

ScreenTinker **no tiene un agente de SO separado y genérico**; el control OS vive dentro del player nativo o en helpers privilegiados:

- **Linux/Pi:**
  - `native/packaging/linux/screentinker-pi.service`: systemd, `User=screentinker`, `Restart=always`, `Conflicts=getty@tty1` (el player posee KMS/display).
  - `native/packaging/linux/sudoers`: solo permite `/usr/lib/screentinker-pi/st-helper` como root.
  - `st-helper`: lista **fija de verbos**, sin verbo genérico "run", re-valida argumentos (`st-helper:1-11,21,175`). Verbos incluyen systemctl/reboot/poweroff, NTP, timezone, instalación de paquetes, etc.
  - `native/screentinker_native/platform/linux/privileged.py:1-20`: "la única puerta a root", argv sin shell.
  - `native/screentinker_native/system/os_health.py`, `system/updater.py`, `logic/os_health.py`.
- **Windows:**
  - Servicio `ScreenTinkerHelper` como LocalSystem (`native/.../winhelper/service.py:1-25`): pipe `\\.\pipe\screentinker-helper` con verbos fijos; solo el binario instalado en Program Files puede llamarlo; lanza/relanza el player en la sesión interactiva (`CreateProcessAsUser`) con backoff y watchdog (`WATCHDOG_STALL=120`).
  - `install` (peligroso): el helper obtiene él mismo el sha256 desde el servidor en config admin-writable (`ProgramData\ScreenTinker\config.json`, nunca el estado del player), y solo ejecuta si coincide; paquetes arbitrarios solo si `allow_package_install` se activó al instalar (`service.py:12-18`).
  - `native/packaging/windows/ScreenTinker.iss` para instalador.
- **Android:**
  - Device owner / provisioning (`ProvisioningActivity.kt`), kiosk lock task, `BootReceiver` (arranque y QUICKBOOT, `BootReceiver.kt:1-30`, admite acciones spoofables por diseño), `Relauncher`, `SystemControl` (volumen, brillo ventana Tier 0; brillo sistema/timeout con WRITE_SETTINGS Tier 1, `SystemControl.kt:1-20`), `AccessibilityEnabler`, `ShellExecutor` (comando `shell`), `DeviceInfo`, actualización APK.
  - Root solo en equipos con helper/root (comentarios en `remote`/`system`), `install_apk` para APKs.
- **macOS:** backend `platform/macos`, beta, sin self-update.
- **Capacidades OS declaradas** en `PlayerCapabilities.kt:123-254` (`system.reboot`, `system.kiosk`, `system.device_owner`, `system.shell`, `system.self_update`, `system.os_update` en Pi nativo) y `player-capabilities.js`.

### 7.1 Brechas frente a nuestro contexto
- **No existe** bootstrap desatendido de máquina (instalar Tailscale, SSH, RDP/RustDesk/VNC, usuario admin, hardening) ni acceso remoto por overlay; absence confirmada (`docs/UNATTENDED_BOOTSTRAP_REMOTE_ACCESS.md` no tiene implementación en código; grep `tailscale` solo aparece como rango CGNAT en `lib/enrol-key.js:164`, `lib/oidc.js:76` y como interfaz virtual en `lib/traffic-ledger.js:181`).
- **No existe** motor de optimización por perfiles (servicios/apps basura, energía, memoria/swap, dry-run, impacto, verificación, rollback); grep de optimización/debloat no encuentra módulo; solo gestures cosméticos. El único control de energía es `set_power_schedule`/`screen_on/off`/timeout/brillo.
- Health OS: `lib/device-health.js:1-20` (sanea reportes `device:os-health`, códigos de warning, política `notify|security|all`) y `routes/os-updates.js` (riesgo OS, snoozes, aceptaciones, política por workspace/grupo/dispositivo, `:56,180,247,305,314,323,341`) + `lib/os-risk.js` (313 líneas): buena base de **política** de actualizaciones del SO, pero la ejecución la hace el player nativo (Pi), no un agente general; Android OS updates no se gestionan.
- Windows helper es un servicio real, pero acoplado al binario ScreenTinker.exe y a su config; no es un agente reutilizable para otras tareas (p. ej. optimización o bootstrap).

---

## 8. OTA y actualizaciones

### 8.1 Mecánica
- **Endpoints de check/download no autenticados** (a propósito, el player consulta antes de tener identidad):
  - Android: `GET /api/update/check?version=&device_id=&forced=` (`server/server.js:2997-3108`), `GET /download/apk`, canal beta por display.
  - Nativos (Pi/Windows): factory `server/routes/native-update.js` (207 líneas) montada por `routes/pi-update.js` y `routes/win-update.js` (Windows además `anonymousLookup: true` para que el helper SYSTEM obtenga sha256, `win-update.js:30-38`); macOS solo download (`routes/mac-update.js`).
  - Respuesta: `{update_available, latest_version, current_version, download_url, sha256, size, reason}` (`native-update.js:1-15`).
- **Kill switches server-side:** `config.otaEnabled` y `devices.ota_enabled=0` se aplican en el servidor (`server.js:3010-3020`; `native-update.js:22-27`).
- **Breaker / anti-bucle:** `lib/ota-breaker.js` (264 líneas: phantom-version guard, rate breaker, eje no-progress), `lib/ota-download-guard.js` (52) global compartido entre APK/Pi/Windows, `lib/package-cache.js` (165) / `apk-cache.js`; throttles cliente (`OtaThrottle.kt`, `logic/ota_throttle.py`, `OtaCheckGate.kt`, `OtaInstallWindow.kt`) con presupuesto de intentos y backoff (p. ej. "manual update required" a los 3, reintento diario a los 40; `system/updater.py:9-11`).
- **Integridad:** el servidor anuncia `sha256` + `size`; el updater nativo descarga a `.part`, verifica size y sha256 contra lo anunciado antes de promover e instalar (`native/screentinker_native/system/updater.py:1-13,150,173,195-196`); Windows helper verifica sha256 obtenido por él mismo antes de ejecutar. `lib/apk-signature.js` **no verifica APKs**: extrae el checksum del certificado para el QR de device-owner (`apk-signature.js:1-12`). No hay firma separada de paquetes/version metadata (TUF/sigstore), la confianza es TLS + sha256 anunciado por el mismo servidor; si el servidor se compromete, controla el artefacto y el hash.
- **Rollout por olas y auto-halt:** `lib/ota-rollout.js` (347 líneas):
  - Familias `android|pi|win` (`:37`), 3 olas `WAVES = [10,50,100]` (`:36`), soak configurable (`OTA_ROLLOUT_SOAK_MIN`, default 120 min, `:46`), `gate()` limita por ola (`:144`), `health()` compara actualizados vs no actualizados (crash exits, pantallas oscuras, `:200`), `verdict()` (`:235`), `halt()` (`:261`), `tick()` avanza ola o completa (`:266-299`), `act()` permite aprobar/pausar/halt manual (`routes/ota-rollouts.js`, JWT + `requirePlatformAdmin`, auditado con `logActivity`).
  - **Rollback:** Pi y Windows pueden volver a la release anterior (paquete archivado); **Android no puede** bajar `versionCode` sin desinstalar/perder pairing (`ota-rollout.js:14-20,308`). El helper confía solo en el paquete de la release anunciada.
  - Beta channel Android por display; no existe beta para nativos (`native-update.js:27-30`).
- **Dispositivo:** Android `service/UpdateChecker.kt` + `OtaThrottle.kt` + `OtaInstallWindow.kt` (instalación programada); `Service/UpdateChecker` + `PackageInstaller`; en `native/.../system/updater.py` check cada 30 min + primer check a los 60s (`updater.py:39-43`) y `upgrade_restart.py`.

### 8.2 Crítica
- Es la parte más madura del repo: guías operativas reales (waves, soak, halt, breaker, guard, kill switch server-side, verificación sha256, rollback en 2 familias). Buen material para replicar el diseño.
- Pero: (a) confianza en el servidor como raíz de firma, sin firma de código independiente; (b) Android sin rollback; (c) sin anti-downgrade global formal más allá de `versionCode`; (d) sin TUF/actualizaciones reproducibles; (e) OS updates son solo política + script del player nativo, no OTA de SO completo; (f) Estado de rollout en SQLite local y reloj/tick del proceso (`start()`), no coordinado entre nodos salvo replicación mesh.

---

## 9. Seguridad

### 9.1 Controles presentes (verificados en código)
- **Cabeceras/CSP:** `helmet` con CSP estricta `script-src 'self' 'wasm-unsafe-eval'`, `script-src-attr 'none'` (`server/server.js:141-167,203-207`), CORS con allowlist (`:350-355`), excepciones acotadas para `/player?host=webos` y BrightSign (`:1007-1012`), `Socket.IO` CORS validado (`:105-112`). `maxHttpBufferSize` 10 MB (`:113`).
- **Auth web:** JWT HS256 (`jsonwebtoken`), `token_version` para invalidar todas las sesiones (`middleware/auth.js:26-40`), MFA/TOTP (`otplib`), passkeys/WebAuthn (`@simplewebauthn/server`, `routes/passkeys.js`), lockout de login, bcrypt cost 10 con dummy compare para timing (`routes/auth.js:233,402-410,546`), SAML/OIDC/LDAP/SCIM (`routes/org-sso.js`, `scim.js`, `landing` providers), recuperación con `recovery` role acotado.
- **PAT:** hash SHA-256 en DB, scopes con jerarquía, mount-by-exclusion, sin acceso a rutas JWT-only (`middleware/apiToken.js`, `config/api-surface.js`), `tokenRevokedSince`.
- **SSRF:** `lib/ssrf-guard.js` (526 líneas): parseo, blocklist IPv4/IPv6/CGNAT/metadata, `assertSafeUrl` con DNS lookup y pinned lookup, validación por hop en redirects (máx 4), `guardedRequest` (`:11,121,237,251,276,333-364`). Usado por data sources, AI upstream, media.
- **Secretos en reposo:** `lib/secretbox.js` AES-256-GCM con clave derivada de `JWT_SECRET` (rotar JWT_SECRET invalida secretos, fail-closed, `secretbox.js:1-8`, `lib/oidc-providers.js:247-252`); se usa para credenciales de storage, client secrets OIDC, private keys GDrive, view token, import trust (`lib/storage/index.js:157`, `lib/gdrive.js:71`, `lib/view-access.js:39`, `lib/trust/import.js:156`). **No se usa** para `device_token`/`enrol_key`/`pairing_code`.
- **Rate limiting y abuso:** express-rate-limit por ruta + `backstop-limiter`/`backstop-limit` app-wide, líneas base de IP con confianza Cloudflare solo desde rangos CF (`services/activity.js:1-55`), throttles de pairing, hooks, OTA.
- **Auditoría:** `activity_log` con `workspace_id`, IP real, actor; casos break-glass y support logueados (aunque userId NULL con identidad en details, `services/activity.js:39-60`); socket dashboard auditado igual que REST (`ws/dashboardSocket.js:35-75`).
- **Scan estático OWASP en CI:** `server/scripts/security-scan.js` mapea reglas a OWASP Top 10 2021 e impone baseline; job `security-static.test.js`. CodeQL y `npm audit`.
- **Path traversal / archivos:** `path.basename` + containment en screenshot (`server.js:2095-2097`), multer con límites, validaciones de nombres.

### 9.2 Hallazgos y riesgos
1. **Tokens de dispositivo y enrol key en texto plano** (`schema.sql:65`, `database.js:203,1879`, `lib/enrol-key.js:27-33`): un dump/backup de SQLite permite impersonar cualquier pantalla. Para nuestro diseño: hash de token en reposo o cifrado con KMS, y nunca loguear.
2. **Comandos sin firma ni idempotencia** (§4): un canal WS autenticado por bearer es el único control; no hay defensa en profundidad criptográfica en el borde.
3. **`shell` e `install_apk`/instalador de paquetes:** aunque restringidos a admin y capability, son RCE deliberada sobre el host del player (usuario del player; root/SYSTEM vía helper para paquetes con sha256 del servidor). Aceptable para producto self-hosted con operador de confianza; para SaaS multitenant es superficie de alto riesgo y debe ir separado del agente mínimo (nuestro v1 lo excluye).
4. **Secretbox deriva de `JWT_SECRET`:** rotar el secreto de sesión rompe/descifra mal todos los secretos almacenados (fail-closed, pero acopla custodia de claves); no es KMS/vault.
5. **Deuda estática alta en el baseline** (272 sinks innerHTML, 234 SQL dinámico, 107 HTML server, etc.) — el proyecto los considera mitigados/aceptados y el scanner solo bloquea nuevos; indica superficie amplia donde un error puntual puede ser XSS/SQLi.
6. **Trust model de plugins:** documentado explícitamente como **no sandbox** (`docs/plugins.md:7-15,190-195,315,436`): plugins locales aprobados por platform admin son código trusted en el proceso; el manifest/allowlist de red acota descuido, no malicia.
7. **Sin RLS**: fuga cross-tenant por una ruta nueva que olvide `resolveTenancy` es el riesgo estructural; hay tests guard, pero la garantía es de proceso, no de DB.
8. **Dependencias:** 31 deps de servidor (superficie amplia: AWS, Azure, SAML, LDAP, WebAuthn, Stripe); CI corre `npm audit` high+, pero no se verificó lockfile/SBOM en este spike.
9. **Dispositivos legacy:** baseline de capacidades "optimista" puede ofrecer botones que el equipo no puede cumplir (mitigado con capability declarations y tests de paridad).
10. **Sin firma de paquetes OTA independiente del servidor** (§8).

---

## 10. Extensibilidad

- **Plugins locales trusted:** `docs/plugins.md`; `plugins/` con 6 ejemplos (countdown, family-apps, hello-page, json-api, webhook); runtime `server/lib/plugins/` (2.491 líneas: load/validate-manifest/registry/secrets/inbox/kiosk/dashboard-pages/submissions). Aprobación de zip por platform admin (`routes/admin-plugins.js`, `plugin-submissions.js`), manifest JSON (`plugins/hello-page/plugin.json`), routers `/api/plugins/:id` con auth+tenancy, páginas de dashboard, widgets, data sources, kiosk router con fence de red (`lib/plugins/allowlist.js`). **No hay sandbox/VM.**
- **Hooks entrantes / automatización:** `server/lib/automation/hooks.js` (818 líneas), `events.js` (295), `overrides.js` (167); `routes/automation.js`; webhooks con secreto comparado en tiempo constante (`hooks.js:66-69`), rate limit por hook (`:96-105`), acciones sobre tablas/alerts/CAP, integración con `routes/zapier.js` y `routes/triggers.js`. ~1.280 líneas en `lib/automation`.
- **Data sources:** `server/lib/data-sources/` con tipos built-in y resolvers (REST, CSV, Google Sheets, RSS, iCal, weather, Home Assistant, Shopify, Square, POS, table/tabular); `routes/data-sources.js`; refresco con slots, cifrado de credenciales, `ssrf-guard`. Extensible vía plugins.
- **API pública:** OpenAPI 3.1 `docs/openapi.yaml` (20.421 líneas, 195 paths; público-only verificado en CI) + `docs/openapi-internal.yaml` (168 líneas); partición de routers data-driven (`config/api-surface.js`). Buena documentación de contrato.
- **MCP:** `routes/mcp.js` (endpoint `POST /mcp`): cada tool se ejecuta como llamada HTTP loopback a la propia API pública con el token del caller, reutilizando auth/tenancy/rate limits (`routes/mcp.js:1-18,30-50`).
- **SSO/identidad enterprise:** OIDC, SAML, LDAP, SCIM (`routes/scim.js`, `org-scim.js`, `org-sso.js`), passkeys, MFA.
- **Node Mesh:** `server/lib/mesh/` (~9.861 líneas, 30 tests): nodos que se enrolan entre sí (hub/site/proxy/player), replicación de tablas, `routes/mesh-*.js`, `ws/meshSocket.js`; **off por defecto** con flags `MESH_ACCEPT_ENROLLMENT`, `MESH_ALLOW_UPLINK`, `MESH_MAX_DEPTH`, `MESH_MIN_NODE_VERSION` (`docs/mesh-directive.md:29-38`; `server/config.js:277` default `2.0.0-0`). Arquitectura ambiciosa pero pensada para redes self-hosted de nodos, no para SaaS central.
- **Triggers/experiments/corporate/agency:** triggers de interacción, experimentos A/B, multi-org corporate con guards propios (`server/lib/corporate/*`), scopes `agency`.

**Crítica:** extensibilidad potente para un producto self-hosted, pero casi toda es **in-process trusted**; no hay aislamiento de terceros, marketplace firmado ni sandbox de plugins. El mesh es interesante como patrón de federación, no como sustituto de un plan de control multi-tenant con Postgres.

---

## 11. Licencia y mantenimiento

- **Licencia:** MIT (`LICENSE:1-3`, "Copyright (c) 2026 ScreenTinker"). Permite uso comercial, fork, modificación y redistribución con aviso de copyright/licencia. Dependencias con licencias variadas (PySide6 LGPL-3.0 en native, ver `native/README.md`; paquetes npm estándar) — revisar cumplimiento si se redistribuye el binario/player.
- **Mantenimiento:** `SECURITY.md:1-15` se describe como "one-person open-source effort" con respuesta 3–5 días hábiles; `CODEOWNERS` en `.github/CODEOWNERS`; releases frecuentes documentadas en `CHANGELOG.md` (3.1.5 → 3.4.0 con 640 KB de changelog), `release-notes.json`, docs 123 archivos, CI robusto (Node 22.14/22/24, CodeQL, audit, tests multiplataforma, Android, Roku, SSSP3).
- **Riesgo de mantenimiento:** bus factor 1; codebase muy grande y con estilo propio (comentarios largos, acoplamiento a SQLite/Socket.IO/eventos); el clon shallow no permite medir frecuencia/autores reales. Si se forkea, el costo de mantenimiento recae íntegro en nosotros y las mejoras upstream serán difíciles de mergear por el tamaño de los cambios arquitectónicos necesarios (Postgres/RLS, agente separado).
- **Ecosistema:** 31 deps de producción amplias (AWS/Azure SDK, Stripe, SAML, LDAP, WebAuthn) → lockfile grande y actualizaciones periódicas de seguridad.

---

## 12. Mapeo contra nuestro producto y veredicto

### 12.1 Matriz requisito → ScreenTinker → decisión

| Requisito de nuestro contexto | Qué trae ScreenTinker | Gap / veredicto |
|---|---|---|
| Multi-tenant real (cliente→proyecto→sitio→dispositivo) | Org→workspace + roles workspace/org, filtros app + tests guard | **Adaptar concepto, construir capa tenant** con PostgreSQL + RLS (no reutilizar SQLite/tenancy.js tal cual) |
| Auth admin, MFA, SSO, RBAC, API tokens | Muy completo (JWT versión, TOTP, passkeys, SAML/OIDC/LDAP/SCIM, PAT con scopes, API surface) | **Reutilizar patrones/diseño** (o portar modelos); añadir RBAC jerárquico por sitio/proyecto |
| Enrolamiento desatendido con token one-time TTL corto | Pairing 6 dígitos + admin claim + enrol key URL; tokens en texto plano | **Construir** flujo bootstrap one-time; hash/cifrado de credenciales; TTL/uso único reales |
| Comandos firmados, idempotentes, TTL, allowlist, auditoría con resultado | Catálogo amplio, capability/admin gating, validación, auditoría de aceptación | **Construir** firma, command_id/idempotencia, cola persistente + ACK/resultado; reutilizar catálogo/validadores como referencia |
| Agente OS mínimo separado (Windows/Linux), heartbeat, métricas, privilegios mínimos | Helpers privilegiados Pi (st-helper) y Windows (service SYSTEM) acoplados al player; Android device-owner; OS health-policy | **Adaptar diseño de privilegios/helpers**; **construir** agente separado con bootstrap/Tailscale/SSH/RDP |
| Player kiosco (web/URL/slides/mixto), offline, watchdog, proof-of-play | Player web 12K HTML + SW prune-to-playlist, Android/native players, proof-of-play, liveness watchdog | **Reutilizar patrones/specs**; el código web está acoplado a Socket.IO/tablas; evaluar port mínimo |
| Optimización OS reversible por perfiles | **No existe** (solo power schedule/brillo/timeout) | **Construir** desde cero |
| SambaPOS kiosco orquestación | **No existe** (0 matches) | **Construir** conector |
| Shopify sync CMS opcional | Solo data source resolver/experimentos POS | **Construir** sync catálogo/medios/publicación selectiva |
| Acceso remoto Tailscale/SSH/RDP | No existe (solo CGNAT/CIDR y view-only/screen-share WebRTC) | **Construir** bootstrapper/acceso remoto |
| Version gating (`min_agent_version`/`min_player_version`) | No aplicado a publicación; solo se registra versión; capabilities declarativas | **Construir** gate en manifiesto/API; reutilizar idea de capabilities |
| OTA segura con rollout/rollback | Maduro: olas 10/50/100, soak, auto-halt, rollback Pi/Win, breaker/guard, sha256 | **Adaptar/replicar diseño**; añadir firma independiente y rollback Android/plan de downgrade |
| Plugins/automatización/integraciones | Plugins trusted, hooks inbound, data sources, MCP, Zapier, mesh, OpenAPI 195 paths | **Reutilizar patrones**; nuestro multi-tenant SaaS requiere aislamiento/sandbox distinto |
| Panel web/UI/UX | Dashboard vanilla JS 229 archivos (~233K líneas), features amplias | **Referencia/adaptación selectiva**, no arrastrar el frontend entero (sin build, acoplado) |

### 12.2 Decisión

- **Reutilizar** (copiar/adaptar bajo MIT): patrones e ideas de `player-capabilities`, `ota-rollout`/`ota-breaker`/`ota-download-guard`, `ssrf-guard`, `security-scan` OWASP + tests guard, modelo de proof-of-play (`client_event_id`), SW offline prune-to-playlist (concepto), política OS health/risk (concepto), hooks con rate-limit/timing-safe, diseño de helper privilegiado de verbos fijos (Linux/Windows), catálogo de comandos y switches por display.
- **Adaptar con cuidado:** player web/HTML solo si se acepta su protocolo o se invierte en un adaptador; tenancy/roles como especificación (no código); patrón de API-surface + PAT scopes.
- **Construir desde cero:** backend multi-tenant PostgreSQL/RLS (o equivalente), enrolamiento desatendido one-time, cola/outbox de comandos firmados idempotentes con auditoría de resultado, agente OS separado + bootstrap/Tailscale/SSH/RDP, optimización por perfiles con dry-run/rollback, conector SambaPOS, sync Shopify, version gating y manifiesto de contenido.
- **No hacer fork de ScreenTinker** para nuestro producto: el costo de convertir SQLite→Postgres/RLS, cola en memoria→persistente/firmada, player+helpers acoplados→agente separado y añadir los diferenciadores supera a construir sobre stack propio usando ScreenTinker como referencia. Como producto self-hosted si el objetivo fuese signage genérica, sería un excelente candidato; no es nuestro caso.

### 12.3 Demo 1 semana vs MVP

**Semana demo (1 dev senior, alcance congelado):**
- Día 1–2: esqueleto stack objetivo (API + Postgres + RLS/tenant guard + auth), entidades tenant/site/device/content.
- Día 2–3: enrolamiento one-time token (TTL corto, un uso, hash en DB), heartbeat WS, screenshot y reboot como comandos **firmados/idempotentes** con outbox y auditoría de resultado; version gating básico.
- Día 3–5: web player kiosco con URL/slides, cache offline simple, watchdog/reconexión; UI mínima de admin; 1 integración stub (SambaPOS o Shopify) y 1 perfil de optimización dry-run si el tiempo permite.
- **No** intentar: fork de ScreenTinker, players Android/native, mesh, plugins, multi-plataforma, Tailscale completo. Si se usa ScreenTinker en la demo, hacerlo como **demo paralela/benchmark** de UX, no como backend de la demo.

**MVP (2 devs, ~6–10 semanas):**
1. Base multi-tenant/RLS + auth/RBAC + API versionada + auditoría (1–2 sem).
2. Agente OS Windows/Linux separado + enrolamiento bootstrap + heartbeat/métricas + comandos firmados/idempotentes (`screenshot`, `reboot`, `start/restart_player`, `load_content`) + bootstrapper Tailscale/SSH/RDP (2–3 sem).
3. Contenido/player kiosco (perfiles, slides/URL/mixto, publicación con gate de versión, caché atómica/offline, proof-of-play, watchdog) + (1–2 sem).
4. Perfiles de optimización con dry-run/verificación/rollback + conector SambaPOS kiosco + sync Shopify opcional con overrides (2–3 sem).
5. Hardening, pruebas con 2–3 equipos piloto, observabilidad/backups (1 sem).
Nota: es estimación de planificación basada en alcance; el repo de ScreenTinker no fue modificado ni probado en ejecución.

### 12.4 Riesgos principales

| Riesgo | Impacto | Mitigación |
|---|---|---|
| Intentar forkear ScreenTinker y "portarlo" a Postgres/RLS/agente separado | Muy alto: >6–12 meses de reescritura encubierta, divergencia upstream | No forkear; usar como referencia; extraer piezas aisladas bajo MIT con tests propios |
| Secretos de dispositivo en texto plano / pairing débil | Robo de DB/backups permite impersonar pantallas | Hash/cifrado de tokens, one-time bootstrap token TTL corto, rotación, mTLS opcional |
| Comandos privilegiados (`shell`, paquetes) en SaaS | Escalada/RCE si admin/PAT se compromete | Mantener fuera del v1; allowlist mínima, firma, aprobaciones, aislamiento de agente |
| Confianza en servidor como firma OTA | Compromiso del servidor distribuye paquetes maliciosos | Firma independiente (TUF/sigstore/llave offline), anti-downgrade, verificación en agente |
| Mantenimiento one-person / deuda estática | Estancamiento y CVEs si se depende de upstream | Stack propio + patrones copiados con atribución; seguimiento de advisories |
| SQLite y estado en memoria del diseño original | No escala a SaaS multi-nodo | Postgres/RLS, outbox persistente, sesiones/colas compartidas |
| Scope creep en demo/MVP (players múltiples, mesh, plugins) | Incumplimiento de plazo | Congelar alcance demo; agent-first; 1 player web + 2 SO como máximo en MVP |

---

## Anexo A — Evidencia rápida (ruta:línea)

- MIT: `LICENSE:1-3`. Node ≥22.14: `server/package.json` (engines). 31 deps prod: `server/package.json`.
- Esquema/migraciones: `server/db/schema.sql` (886 líneas; `devices` 61-83, `content` 106, `assignments` 130, `screenshots` 145, `layouts` 156, `schedules` 257, `play_logs` 359, `playlists` 409, `playlist_items` 428, `api_tokens` 625, `data_sources` 695); `server/db/database.js:92-93` (migrate-multitenancy), `:138` client_version, `:203` device_token, `:1879` enrol_key, `:5178` ota_rollouts.
- Tenancy/RBAC: `scripts/migrate-multitenancy.js`, `docs/multi-tenancy-design.md:1-25`, `server/lib/tenancy.js:18-20,64,115,131`, `server/lib/permissions.js:10-48`, `server/config/api-surface.js:12-15,28,97,314`, `server/server.js:2564-2763`.
- PAT: `server/middleware/apiToken.js:1-25`, `server/routes/tokens.js:1-6`, `server/server.js:1916-1926`.
- Pairing/enrol: `server/server.js:3834-4060` (3860, 3885, 3966), `server/lib/pair-lockout.js:3-13,91-99`, `server/ws/deviceSocket.js:2080-2099,477-485`, `server/lib/enrol-key.js:1-45`, `docs/view-only-access.md`.
- Comandos: `server/lib/device-command.js:25,131,147,191,242,260,292,449,515`; `server/lib/command-queue.js:28-29,113-116,124,195`; `routes/devices.js:1402,1420`; `routes/device-groups.js:680,706`; `ws/dashboardSocket.js:35-75,630`; `lib/device-remote-access.js:1-20`; `lib/player-capabilities.js`; `services/activity.js:39-60`.
- Contenido/player: `routes/playlists.js:1590,1869,2073`; `server/player/index.html` (12.681), `sw.js:9-16,63-74,261,284-294,489`, `kiosk-player.js` (939); `ws/deviceSocket.js:118-170,2734-2784,4293`; `server/server.js:2066-2102`; `lib/device-preview.js`, `docs/device-preview.md`, `docs/live-video.md:1-13`, `lib/screen-share.js:1-25`, `lib/remote-url.js:1-20`, `lib/data-sources/shopify-resolver.js:55-73`.
- Players: LOC por carpeta (medidos con `find`/`wc`); `docs/player-parity.md`; `android/.../telemetry/PlayerCapabilities.kt:123-254`; `service/LivenessWatchdog.kt:1-35`, `service/BootReceiver.kt:1-30`, `system/SystemControl.kt:1-20`, `admin/ProvisioningActivity.kt:4,36-39`.
- Agente OS: `native/packaging/linux/screentinker-pi.service`, `native/packaging/linux/sudoers`, `native/packaging/linux/st-helper:1-11,21,175`; `native/screentinker_native/platform/linux/privileged.py:1-20`; `native/screentinker_native/winhelper/service.py:1-25,336,471,501,540`; `server/lib/device-health.js:1-20`; `routes/os-updates.js:56,180,247,305,314,323,341`; `lib/os-risk.js` (313).
- OTA: `server/server.js:2997-3108`; `routes/native-update.js:1-30`; `routes/win-update.js:30-38`; `lib/ota-rollout.js:4-27,36-37,144,200,235,261,283-299,308`; `routes/ota-rollouts.js`; `lib/ota-breaker.js`, `lib/ota-download-guard.js`, `lib/package-cache.js`; `native/.../system/updater.py:1-13,150,173,195-196`; `lib/apk-signature.js:1-12`.
- Seguridad: `server/server.js:105-113,141-167,203-207,350-355,1007-1012`; `middleware/auth.js:1-40`; `routes/auth.js:233,402-410,546`; `lib/ssrf-guard.js:11,121,237,251,276,333-364`; `lib/secretbox.js:1-8`; `services/activity.js:1-60`; `scripts/security-scan.js:1-30`; `server/test/security-baseline.json`; `.github/workflows/ci.yml:333-343,425-427`; `.github/workflows/codeql.yml:27,47`; `docs/plugins.md:7-15,36,190-195,315,436`.
- Extensibilidad: `server/lib/plugins/` (2.491 líneas, 17 archivos); `plugins/*/plugin.json`; `server/lib/automation/hooks.js:1-25,66-69,96-105`; `routes/mcp.js:1-18,30-50`; `server/lib/data-sources/*`; `server/lib/mesh/` (9.861 líneas, 30 tests); `docs/mesh-directive.md:29-38`; `server/config.js:277`; `docs/openapi.yaml` (20.421 líneas, 195 paths); `docs/openapi-internal.yaml` (168).
- Licencia/mantenimiento: `LICENSE:1-3`; `SECURITY.md:1-15`; `CHANGELOG.md:3,137,198,...`; `native/README.md` (PySide6 LGPL-3.0); git `21dc34c chore(release): v3.4.0`.

## Anexo B — Limitaciones del análisis
- No se ejecutaron tests ni la app; hallazgos son estáticos sobre v3.4.0.
- El clon es shallow (sin historial); conclusiones de mantenimiento se apoyan en CI/CHANGELOG/SECURITY, no en métricas de commits/autores.
- Los conteos de LOC son aproximados (find + wc, excluyendo `node_modules`/`vendor`; algunas carpetas de player incluyen HTML/CSS/XML).
- No se auditó línea por línea cada ruta; se priorizaron rutas núcleo y grep dirigidos a los 12 puntos solicitados.
- No se revisaron legalmente licencias de todas las dependencias transitivas.
