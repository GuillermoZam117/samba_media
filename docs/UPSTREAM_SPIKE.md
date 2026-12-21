# Spike upstream: qué podemos tomar de Tilecast/ScreenTinker/Vitrail/etc.

Método:
- Sesión inicial: sin shell/git; se revisaron README públicos de Tilecast y ScreenTinker con
  `webfetch`. La carpeta `references/` y `.gitignore` quedaron creadas para clonar/analizar
  después.
- Actualización 2026-12-19: se verificaron los repos con GitHub API (`gh search`/`gh api`) y se
  clonaron los 3 prioritarios en `references/` (ignorado) en modo shallow y con tag concreto.
  Ver sección "Clonado local y provenance".
- Actualización 2026-12-20: se clonaron y analizaron **TomorrowOS** (central + SDK + Runtime) y
  **balena-supervisor** (`v20.1.2`) como upstreams de device layer/agente; informes en
  [`spikes/tomorrowos.md`](./spikes/tomorrowos.md) y
  [`spikes/balena-supervisor.md`](./spikes/balena-supervisor.md). No se clonaron
  `TomorrowOS_Windows` ni `TomorrowOS_Tizen` (sin archivo `LICENSE`).

## Repos verificados (estado 2026-12-19/20)

| Proyecto | URL | Licencia | Stack principal | Stars/forks | Última actividad | Tamaño repo | Estado local |
|---|---|---|---|---|---|---|---|
| **ScreenTinker** | https://github.com/screentinker/screentinker | MIT | Node/Express/SQLite + frontend React/TS; players web/Android/Tizen/webOS/Vega/Roku/BrightSign/Windows | 325 / 95 | push 2026-12-18; release v3.4.0 (2026-12-15) | ~86 MB | Clonado `references/screentinker` @ `v3.4.0` (`21dc34c7`) |
| **Tilecast** | https://github.com/gbyo/tilecast | AGPL-3.0 core (SDK/contracts Apache-2.0 según `LICENSING.md`) | Monorepo: server Go + Studio React/TS + players Android/Linux/Windows/macOS/web + crates Rust + plugins | 19 / 6 | push 2026-12-19; release v1.6.0 (2026-12-06) | ~134 MB | Clonado `references/tilecast` @ `v1.6.0` (`9b4d7298`) |
| **Vitrail** | https://github.com/edkahall/vitrail | AGPL-3.0-or-later | FastAPI (Python 3.12) + PostgreSQL 16 (+pgvector) + Redis/Celery + Next.js 15 + MinIO; players Linux/Windows/RPi/Android/ChromeOS/BrightSign | 40 / 8 | push 2026-11-15; release v1.1.0 (2026-11-14) | ~13 MB | Clonado `references/vitrail` @ `v1.1.0` (`bf448246`) |
| **TomorrowOS** | https://github.com/TomorrowOS/TomorrowOS | Apache-2.0 | Repo central/docs; subrepos `TomorrowOS_SDK` (Node/TS), `TomorrowOS-Runtime` (JS shell), `TomorrowOS_Windows`/`TomorrowOS_Tizen` (sin LICENSE) | 4 / 0 | push 2026-11-17 (central); SDK 2026-12-11; Runtime 2026-12-03; sin releases | ~3,2 MB (los 3 clones) | Clonado `references/tomorrowos`, `tomorrowos-sdk`, `tomorrowos-runtime` |
| **balena-supervisor** | https://github.com/balena-os/balena-supervisor | Apache-2.0 (`LICENSE.md`; GitHub API marca NOASSERTION) | Node/TS; agente on-device para balenaOS/balenaEngine (OCI), SQLite/Knex, Express | 157 / 74 | push 2026-12-18; tag `v20.1.2` (2026-12-10) | ~7,1 MB clon | Clonado `references/balena-supervisor` @ `v20.1.2` (`840b4ddd`) |
| **AISignX** | https://github.com/linuxr123/aisignx | AGPL-3.0 (archivo LICENSE; API marca NOASSERTION) | Python web admin + Electron + Android | 0 / 0 | push 2026-12-12; v3.0.0b1 prerelease | ~5 MB | No clonado |
| **Castmill** | https://github.com/castmill/castmill | AGPL-3.0 | Frontend/player TS + server Elixir; packages dashboard/player/device/cache/server | 15 / 2 | push 2026-12-19; release v1.54.0 (2026-12-16) | ~28 MB | No clonado |
| **MeshCentral** | https://github.com/Ylianst/MeshCentral | Apache-2.0 | Node/JS remote monitoring & management; agente MeshAgent (C) | 7935 / 1158 | push 2026-12-19; release 1.3.2 | ~1.6 GB repo | No clonado (grande; no es CMS) |
| **DisplayGrid** | https://github.com/JoeMighty/DisplayGrid | HL3-LAW-MIL-SV source-available (no OSI) | Next.js/TS + WebSockets | 3 / 2 | push 2026-07-09; release v1.0.27 | ~1 MB | No clonado (licencia restrictiva) |

Notas:
- Stars/size/activity son snapshot de GitHub API al 2026-12-19/20; revalidar antes de decidir fork.
- `size_kb` de la API es el tamaño del repo en KB (aprox.); el clon local ocupa más por working tree.
- Repos adicionales del ecosistema Tilecast/TomorrowOS a mirar si se profundiza:
  - `gbyo/tilecast-tuf` (Python; OTA/TUF, posible referencia para actualización firmada).
  - `TomorrowOS/TomorrowOS_SDK` (TS SDK/CLI, Apache-2.0) y `TomorrowOS/TomorrowOS-Runtime`
    (Apache-2.0): **ya clonados y analizados** (ver `spikes/tomorrowos.md`).
  - `TomorrowOS/TomorrowOS_Windows` y `TomorrowOS/TomorrowOS_Tizen`: **no clonados** porque no
    incluyen archivo `LICENSE`; sin licencia no se reutilizan.
- Alternativas de referencia no listadas originalmente (no verificadas a fondo todavía):
  Xibo CMS/players, Anthias (ex-Screenly), Concerto. Evaluar solo si Tilecast/ScreenTinker/Vitrail
  no cubren alguna necesidad.

## Clonado local y provenance (`references/` ignorado)

Regla: clones shallow con tag concreto; no subir `references/`; no mezclar cambios propios sin
trazabilidad. Si se decide fork, sacarlo a repo propio y documentar licencia.

| Repo local | URL | Tag | Commit | Fecha commit |
|---|---|---|---|---|
| `references/screentinker` | https://github.com/screentinker/screentinker | `v3.4.0` | `21dc34c7b1742c447614a0e0646fcc9245f204e3` | 2026-12-14 |
| `references/tilecast` | https://github.com/gbyo/tilecast | `v1.6.0` | `9b4d72986844f4e918ceacabd9619ad29f95a4c3` | 2026-12-05 |
| `references/vitrail` | https://github.com/edkahall/vitrail | `v1.1.0` | `bf448246e91ac8c6b77688d3da4b61d3ac370f08` | 2026-11-14 |
| `references/tomorrowos` | https://github.com/TomorrowOS/TomorrowOS | sin tag | `63f722236248b5cc9daa6f7d5fd75dcedf2c228a` | 2026-11-17 |
| `references/tomorrowos-sdk` | https://github.com/TomorrowOS/TomorrowOS_SDK | sin tag | `f2bedf8a184d6181f2bdbc45ee9b6f8be96dd645` | 2026-12-12 |
| `references/tomorrowos-runtime` | https://github.com/TomorrowOS/TomorrowOS-Runtime | sin tag | `247aa62596b875e7538567e30355e647a5e01012` | 2026-12-03 |
| `references/balena-supervisor` | https://github.com/balena-os/balena-supervisor | `v20.1.2` | `840b4ddd5f33eafdef7b25019d4e65899224a958` | 2026-12-10 |

Comandos usados (reproducibles):

```sh
git clone --depth 1 --branch v3.4.0 https://github.com/screentinker/screentinker.git references/screentinker
git clone --depth 1 --branch v1.6.0 https://github.com/gbyo/tilecast.git references/tilecast
git clone --depth 1 --branch v1.1.0 https://github.com/edkahall/vitrail.git references/vitrail
git clone --depth 1 https://github.com/TomorrowOS/TomorrowOS.git references/tomorrowos
git clone --depth 1 https://github.com/TomorrowOS/TomorrowOS_SDK.git references/tomorrowos-sdk
git clone --depth 1 https://github.com/TomorrowOS/TomorrowOS-Runtime.git references/tomorrowos-runtime
git clone --depth 1 --branch v20.1.2 https://github.com/balena-os/balena-supervisor.git references/balena-supervisor
```

## Prioridad de estudio recomendada

1. **ScreenTinker (MIT) — candidato principal como base/referencia directa.**
   - Por qué: licencia permisiva, mayor comunidad (325 stars, 95 forks), multi-tenant real
     (`organizations -> workspaces -> devices/content/playlists`), API OpenAPI 3.1, players
     web/Android/Tizen/webOS/Roku/Windows, OTA, proof-of-play, triggers, offline/caché,
     export/import, storage S3/Azure. Mantenimiento activo (v3.4.0).
   - Dónde mirar: `ARCHITECTURE.md`, `server/` (Express + SQLite; `server/db/schema.sql`,
     `server/routes`, `server/services`), `docs/openapi.yaml`, `frontend/`, `player/`, `android/`,
     `native/`, `docs/` (offline, layouts, triggers, telemetry, etc.).
   - A validar: calidad/madurez single-developer, rendimiento SQLite vs PostgreSQL, Windows
     player real, multi-tenant enterprise, seguridad, acoplamiento al stack Node.

2. **Tilecast (AGPL-3.0) — referencia fuerte de arquitectura/players/UI y posible base si AGPL es aceptable.**
   - Por qué: monorepo completo con server Go, Studio React/TS, players por plataforma
     (Android/Linux/Windows/macOS/web), runtime compartido, plugins, data sources, widgets,
     fleet/health/commands, API/webhooks, métricas Prometheus, demo Docker (`make demo`,
     `http://localhost:18080`). Activo (push 2026-12-19).
   - Dónde mirar: `docs/architecture.md`, `LICENSING.md`, `apps/server` (Go), `apps/dashboard`,
     `apps/player-windows`, `apps/player-linux`, `apps/player-android`, `packages/`,
     `crates/` (`player-core`, `player-cas`, `player-state`, `player-release`, `webview-host`),
     `docs/tilecast-windows.md`, `docs/player-core.md`, `docs/reliability-and-power.md`,
     `docs/tilecast-managed-updates.md`.
   - A validar: multi-tenant real (docs dicen una instalación = una organización), Windows
     production/qualification, OTA A/B/cripto, licencia AGPL para fork/uso comercial, tamaño y
     complejidad del monorepo (Go + TS + Rust + Android).

3. **Vitrail (AGPL-3.0) — referencia de multi-tenant/RLS, OTA A/B y proof-of-play.**
   - Por qué: stack Python/FastAPI + PostgreSQL con RLS, RBAC jerárquico, OTA de player y motor
     Electron (canary, rollback automático, olas), OS updates controlados, proof-of-play firmado
     Ed25519 + Merkle trees, players Windows/Linux/RPi/Android/ChromeOS/BrightSign, i18n (ES
     incluido). Proyecto nuevo (creado 2026-11-08, v1.1.0) pero denso y bien documentado.
   - Dónde mirar: `backend/app` (`api`, `core`, `models`, `services`, `workers`), `docs/guide-gouvernance.md`,
     `docs/guide-infrastructure.md`, `docs/SPIKE_offline_first_local_content_store.md`,
     `docs/SPIKE_playlist_publish_staging.md`, `docs/SPIKE_url_display_screenshot.md`,
     `docs/SPIKE_scheduling_targeting_core.md`, `player-windows/`, `player-linux/`, `player-rpi/`.
   - A validar: madurez (proyecto de semanas), foco retail media/audio, complejidad del stack
     (Postgres+pgvector, Redis, Celery, MinIO, Next.js), AGPL.

4. **TomorrowOS (Apache-2.0) — device layer/player, solo patrones (analizado 2026-12-19/20).**
   - El Runtime **no es un player standalone**: exige un host nativo `TomorrowOSHost` (Windows 11
     Pro/Tizen) que no está en el repo; abrir `index.html` no arranca nada.
   - El SDK es Node/TS de un solo tenant, sin auth/multi-tenancy, con pairing determinístico
     permanente, tokens en claro y comandos efímeros sin firma. **No integrar como dependencia.**
   - Sí aporta: forma de manifiesto, `active`/`previous` + rollback, mapa de capabilities, forma de
     policy/schedules, nonce + `MessageChannel` para apps embebidas y guard de path traversal.
   - Informe: [`spikes/tomorrowos.md`](./spikes/tomorrowos.md). Veredicto: **patterns only**.

5. **balena-supervisor (Apache-2.0) — referencia principal del agente on-device (analizado 2026-12-20).**
   - Agente Node/TS para balenaOS/contenedores OCI; no reutilizable en nuestro stack, pero su
     diseño de **target state + reconcile + update locks + healthcheck + API local** es excelente.
   - Sí aporta: poll con ETag/304, jitter/backoff, apply serializado/cancelable, locks con `423`,
     reporte por diff, cache de estado, breadcrumb de reboot, migraciones idempotentes.
   - No aporta: self-update (lo gestiona el host OS), rollback de agente, soporte Windows/Linux
     de escritorio, control de player/contenido.
   - Informe: [`spikes/balena-supervisor.md`](./spikes/balena-supervisor.md). Veredicto: **patterns only**.

6. **MeshCentral (Apache-2.0) — solo capa remota/gestión, no base del CMS.**
   - Útil como referencia de agente Windows/Linux, remote desktop/terminal/archivos y grupos.
   - No clonar completo por tamaño (~1.6 GB) salvo necesidad concreta; explorar por API GitHub o
     sparse checkout.
   - Recordar regla del proyecto: remoto solo por VPN/ZTNA/Tailscale, sin puertos públicos.

7. **Castmill (AGPL-3.0) — referencia secundaria de player HTML5/caché/offline y templates.**
   - Mirar `packages/player`, `packages/cache`, `packages/device`, `packages/server` si se
     necesita inspiración en reproducción ligera/offline. Proyecto más antiguo (2016) y con
     server Elixir, menos alineado al stack objetivo.

8. **AISignX y DisplayGrid — baja prioridad.**
   - AISignX: joven, 0 stars/forks, AGPL; solo si se busca otra referencia Python/Electron.
   - DisplayGrid: licencia HL3-LAW-MIL-SV restrictiva (no OSI); no usar como base/fork sin
     revisión legal. No clonar para producto.

## Tilecast

Fuente: README público del repo + verificación API/clone 2026-12-19.
Repo: https://github.com/gbyo/tilecast (`v1.6.0`, commit `9b4d7298`).

- Stack declarado: monorepo con servidor **Go**, **React/TypeScript Studio**, Android player,
  Linux players, Windows player, macOS player, shared Player Runtime, plugins y docs. Toolchain
  `mise.toml`.
- Despliegue: Docker Compose/Managed; servidor + Studio; PostgreSQL/etc. según docs.
- Features: playlists/multi-zone, widgets/data sources, grupos de pantallas, comandos remotos,
  health, preview, publicación/revisión, API/webhooks/tokens, métricas Prometheus, plugins,
  app iOS para Studio.
- Players: Android TV/Fire TV, Linux (Tilecast Edge), Windows 10/11 x64/ARM64, macOS; Electron
  Linux legacy retirado en 1.6; migrar a Edge.
- Licencia: AGPL-3.0 para server/studio/players/bundled features; SDKs/contracts Apache-2.0.
  Revisar `LICENSING.md`.
- Fit: muy bueno para CMS/player/fleet/UI; un org por instalación según docs (verificar
  multi-tenant real); Windows player existe, validar madurez/qualification; no parece cubrir
  SambaPOS/Shopify/optimización/remote access/OTA A/B criptográfico.
- Riesgos: AGPL, mantenimiento/fork, dependencias de stack, versión de Docker/PostgreSQL,
  validación de Windows y multi-tenant.

## ScreenTinker

Fuente: README público del repo + verificación API/clone 2026-12-19.
Repo: https://github.com/screentinker/screentinker (`v3.4.0`, commit `21dc34c7`).

- Stack: Node.js/Express/SQLite (`better-sqlite3`), frontend React/TypeScript, players web/
  Android/Tizen/webOS/Vega/Roku/BrightSign/Windows, ffmpeg opcional, Docker.
- Features: playlists/slides/multi-zone, device groups, comandos bulk, control remoto, OTA,
  proof-of-play, telemetría, SSO/OIDC, API REST/OpenAPI 3.1, workspaces multi-tenant, roles de
  6 niveles (platform_admin/org_owner/org_admin/workspace_admin/workspace_editor/workspace_viewer),
  almacenamiento S3/Azure/local, export/import, Node Mesh, triggers, kiosk, alerts, white-label,
  etc.
- Multi-tenancy: organizations -> workspaces -> devices/content/playlists; cada recurso con
  `workspace_id`; roles de 6 niveles. Auto-migración en boot y migración desde pre-multi-tenant.
- Licencia: MIT; single-developer, con contacto directo. Self-host con Node 22.14+, SQLite,
  ffmpeg opcional, Docker; primeros usuarios/setup code; JWT/bcrypt/rate limit/audits.
- Fit: muy completo para CMS/multi-tenant/player/fleet/UI; buena candidata a base o referencia.
  Validar: madurez/single-developer, Windows/Linux players, offline/OTA real, integración
  SambaPOS/Shopify, optimización, agente/version gating, acceso remoto existente.
- Riesgos: dependencia de Node/SQLite/Express, single-developer, licencia MIT favorable,
  funcionalidad extensa que puede no encajar 1:1.

## Vitrail

Fuente: README público del repo + verificación API/clone 2026-12-19.
Repo: https://github.com/edkahall/vitrail (`v1.1.0`, commit `bf448246`).

- Stack: FastAPI (Python 3.12), PostgreSQL 16 (+pgvector), Redis 7, Celery 5, Next.js 15, MinIO.
- Features: CMS multi-tenant con RLS, RBAC y delegación jerárquica; players Linux/Windows/
  Raspberry Pi/Android/ChromeOS (PWA + extensión)/BrightSign; OTA de player y motor Electron
  (canary, rollback automático, olas); OS updates controlados; comandos remotos; video walls;
  proof-of-play firmado Ed25519 + Merkle; audio in-store; retail media; analytics; i18n (ES).
- Licencia: AGPL-3.0-or-later.
- Fit: referencia muy rica para multi-tenant/RLS, OTA A/B y proof-of-play; proyecto nuevo
  (creado 2026-11-08), validar madurez y mantenimiento.
- Riesgos: AGPL, stack más pesado (Postgres+pgvector, Redis, Celery, MinIO), proyecto joven.

## Qué tomar / adaptar / construir

Tomar:
- UI/UX y patrones de Studio/player de Tilecast/ScreenTinker (según encaje visual).
- Modelo multi-tenant de ScreenTinker (org/workspace/roles) y RLS/RBAC de Vitrail como referencia.
- Fleet/health/commands/OTA/proof-of-play de Tilecast/ScreenTinker/Vitrail.
- Arquitectura de players por plataforma y cache/offline.
- Patrones de OTA canary/rollback/waves y proof-of-play Ed25519 de Vitrail.
- Infraestructura de device layer de TomorrowOS si se decide construir el CMS propio sobre SDK.

Adaptar:
- Perfiles por pantalla/dispositivo con herencia/overrides (puede no ser nativo).
- SambaPOS satellite (deploy/config/status/rollback; no duplicar menú/pagos).
- Shopify opcional y política offline para URL/storefront (no todo es paquete atómico).
- Agente mínimo/version gating/OTA A/B/anti-replay/cripto si el base no lo cubre.
- Optimización por perfil, Windows Session 0/1 + Chrome kiosk, remote access existente.

Construir de 0 (o adaptación fuerte):
- Núcleo de aprovisionamiento/version gating/OTA si el base no lo cubre.
- Integración SambaPOS/Shopify y reglas de negocio propias.
- Multi-tenant/RLS si el base no lo cumple.
- Cripto/anti-replay/OTA A/B si no está.
- Optimización y kiosco Windows/Linux específicos.

## Limitaciones

- Verificación 2026-12-19/20: metadatos vía GitHub API y clonado shallow de los 3 prioritarios +
  TomorrowOS (3 repos) + balena-supervisor. No se ejecutó build/demo ni tests de estos nuevos
  clones; no se hizo auditoría de código exhaustiva ni revisión legal.
- No se clonaron `TomorrowOS_Windows`/`TomorrowOS_Tizen` (sin `LICENSE`), AISignX, Castmill,
  MeshCentral ni DisplayGrid.
- Tilecast/ScreenTinker/Vitrail son proyectos activos pero jóvenes/equipo pequeño según README y
  actividad; evaluar soporte y riesgo. TomorrowOS es developer preview de un solo proveedor;
  balena-supervisor es maduro pero para otro dominio (contenedores/balenaOS).
- AGPL en Tilecast/Vitrail/AISignX/Castmill implica revisión legal antes de fork/uso comercial/network.
- El análisis debe completarse con build, tests y spike de 2–3 equipos.

## Siguiente paso

1. Hecho: clonar en `references/` (ignorado) con commit/tag y anotar provenance (ver arriba).
2. Hecho (2026-12-19): revisión de código de los 3 clones y demos locales aislados de ScreenTinker
   y Tilecast. Resultado consolidado en [`UPSTREAM_CODE_REVIEW.md`](./UPSTREAM_CODE_REVIEW.md) e
   informes detallados en [`spikes/`](./spikes/).
3. Hecho (2026-12-20): análisis de TomorrowOS y balena-supervisor; informes en
   [`spikes/tomorrowos.md`](./spikes/tomorrowos.md) y
   [`spikes/balena-supervisor.md`](./spikes/balena-supervisor.md).
4. Hecho (2026-12-20): integración de patrones de agente (target state, locks, rollback, API local)
   en `OS_AGENT_ARCHITECTURE.md`, `ALGORITHM.md`, `db/schema.postgres.sql` y `openapi/v1.yaml`.
5. Pendiente: spike con 2–3 equipos reales (UI/player, enrollment/pairing, comandos, offline/OTA).
6. Hecho (2026-12-19): comparativa Tilecast vs ScreenTinker vs Vitrail contra criterios del negocio
   (scorecard en `UPSTREAM_CODE_REVIEW.md` §3).
7. Hecho (propuesto): ADR-002 en [`ADR_002_UPSTREAM_BASE.md`](./ADR_002_UPSTREAM_BASE.md)
   (construir núcleo propio + patrones selectivos; no fork).
8. Hecho (2026-12-19): `WRAP_VS_BUILD.md` y `ONE_WEEK_DEMO_PLAN.md` actualizados con hallazgos.
