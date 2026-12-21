# Informe de análisis — Vitrail v1.1.0 como base/referencia para la plataforma Samba Media

Análisis en solo lectura del repo `references/vitrail` (tag `v1.1.0`, commit `bf448246e91ac8c6b77688d3da4b61d3ac370f08`, 2026-11-14; clon shallow de 1 commit). Contrastado con `SUMMARY_FOR_DEV.md`, `docs/PROJECT_ARCHITECTURE.md`, `docs/OS_AGENT_ARCHITECTURE.md`, `docs/OS_SUPPORT.md`, `docs/ONE_WEEK_DEMO_PLAN.md`, `docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`, `docs/WRAP_VS_BUILD.md` y `docs/UPSTREAM_SPIKE.md`. Todas las rutas citadas son relativas a `references/vitrail/` salvo que se indique otra cosa.

---

## 0. Resumen ejecutivo y veredicto

**Qué es Vitrail:** CMS de digital signage self-hosted, multi-tenant real (RLS PostgreSQL), con 6 superficies de player (Linux, Windows, Raspberry Pi, Android, ChromeOS PWA, BrightSign) + extensión Chrome, player web, audio in-store, retail media/campaigns/advertiser portal, gobernanza jerárquica, Proof-Of-Play firmado Ed25519+Merkle, OTA con rollback automático de motor Electron, offline-first content store e IA opcional BYOK.

**Qué NO es:** no es un agente de sistema operativo. No existe un servicio de agente separado del player (Windows service/systemd) con cola persistente de comandos, idempotencia, TTL, ack/resultado, comandos firmados y allowlist. Los "comandos remotos" son un `PUBLISH` efímero por Redis → WebSocket que el proceso player ejecuta en caliente (`players.py:696-830`, `ws.py`). No hay SambaPOS, Shopify (0 coincidencias en código/docs), optimización de SO, actualización de SO, diagnóstico de sistema ni acceso remoto. Tampoco hay `min_agent_version` ni gating por versión de agente (solo `min_player_version` en targeting de campañas/org y `min_firmware_version` para BrightSign).

**Veredicto:** **no usar como base directa tal cual**. Sirve muy bien como **referencia de patrones y donante selectivo** (si se acepta AGPL-3.0-or-later) para: modelo RLS multi-tenant, RBAC/gobernanza, content store offline, diseño OTA con rollback de motor, PoP Ed25519/Merkle, webhook HMAC, SSRF guard y empaquetado de players kiosco. Construir aparte el **agente OS** (servicio independiente, comandos firmados persistentes), conectores SambaPOS/Shopify, perfiles de optimización y acceso remoto; adaptar el modelo de datos si se fork (falta concepto "proyecto" entre cliente y sitio, y el player actual mezcla agente+player en un proceso que corre en sesión de usuario, no como servicio).

**Esfuerzo (1 dev senior, con Vitrail como referencia/fork parcial):**
- **Demo funcional < 7 días:** factible de forma ajustada (~5–7 días) si se reutiliza Vitrail para contenido/player/admin y se escribe un **agente mínimo independiente** (registro, heartbeat, polling/WS, `reboot`, `screenshot`, `refresh_content`, servicio systemd/Windows) + fallback offline. Sin agente real (usando solo el player Electron) el demo baja a ~1–2 días, pero no cumple el criterio "acción remota desde el agente" de `ONE_WEEK_DEMO_PLAN.md`.
- **MVP:** ~8–12 semanas con 2 devs (o 6–8 con 3) partiendo de fork/adaptación de Vitrail; ~12–16 semanas si se construye stack propio y Vitrail solo se usa de referencia. Incluye agente robusto + outbox firmado, multi-tenant, player offline, OTA firmado con rollback, conectores SambaPOS/Shopify, optimización con dry-run/rollback, hardening y cumplimiento AGPL. No incluye retail media, IA ni video walls (fuera de alcance MVP).

---

## 1. Arquitectura, stack, tamaño, ejecución y calidad

**Stack** (`backend/pyproject.toml`, `frontend/package.json`, `docker-compose.yml`):
- Backend: Python 3.12, FastAPI, SQLAlchemy 2.0 async, Alembic (131 migraciones), Pydantic v2, Celery 5 + Redis 7, asyncpg/psycopg2, bcrypt/passlib, python-jose, pyotp, boto3 (MinIO/S3), httpx, feedparser, Pillow, reportlab, ldap3, firebase-admin, LiteLLM (opcional IA).
- Datos: PostgreSQL 16 + pgvector, Redis 7, MinIO.
- Frontend: Next.js 15.5.29, React 19, TypeScript, Tailwind 3, TanStack Query, next-intl (5 idiomas: en/fr/de/es/pt; `frontend/messages/*.json` ~3.6k líneas c/u), 49 páginas (dashboard, portal anunciante, share público).
- Workers Celery: analytics, assistant, campaign, engine, event, feedback, feed, generation, media, notification, ota, pop, promo, report, screenshot (docker-compose).
- Servicios compose: postgres, redis, minio, backend, celery-worker, celery-media, celery-screenshot, celery-beat, frontend, feed-proxy, ollama, litellm, mailpit.

**Tamaño (LOC limpio aproximado, excluyendo generados/node_modules):**
- `backend/app` 69.430 líneas Python; `backend/tests` 48.397; migraciones 8.277.
- `frontend/src` 50.635 líneas TS/TSX (194 archivos).
- Players: `player-linux/src` 8.688; `player-windows/src` 8.057; `player-rpi/src` 7.982; `player-android/.../src` 8.215 Kotlin; `player-extension` 6.313; `frontend/public/player-chromeos` ~6.700 JS; `player-brightsign/autorun.brs` 2.261 líneas BrightScript.
- `installer` 1.236 Python. Total ~230–250k LOC propio. Proyecto grande y denso (~473 rutas HTTP/WS en 41 módulos de endpoints).

**Ejecución/operación:**
- `docker-compose.yml` + `demo-start.sh` (modos `--quick/--full/--force`), `Makefile`.
- `install-ubuntu.sh`: instala Docker, clona en `/opt/signflow`, genera `.env` con secretos, construye, migra, crea organización + admin con contraseña aleatoria y secreto 2FA impresos una vez, servicio systemd, nginx en **puerto 8080 HTTP**. El propio README advierte que para Internet hay que poner TLS delante (`deploy/caddy/Caddyfile.example`). Backups con `deploy/backup/signflow_backup.sh` (pg_dump + espejo MinIO, rclone, alerta Telegram/Uptime Kuma).
- Dependencias pesadas: Chromium/Electron 42, Playwright en imagen screenshot, ffmpeg/poppler/OCR probablemente para documentos, pgvector, Ollama/LiteLLM opcionales. Huella operativa alta para un equipo pequeño.

**Calidad/CI:**
- 140 archivos de test, 1.687 funciones `test_` en backend; ~18 archivos de test Node en `player-rpi/test/` (tests compartidos con Linux/Windows) y Playwright en frontend.
- `.github/workflows/ci.yml`: pytest con Postgres+pgvector, Redis y MinIO reales, `node --test` de players, `tsc` + eslint + build + Playwright. `release.yml`: empaqueta bundles de players en tags `v*` y firma APK Android con secrets.
- Código muy comentado (en francés) con fechas e incidentes concretos (jun–nov 2026): "mesuré le 2026-08-06", "leçon du 14/11", auditorías de seguridad. Señal de proyecto cuidado, pero también de un ritmo de parches reactivos enorme y poca historia git (shallow 1 commit).

---

## 2. Multi-tenancy, RLS y RBAC

**Fortaleza real, no solo marketing:**
- `backend/app/db/session.py:7-32`: la sesión de aplicación usa el rol no-superuser `signflow_app` (`DATABASE_APP_URL`) con fail-fast si falta o coincide con el superuser `DATABASE_URL` (evita bypass de RLS). Comentarios documentan que el compose cliente olvidó esta variable el 2026-07-30 y se medía bypass total.
- `session.py:107-123`: `SET LOCAL app.current_org_id = '<id>'` en evento `after_begin` desde `session.info['current_org_id']`, robusto ante pooled connections y transacciones; sesión worker `signflow_worker` con `BYPASSRLS` reservada a auth/lookups cross-tenant/Celery (`session.py:125-142`).
- Migraciones con `ENABLE/FORCE ROW LEVEL SECURITY` y policies `*_org_isolation` en 0002, 0003, 0004, 0007, 0008, 0009, 0011, 0019, 0020, 0044 (auditoría RLS), 0060, 0062, 0063, 0066, 0068, 0079, 0081, 0085, 0088, 0126, etc. `0119_force_rls.py` añade `FORCE ROW LEVEL SECURITY` a 19 tablas tenant y razona explícitamente el riesgo de Postgres gestionado (dueño no superuser).
- Higiene: `0009_audit_log.py` + `0121_audit_log_append_only.py` (auditoría append-only), tests `test_rls*`/`test_audit_append_only.py`, scripts `idor_scan.py`, `gen_role_matrix.py`.

**RBAC y jerarquía:**
- `backend/app/services/rbac.py`: roles directos + por grupos, deny explícito, bypass `CMS_SUPER_ADMIN`; `core/deps.py:302-350` define `require_super_admin`, `require_org_admin`, `require_server_operator`, y 207 usos de `require_permission(...)` + 125 de `require_org_admin` en endpoints.
- Jerarquía de negocio: `organizations → sites → site_groups`, `player_groups`, `tags`; gobernanza jerárquica (`cms_governance_nodes`, `delegation_rules`, `approval_workflow` migr. 0081, `services/governance_engine.py` compila programa fusionado por bandas y presupuesto `sec_per_cycle`, determinista); portal de anunciante separado (`portal.py`).
- Tasas/tenant y cuotas: spend caps IA (`0126_ai_spend_caps.py`), límites de presupuesto de conexiones (`core/pooling.py`).

**Matices/riesgos:**
- Varias rutas de administración usan `get_db_worker` (BYPASSRLS) confiando en filtros manuales (`organizations.py`, auth). Correcto si la disciplina se mantiene, pero es superficie de error.
- `cms_events` y tablas añadidas después de 0119 deben verificarse una a una para `FORCE` (la migración 0119 cubrió 19 tablas; el comentario de `ws.py` sobre `cms_events` sugiere política sin FORCE). No hay `FORCE` global automático verificable.
- No existe el concepto "proyecto/instalación" del producto Samba Media entre cliente y sitio; sí `org → site → group → player` y tags. Encaja con multi-tenant pero habría que mapear o extender.
- Multi-tenant RLS es a nivel de BD; no hay aislamiento por esquema/BD ni RLS en MinIO (objetos por bucket/claves, URLs firmadas).

---

## 3. Enrolamiento y provisioning

- `backend/app/api/v1/endpoints/provisioning.py`: tokens de org `sfp_<urlsafe(32)>` (hash SHA-256 en BD), scope `player:register`, `expires_at`, `max_uses`; payloads individuales/lote (`per_machine/shard` hasta 500 o `shared count`) que **pre-crean** el `CmsPlayer` (`provision_target_player`) y devuelven `backend_url` + token; `POST /players/register` público canjea `org_token`, re-asocia por `provision_target_player` o por `serial` en `capabilities.bs_serial` (self-heal), respeta `max_uses` (409 al agotar) y emite JWT de player.
- Claves de operador `sfk_` con scope `provisioning:operator`, TTL por defecto 90 días (hasta 730), revocables y auditadas (`provisioning.py`, `installer/README.md`). Hay también claves `sfr_` (export BI) y `sfi_` (import campañas), hasheadas SHA-256 con prefijo.
- Token de player: JWT HS256 `type=player`, por defecto 60 días (`config.py:113`), rotación proactiva 20 días antes (`player_token.py`), ventana de gracia 14 días para el token anterior (`player_token_prev`), aceptación en WS de token expirado si identidad coincide y renovación push `token:refresh` (`ws.py:3075-3167`). Revocación = no coincidencia con token guardado; endpoint admin `POST /players/{id}/token`.
- `installer/signflow_provision` (Python, empaquetable): payload JSON + drivers SSH (Linux/RPi), WinRM (Windows), ADB (Android), ZIP SD (BrightSign), imagen bootable RPi (`installer/image-rpi`), verificación de "online" (`signflow_check.py`). El README es honesto y preocupante: un primer anuncio de "validado en hardware" era falso; 14 defectos encontrados y corregidos; BrightSign nunca validado online contra hardware; ChromeOS fuera de alcance. SSH usa `sudo`/script, Windows `server_cert_validation="ignore"` en WinRM (`drivers/windows.py:68`) y contraseña por parámetro (`--winrm-password`).
- **Ausencias:** sin mTLS ni atestación de dispositivo, sin prueba de posesión de hardware más allá del token; el robot de registro es público con rate-limit global (600/min/IP, fail-open si Redis falla) — un token `sfp_` filtrado (p. ej. en logs de inventario o SD) permite registrar un equipo hasta agotar usos. El token de player se guarda en claro en el disco del player (`config.json`/`sf.token`), fuera de TPM/Keystore; en admin el JWT vive en `localStorage` (`frontend/src/lib/api.ts:12-84`).

---

## 4. Comandos remotos y agente OS (brecha principal)

**Catálogo actual de comandos por player** (`backend/app/schemas/player.py:158-225`): `restart, reboot_os, reset_config, screenshot, maintenance, quit_app, display_command, detect_capabilities, toggle_overlay, play_now, hdmi_input, set_timezone` (y `display_command`: power_on/off, set_input, set_brightness, get_status, run_startup_sequence). `POST /players/{id}/command`, `POST /players/commands` (bulk por targets org/site/site_group/group/player/tags), `POST /players/{id}/display/command`.

**Cómo funcionan realmente** (`players.py:696-830`, `880-916`):
- Se publica JSON en Redis `signflow:player:{id}:cmds` (`{"type":"player:command","command":...,"params":...}`); el WS del player lo reenvía a su handler local. Si el player está offline, el comando **se pierde**. No hay tabla/outbox persistente, ni `command_id`, ni idempotencia, ni reintentos, ni TTL, ni ack/resultado estructurado (solo logs y `display:status`/`player:event`; `screenshot` sube por HTTP `POST /players/{id}/screenshot` con auth de player y luego URL firmada). No hay firma criptográfica de comandos: el único control es TLS + token JWT del player. Auditoría CMS en `CmsAuditLog` (`command`, `player_bulk_command`).
- PIN de 6 dígitos solo para comandos destructivos en **masa** (`services/pin_guard.py:1-50`: reboot_os, restart, reset_config, quit_app, maintenance, hdmi_input, set_timezone, display_command), con lockout 3 intentos/15 min. En el comando individual no hay PIN ni aprobación.

**Quién ejecuta:** el **proceso player** (Electron/Android/BrightScript), no un servicio de agente:
- Linux: `player-linux/src/main.js:1762-1927`. `restart` → `app.relaunch()`; `reboot_os` → `dbus-send` a logind (evita sudo tras relaunch); `set_timezone` → helper `signflow-ntp-apply`/systemd con sudo/polkit; `screenshot` con `webContents.capturePage`/mpv; `detect_capabilities` ejecuta script bash.
- Windows: `player-windows/src/main.js:1638-1735`. `reboot_os` → `shutdown /r /t 5`; `set_timezone` → `tzutil`; `detect_capabilities`/métricas → PowerShell. Todo dentro del usuario de sesión del player; no hay servicio Windows que opere en Session 0.
- Android: `MainActivity.kt:749-...`, `1324-1340`. Device Owner `DevicePolicyManager.reboot()` (o `su`), lock task, `screenshot` por MediaProjection, OTA por `OtaUpdater`.
- BrightSign: `autorun.brs` (`HandleCmd`, `HandleDisplayCommand`, `StartScreenshot`, `DoFirmwareUpdate`, etc.) con DWS local para snapshot/energía.
- ChromeOS PWA: opcionalmente llama a un kiosk agent local si existe `sf_kiosk_agent` en `localStorage` (`frontend/public/player-chromeos/signflow.js:104-137`), no incluido en el repo. Extensión Chrome/player web sin acciones OS.

**Contraste con `docs/OS_AGENT_ARCHITECTURE.md`:** faltan servicio independiente, allowlist por SO con adaptadores, heartbeat/telemetría de agente, cola persistente + idempotencia + firma de comandos, resultado/exit code, actualización firmada del agente, separación player/agente (el player actual es a la vezUI y ejecutor privilegiado), perfiles de optimización y acceso remoto. El gating de versión de agente/player tampoco existe como requisito de ejecución: `min_player_version` (`backend/app/workers/event_worker.py:853-1011`) solo excluye players de campañas/targeting si están por debajo, y `min_firmware_version` es exclusivo de BrightSign (`updates.py:296-310`).

---

## 5. Contenido, player, offline-first y Shopify

- **Contenido:** biblioteca de medios con carpetas/etiquetas, plantillas multi-zona (cualquier resolución/rotación), playlists con staging ("Publicar" snapshot), programaciones/eventos con prioridades y targeting, feeds RSS/Atom, documentos (PDF/PPTX), URL display con screenshot de servidor (Playwright) y fallback, VOD, promo templates, audio baskets con ducking, campañas retail media con share-of-voice y portal de anunciantes.
- **Sync:** `_resolve_sync_payload` (`ws.py:2281+`) construye `player:sync` con URLs firmadas MinIO (TTL 86400 s), `checksum_sha256`, renditions, prefetch look-ahead, sync LAN, multi-zona/audio. Hay "download gate" anti-stream: el player retiene el nuevo sync hasta tener los vídeos en caché local (`player-linux/src/main.js:1720-1735`), con fallback a streaming si no está verificado.
- **Offline-first implementado:** `content_store.js` en Linux/Windows/RPi (536 líneas, idéntico o casi; test anti-divergencia) y `ContentStore.kt` en Android (588 líneas): descarga en `.part` → verificación sha256 (cuando hay checksum del original; renditions best-effort) → rename atómico; índice `index.json`; pin de playlist actual y prefetch por prioridad; evicción por watermarks de disco 85%/70% + **suelo absoluto de 512 MB libres** para no matar el SO (incidente real en stick Android de 4 GB, comentado en `content_store.js:60-70`); QoS de ancho de banda y ventanas horarias; `signflow://` protocolo custom servido desde Electron; Chromium cache purgado al borrar medio. ChromeOS usa Service Worker + Cache API/IndexedDB (`frontend/public/player-chromeos/sw.js`, `signflow.js:147+`). BrightSign tiene caché nativa SD + `roHttpServer` local 127.0.0.1:8888 (`player-brightsign/autorun.brs:1-120`).
- **LAN sync / video walls:** UDP 7778/7779 (`sync_lan.js`, `vod_lan.js`, `LanSyncController.kt`), modo líder/esclavo con barrera de preparación; video walls y control de pantalla RS232/IP/HDMI-CEC (`display_control.js`, `display_power.ps1`).
- **Shopify:** **no existe**. `grep -ri shopify` en todo el repo da 0 resultados. Hay feed RSS/Atom y microservicio `feed-proxy` (CoinGecko, Open-Meteo, Stooq, conectores sociales con `needs_credentials`), pero nada de Shopify ni SambaPOS. Tampoco hay orquestación de kiosco SambaPOS.

---

## 6. Players soportados y madurez

| Superficie | Tecnología / estado | Evidencia y madurez |
|---|---|---|
| Linux x86 | Electron 42, X11+openbox/lightdm, opción mpv con VA-API (requiere renderer ≥2.0.39 para bake, `services/renditions.py:56,78`), kiosco, sync LAN, local control, content store, OTA código+motor | `player-linux/src/*` 8.688 LOC; README con decisiones X11/UFW/NTP/VA-API; instalador `install.sh`; probablemente el más maduro junto con RPi |
| Windows 11 | Electron 42, kiosco, PowerShell para capacidades/energía/NTP, content store/sync LAN/OTA motor | `player-windows/src/*` 8.057 LOC; `install.ps1`; limitación: no hay servicio Windows; docs de producto advierten Session 0/1 y RDP Wrapper; validado en VM Win11 25H2 por su autor (README) |
| Raspberry Pi | Electron, Wayland+cage, imagen SD, wizard, tests unitarios compartidos | `player-rpi/src/*` 7.982 LOC + 18-20 tests Node; `installer/image-rpi`; validado en RPi |
| Android | Kotlin nativo, ExoPlayer, minSdk 28/target 34, Device Owner kiosk, PopSigner, OTA APK silenciosa | 8.215 LOC Kotlin; `MainActivity.kt` 1.639 líneas; `OtaUpdater.kt` 372; `ContentStore.kt` 588; Android 34; APK firmada en CI; probado en hardware MINIX/Oppo según comentarios |
| ChromeOS PWA | Web player 2.0.x servido estáticamente, Service Worker offline, versiones pingadas por servidor; extension Chrome | `frontend/public/player-chromeos` (~6.7k JS), `player-extension` (6.3k); sin lint BrightScript y validación hardware limitada; extension fuera de alcance installer |
| BrightSign | BrightScript `autorun.brs` 2.261 líneas: caché SD, HTTP local, DWS screenshot, watchdog memoria vía LDWS, HDMI-in, CEC, firmware OTA | Muy amplio pero el propio `installer/README.md` dice que el canal SD **nunca fue validado online en hardware**; `README.md` admite que no se puede lintear fuera del dispositivo |
| Web player | Player en navegador | Existe para demo/embebido; sin acciones OS |

**Riesgos de madurez:** código de player privilegiado (captura de pantalla, reboot, HDMI, RS232) con superficie grande y mucha lógica de negocio en JS/Kotlin/BrightScript duplicada por plataforma (aunque con tests anti-divergencia). Los comentarios convierten bugs reales de producción en regresiones resueltas; buen indicio, pero también fragilidad histórica de hardware/OS.

---

## 7. OTA, rollback y firma

- **Ninguna actualización automática sin aprobación admin** (`updates.py:1-4`), coherente con el requisito del producto.
- Catálogo `CmsPlayerUpdateVersion` con tracks `player` (código), `server`, `engine` (Electron), `firmware` (BrightSign), `platforms` linux/rpi/windows/android/chromeos/brightsign, channels `stable/beta/lts` (no hay canary por porcentaje), `sha256_checksum`, `min_firmware_version` (BrightSign), `download_url` relativo o subido a MinIO.
- `services/ota.py`: `create_deployment` con targets resueltos, guarda de plataforma (incidente 2026-07-06: un bundle Windows se instaló en Linux), rechazo de duplicado en vuelo, `strategy` immediate/gradual/scheduled (`strategy_params`: `wave_size`, `wave_delay_min`, `at`, `stop_on_failure`), targets con `previous_version`, estados terminales idempotentes, `ota_worker.py` con rollup y timeout de 30 min solo para targets que iniciaron download/install; pause/resume/cancel (`updates.py:636-721`). **No hay endpoint explícito de rollback**: `previous_version` queda como base para redeploy, y el rollback real automático vive en el player/motor.
- **Motor Electron:** `player-linux/src/engine_update.js` + `engine_guard.js` (idénticos en los 3 Electron): descarga con Range a `.part`, verifica sha256, extrae `dist.next`, guarda con fsync, `engine_guard.js` lanzado por node del sistema cambia `dist→dist.prev`, prueba 5 min con reloj monotónico, exige `engine-ok` 60 s tras cargar renderer; si no, revierte; `boot-check` repara cortes de luz y tras 3 arranques sin confirmación vuelve atrás. Diseño excelente. El servidor descarga Electrón desde GitHub con lista blanca de hosts (`ssrf.url_is_safe`) y valida `SHASUMS256.txt` (`services/engine_import.py`), reempaqueta `.tar.gz` determinista.
- **Android:** `OtaUpdater.kt`: descarga con reanudación, sha256, ventana de descarga/instalación, `PackageInstaller` silencioso con Device Owner (instalación Android verifica firma del APK), confirmación de usuario si no es Device Owner, antibucle 2 intentos/versión, reboot por AlarmManager. **Sin firma de paquete propia** aparte de la firma APK y SHA-256.
- **BrightSign/ChromeOS:** pinned renderer version y `min_firmware_version`; firmware BrightSign se sube/empuja desde `services/firmware.py`, espera a que el BOS reportado alcance el mínimo antes de servir el renderer (`ota.py:178-225`, "canal único"). `served_versions.py` fija la versión de renderer servida.
- **Criptografía:** aquí hay **integridad (SHA-256), no autenticidad**: ningún bundle/APK/firmware/engine se firma con clave del servidor ni se verifica con clave pública en el dispositivo. Un compromiso del backend/BD (o admin comprometido) permite distribuir código arbitrario a todos los players. Tampoco hay anti-downgrade explícito (más allá de comparación semver y reglas de catálogo) ni verificación de firma en `engine_update.js`. Las únicas firmas Ed25519 del proyecto son para Proof-of-Play.

---

## 8. Seguridad (auth, API, webhooks, hardening)

**Controles sólidos observados:**
- Login con bcrypt, hash dummy anti-enumeración por timing, rate-limit 10 fallos/300 s por IP+email con Redis (`auth.py:55-115`), blacklist de refresh tokens, revocación de sesiones (`services/session_revocation.py`).
- 2FA TOTP obligatorio para `CMS_ORG_ADMIN`/`CMS_SUPER_ADMIN` con jeton de enrolamiento acotado solo a `/auth/totp/setup|verify`, anti-replay de códigos TOTP en Redis, backup codes consumidos de un uso (`auth.py` login).
- RBAC con permisos, org-admin/super-admin/server-operator; `DemoGuardMiddleware` para cuentas demo; rate-limit global Redis por IP (600/min, fail-open — como todo rate-limit en Redis, si cae Redis no limita).
- Secretos: `CMS_JWT_SECRET` fail-fast si es default (validado en config/arranque según documentación del código; `config.py:99` default `"changeme"`), `CMS_VAULT_KEY` cifrado Fernet para credenciales IA/TOTP (capa `core/crypto.py`), API keys hasheadas SHA-256.
- SSRF: servicio `core/ssrf.py` (`url_is_safe`, validación de esquemas, IPs privadas, listas de hosts para GitHub/Electron y fetch de bundles).
- Webhooks firmados con HMAC-SHA256 sobre `timestamp + cuerpo` (`services/webhook_signature.py`), cabeceras `X-SignFlow-*`, tolerancia de timestamp anti-replay; auditoría append-only (`0121_audit_log_append_only.py`).
- Provisioning con claves por scope/expiración; PIN con lockout para acciones masivas destructivas.
- Players: `contextIsolation: true`, `nodeIntegration: false` en Electron (p. ej. `player-windows/src/main.js:746-747`), protocolo custom local acotado, local control server solo en IP privadas/loopback con token QR y sesión HMAC de 4 h regenerada por boot (`player-linux/src/local_control_server.js:11-12, 66, 149-174`).

**Riesgos y deuda a resolver antes de producción:**
- JWT de administración en `localStorage` (`frontend/src/lib/api.ts:12-84`) — expuesto a XSS; no hay cookies httpOnly/SameSite ni CSP en `deploy/caddy/Caddyfile.example` (solo HSTS, X-Frame-Options, nosniff, Referrer-Policy; `frontend/next.config` no define headers). La API key de player en query string `?token=` del WS (`ws.py:3075`) puede quedar en logs de proxy.
- `CMS_DOCS_ENABLED` por defecto `True` (`config.py:130`); `/api/docs` y `/api/openapi.json` expuestos si no se cambia en prod.
- Sin firma de comandos ni bundles OTA (ver §§4 y 7); sin anti-replay/idempotencia de comandos; sin cola persistente.
- `allow_insecure_tls` en players desactiva `rejectUnauthorized` (p. ej. `engine_update.js:150`, `main.js:1217`); `--insecure` en CLI installer; WinRM con validación de certificado ignorada (`installer/.../windows.py:68`). Puede ser aceptable en LAN de taller, pero es un riesgo de downgrade si se deja accesible.
- Instalación por defecto sirve HTTP en :8080 (`install-ubuntu.sh`, README).
- Proof-of-Play: clave pública del player es TOFU en el primer lote (`endpoints/pop.py:125-159`); un primer lote malicioso fija la clave; el mensaje firmado no incluye nonce (replay de una prueba firmada posible si no hay control de duplicados por cadena/cadena hash; la cadena `chain_hash` está en servidor). La seed Ed25519 en Android se guarda en texto claro en `filesDir` (`PopSigner.kt`), no en Android Keystore.
- Ws/API: `get_db_worker` (BYPASSRLS) en auth/organizaciones depende de filtros manuales.
- No hay escaneo de dependencias ni SAST en CI visible (solo tests/build); `constraints.txt` mitiga versiones.

---

## 9. Extensibilidad, APIs, webhooks y features adyacentes

- **API:** ~473 rutas FastAPI en `/api/v1` (OpenAPI/Swagger con flag), docs `docs/API_INTEGRATION.md`, claves de API por scope (`sfp_`, `sfk_`, `sfr_`, `sfi_`) con hash y revocación.
- **Webhooks:** canales de notificación con HMAC (`webhook_signature.py`, `services/notifications.py`), email SMTP, push FCM, Telegram (bot/assistant).
- **Feeds:** RSS/Atom con moderación y displays; microservicio `feed-proxy` con conectores cripto (CoinGecko), meteorología (Open-Meteo), bolsa (Stooq) y sociales (requieren credenciales OAuth; degradación limpia). Sin Shopify.
- **Otros módulos:** retail media (campañas, inventario, share-of-voice, exclusión competitiva, aprobaciones, portal de anunciantes, informes PDF), audio in-store con baskets/ducking, gobernanza jerárquica con presupuestos, generación de promos, asistente IA BYOK con LiteLLM y spend caps, búsqueda, etiquetas, VOD, video walls, local control LAN.
- **No hay sistema de plugins/extensión de servidor**, ni SDK público, ni catálogo formal de eventos webhook versionado; la IA añade superficie (prompt injection, claves, coste) y lastre (LiteLLM/orjson/Ollama opcional) que el MVP no necesita.

---

## 10. Licencia y riesgos de mantenimiento

- **AGPL-3.0-or-later** (`LICENSE`, `pyproject.toml`, cada `package.json`). Si se modifica y se ofrece como servicio de red a clientes/usuarios, hay que ofrecer el código fuente correspondiente de la versión desplegada (AGPL §13). Un fork propietario cerrado o SaaS sin publicar cambios es incompatible; conviene revisión legal y, si se usa, mantener repo público con avisos (`THIRD_PARTY_NOTICES.md` ya existe y es detallado: MIT noble-ed25519, OFL fuentes, LGPL psycopg2/ldap3, MPL certifi; aviso explícito de no importar `litellm.proxy.enterprise`).
- **Mantenimiento:** proyecto muy joven (release v1.1.0 2026-11-14; 40 stars / 8 forks; último push 2026-11-15 según `docs/UPSTREAM_SPIKE.md`), aparentemente de un solo autor (Ed Kahall), comentarios/docs mayoritariamente en francés, sin historial git largo (clon shallow de 1 commit). El volumen (131 migraciones, ~230k LOC, 1.687 tests) y las fechas de comentarios (jun–nov 2026) indican desarrollo muy rápido y fixes de auditoría/incidentes continuos: no hay garantía de estabilidad de API/migraciones ni de soporte upstream. CI activa es un punto a favor.
- **Coste de fork:** mantener 131 migraciones + ~473 endpoints + 6 players + frontend multi-idioma, con AGPL y sin comunidad grande, es caro para un equipo pequeño; más aún si se desea podar features (IA, retail media, campañas) porque el acoplamiento es alto.

---

## 11. Veredicto: reutilizar / adaptar / construir

| Bloque | Decisión recomendada | Fundamento |
|---|---|---|
| Patrón RLS multi-tenant (`signflow_app` + `SET LOCAL app.current_org_id` + rol worker BYPASSRLS + fail-fast) | **Reutilizar como patrón** (o copiar migraciones si fork AGPL) | Probado y documentado; ahorra meses de errores sutiles |
| RBAC + gobernanza jerárquica + approvals + audit append-only | **Reutilizar/adaptar** si se fork; para MVP basta RBAC org/site/device; gobernanza es extra | Complejo pero bien resuelto; `org→site→group→player` encaja salvo "proyecto" |
| Content store offline + download gate + watermarks + LAN sync | **Reutilizar como referencia/donante** (código JS/Kotlin probado con tests e incidentes reales) | Calidad alta, portable a players propios |
| OTA motor Electron (`engine_update.js`/`engine_guard.js`) y Android OtaUpdater | **Reutilizar como referencia**; añadir **firma de bundles** y anti-downgrade | Rollback automático y fsync bien diseñados; falta autenticidad criptográfica |
| Proof-of-Play Ed25519/Merkle + particiones/archivado | **Reutilizar patrón** si se requiere PoP/Audiencia; endurecer (Keystore, TOFU controlado, nonce) | Diferenciador poco común y bien pensado |
| Webhook HMAC, SSRF guard, PIN guard, rate-limit login, 2FA | **Reutilizar patrones** | Sólidos y documentados |
| Frontend Next.js multi-idioma + portal + plantillas + editor | **Adaptar** si se fork; pesado (50k LOC, 49 páginas) para MVP | UI madura pero acoplada a features fuera de alcance |
| Player Electron/Android/BrightSign/ChromeOS | **Adaptar/envolver** o construir sobre uno (Electron Linux/Windows + Android) | Funcional pero sin agente OS separado; BrightSign/ChromeOS convalidación hardware dudosa |
| **Agente OS independiente** (servicio Windows/systemd, allowlist, cola persistente, comandos firmados Ed25519, idempotencia/TTL/ack, telemetría, auto-update firmado) | **Construir** | No existe en Vitrail |
| **Comandos persistentes/firmados + orquestación** | **Construir** (sustituir Redis pub/sub efímero) | Requisito explícito de `SUMMARY_FOR_DEV.md §7` y `OS_AGENT_ARCHITECTURE.md §4` |
| **Conectores SambaPOS y Shopify** | **Construir** | Ausentes (0 código) |
| **Perfiles de optimización (dry-run/aplicar/verificar/rollback)** | **Construir** | Ausentes; solo hay watchdog memoria del player |
| **Acceso remoto Tailscale/RustDesk/SSH/RDP JIT** | **Construir/integrar aparte** (fuera del demo inicial) | No existe en Vitrail; el producto lo pide como canal separado |
| Kiosco/player + provisioning CLI + backup/installer | **Reutilizar patrones** | Buenos, con reservas de validación hardware y HTTP por defecto |
| Licencia | Decidir antes de escribir código: **AGPL** (fork abierto o solo referencia/patrones) vs stack propio | Copiar código AGPL obliga a licencia compatible |

**Recomendación concreta:** tratar Vitrail como **referencia de ingeniería y fuente de patrones/donantes acotados**, no como cimiento. Si el negocio acepta AGPL y el equipo quiere acelerar contenido/player, hacer fork en repo propio con trazabilidad, podando features no necesarias y añadiendo agente/OTA firmado/conectores; si no se acepta AGPL o se quiere superficie pequeña, construir el backend/agente con inspiración en RLS, content store, OTA y PoP.

---

## 12. Esfuerzo demo 1 semana y MVP

**Demo funcional (< 7 días, 1 dev senior; supuestos: se acepta AGPL solo para demo local, 2–3 pantallas: 1 Linux/Lubuntu + 1–2 Windows):**
- Día 1: levantar Vitrail con `docker compose`/`demo-start.sh`, admin/org/2FA, media/playlist/schedule, enrolar 2 players (Electron Linux/Windows) con token `sfp_` y ver sync/offline/fallback. Verificar que el demo de contenido funciona (~0,5–1 día; stack pesado puede pedir troubleshooting).
- Días 2–4: agente mínimo propio (Go o Python/C#) como servicio: registro con token de org/device, heartbeat + telemetría básica, WebSocket/polling autenticado, allowlist de 3 comandos (`refresh_content`, `reboot`, `screenshot`), idempotencia por `command_id`, resultado, servicio systemd/Windows, instalador/script. Reutilizar contratos/ideas de Vitrail, no su pub/sub. (~3 días con pruebas reales).
- Día 5: integrar en la UI/API (player/estado/último comando) y fallback offline del player (reutilizar content store de Vitrail o un player web con caché). Probar caída de red/servidor, reinicio, comando duplicado, demonio.
- Día 6: guion, evidencias, documento de decisiones/licencias (`THIRD_PARTY_NOTICES`), matriz reutilizado/adaptado/construido.
- Riesgo de plazo: **alto** si se intenta agente + UI integrada con Vitrail completo; **medio** si el demo muestra Vitrail para contenido y un agente mínimo con su propio panel/CLI. Con 2 devs, ~3–4 días reales de trabajo.
- Fuera de la semana (como marca `ONE_WEEK_DEMO_PLAN.md`): OTA A/B firmado completo, optimización, SambaPOS/Shopify, multi-tenant enterprise, anti-replay cripto completo, acceso remoto.

**MVP (estimación con Vitrail como referencia/fork parcial):**
1. Agente OS robusto (servicio Windows/systemd, protocolo de comandos firmados Ed25519 + outbox persistente + idempotencia/TTL/ack/resultados, telemetría, update firmado con rollback, allowlist y RBAC): 3–4 semanas.
2. Backend/tenant: si se fork Vitrail, podar/adaptar y añadir "proyecto" + modelo de comandos/agente + OTA firmado: 2–3 semanas; si se construye desde cero: 4–6 semanas.
3. Player/kiosco offline (1–2 plataformas prioritarias: Windows + Linux; Android opcional): 2–3 semanas adaptando content store/DownloadGate; 4–5 si se construye.
4. Conectores SambaPOS (despliegue/config/estado/diagnóstico/rollback kiosco) y Shopify (catálogo→perfiles con overrides/conflictos): 2–3 semanas.
5. Perfiles de optimización curados con dry-run/impacto/aprobación/verificación/rollback: 3–4 semanas.
6. Hardening (CSP/cookies httpOnly, secretos, rate-limit, auditoría, backups/restore probados, cumplimiento AGPL, observabilidad básica) y piloto controlado: 2–3 semanas.
- Con solapamiento paralelo: **~8–12 semanas con 2 devs** (6–8 con 3), **12–16 semanas con 1 dev o build propio**. El plazo depende críticamente de aceptar o no el fork AGPL y de reutilizar los players.

---

## 13. Riesgos principales y mitigaciones

1. **AGPL-3.0-or-later:** obligación de publicar fuente modificada a usuarios de red; riesgo legal/comercial si se integra en producto propietario. → Decisión legal temprana; usar solo patrones si no se acepta; si fork, repo público, avisos y separación limpia.
2. **Ausencia del agente OS y de comandos persistentes/firmados:** es el corazón del producto (`SUMMARY_FOR_DEV.md`). → Construir agente y protocolo owned; no extender el pub/sub de Vitrail.
3. **Sin firma criptográfica de OTA/bundles:** cadena de suministro confía solo en TLS+sha256 del servidor. → Firmar bundles (Ed25519 offline) y verificar en agente/player; anti-downgrade; custodia de claves.
4. **Mantenimiento upstream y complejidad:** un autor, 131 migraciones, 6 players, 49 páginas, features no deseadas (IA/retail media); riesgo de quedar atado a un fork difícil de actualizar. → Si se fork: congelar alcance, podar módulos, CI propio; si no, stack propio.
5. **Deuda de seguridad web:** JWT en `localStorage`, sin CSP/cabeceras en Next/Caddy, docs API por defecto, `allow_insecure_tls`/WinRM cert ignore, HTTP :8080 por defecto. → Endurecer antes de exponer a Internet; TLS obligatorio; cookies httpOnly o CSP estricta; desactivar docs.
6. **Validación hardware incompleta** (BrightSign nunca online, WinRM verificado en VM, ChromeOS fuera de installer) y divergencia de players. → Limitar MVP a Windows 11 + Linux (Lubuntu/Electron o Chromium kiosk) validados en hardware real; no prometer BrightSign/ChromeOS.
7. **PoP TOFU/Keystore débil** si se usa como prueba contractual. → Registro de clave autenticado por admin, Keystore/TPM, nonce, control de duplicados.
8. **Operación pesada** (Postgres+pgvector, Redis, MinIO, 4+ Celery, Electron, Playwright/ffmpeg): coste de servidor y mantenimiento. → Para MVP evaluar podar workers/servicios no usados o stack más simple; backups/restore probados.
9. **WhatsApp/SambaPOS/Shopify y multi-salida** no están resueltos por Vitrail; presupuestar tiempo propio y no asumir que el player actual cubre Session 0/1, multi-monitor o control de escritorio completo.

---

*Documento generado en `/tmp/opencode/spike-vitrail.md` sin modificar ningún archivo de `references/vitrail`.*
