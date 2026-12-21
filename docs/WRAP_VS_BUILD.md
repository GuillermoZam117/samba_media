# ¿Reutilizar, envolver o construir de cero?

Objetivo: decidir con evidencia si conviene usar Tilecast (u otro proyecto) como base del
CMS/player/fleet, envolverlo por su API, o construir solo lo diferenciador. No es asesoría
legal; la licencia/AGPL requiere revisión con alguien cualificado.

## 1. Lectura rápida de Tilecast

- Código abierto AGPL-3.0 (core); SDK/integraciones seleccionadas Apache-2.0.
- Auto-hospedado, sin control plane comercial obligatorio; no por pantalla en el modelo
  publicado, pero hay costos de servidor, almacenamiento, ancho de banda, hardware y
  operación.
- Tiene Studio, players Android/Linux/Windows (Windows aún preview/qualificación), layouts,
  playlists, horarios, grupos, comandos remotos, health, API/webhooks, plugins y demo local
  con Docker (`make demo`, `http://localhost:18080`).
- “Una instalación = una organización” según la docs; verificar multi-tenant real. Si
  necesitas clientes/proyectos/sitios distintos, puede requerir instancias múltiples o
  fork/adaptación.
- No aparece como caso resuelto para SambaPOS, Shopify, optimización OS, Tailscale/remote
  access ni OTA A/B criptográfico; verificar en el repo/roadmap antes de asumirlo.

## 2. Comparativa rápida

| Proyecto | Licencia/costo | Qué tomar | Qué adaptar/verificar | Qué construir de 0 |
|---|---|---|---|---|
| **Tilecast** | AGPL-3.0 core; software gratis, costos de infra/operación | Studio/UI/CSS, layouts/playlists, players, fleet health, comandos remotos, API/plugins, demo | Multi-tenant/clientes, SambaPOS, Shopify, perfiles por pantalla, optimización, remote access, OTA A/B, Windows production | Identidad/RBAC/RLS, agente mínimo/enrolamiento/version gating, SambaPOS, Shopify/offline URL, optimización, remote access, cripto/OTA |
| **ScreenTinker** | MIT; hosted trial o self-host gratis | UI/UX, CMS/player, multi-tenant, device groups, OTA/API, players Windows/web | SambaPOS, Shopify, perfiles por pantalla, optimización, remote access, agente mínimo, cripto/OTA | Lo que no exista en su versión/roadmap; evaluar si su modelo de tenant/device encaja |
| **Vitrail** | AGPL-3.0; self-host | Multi-tenant, players multi-plataforma, fleet/OTA/commands, proof-of-play Ed25519, manual/screenshots | Mismo set: SambaPOS, Shopify, optimización, remote access, Windows maturity, multi-tenant real | Agente mínimo, SambaPOS, Shopify/offline URL, optimización, remote access, cripto/OTA A/B |
| **AISignX** | Verificar licencia/maturity | Web admin, playlists, pairing/enrollment, comandos remotos/screenshot, players browser/Electron/Android, offline | Multi-tenant real, Windows/Linux production, OTA/rollback, SambaPOS/Shopify, optimización | Lo no cubierto; proyecto joven |
| **TomorrowOS** | Apache-2.0 | Docs + SDK Node/TS + Runtime JS de app shell; capacidades del player | No es CMS completo ni standalone (exige host nativo); sin auth/multi-tenant; pairing determinístico y comandos efímeros | Solo patrones: manifiesto, slots active/previous, rollback, capabilities, policy, bridge y guard ZIP (`spikes/tomorrowos.md`) |
| **balena-supervisor** | Apache-2.0 | Agente on-device maduro para balenaOS/contenedores OCI: target-state, apply serializado, update locks, healthcheck, API local | Stack Node/contenedores y rollback delegado al host OS; no controla player/contenido ni equipos Windows/Linux de escritorio | Solo patrones para el agente Go: poll ETag/304, jitter/backoff, reconcile, locks/423, health/watchdog, reporte por diff, API local (`spikes/balena-supervisor.md`) |
| **MeshCentral** | Apache-2.0 | Agente, gestión de dispositivos, remote desktop/terminal/archivos, grupos, RDP | No es CMS de signage; integrar como capa de remoto/operación, no reemplazar contenido | CMS/player/contenido, agente mínimo específico, optimización, SambaPOS/Shopify |
| **Castmill** | AGPL-3.0 | Player/server/dashboard/device/cache, bajo consumo/offline | Multi-tenant moderno, SambaPOS/Shopify, optimización, remote access, OTA | Lo no cubierto; proyecto más antiguo |
| **DisplayGrid** | HL3 source-available (no OSI) | UI/playlists/multi-zona/offline/WebSocket | Licencia restrictiva para uso comercial; multi-tenant, SambaPOS/Shopify, etc. | Validar licencia antes de fork; si no aplica, no usar |

## 3. Opciones de integración

A) **Fork de Tilecast** (o Vitrail): reusar Studio/player/fleet y modificar. Ventaja: máxima reutilización si el encaje es bueno. Riesgo: AGPL, mantenimiento de fork, diferencias de versión, Windows/multi-tenant/optimización/remote access.
B) **Envolver/integrar por API**: dejar Tilecast como CMS/player y construir nuestro central/agente alrededor. Ventaja: menos fork, mejor aislamiento. Riesgo: dependencia de API/campos, tenant/device, offline/OTA, licencia AGPL según uso/modificaciones; revisar legal.
C) **Tilecast solo como referencia/UI CSS**: construir backend/agente/player propios. Ventaja: arquitectura limpia y licencia bajo control. Costo: más desarrollo; usar Tilecast para patrones/componentes, no lógica.
D) **Combinar**: Tilecast/ScreenTinker/Vitrail para contenido/player/fleet; MeshCentral/RustDesk/Tailscale para remoto; balena-supervisor/TomorrowOS solo como patrones del agente/player (no como dependencia). El diferenciador (SambaPOS, Shopify, perfiles, optimización, agente mínimo) se integra/ construye.

Recomendación inicial: no elegir fork todavía. Hacer un **spike de 1–2 semanas** con Tilecast demo/self-host y 2–3 equipos: evaluar UI/CSS, player (Windows/Linux), enrollment/pairing, comandos, offline, multi-tenant real, API/webhooks, actualización/rollback y costos. En paralelo, ScreenTinker (MIT, trial) para comparar licencia/UX. Decide con criterios objetivos.

## 4. Qué documentar/deliverable

- ADR-002: usar/fork/envolver/construir, con licencia, costo, mantenimiento y riesgo.
- Memo legal de AGPL/MIT/HL3 y uso comercial; no asesoría legal.
- Matriz de reutilización: componente, licencia, mantenibilidad, ajustes, riesgo, esfuerzo.
- Backlog de integración: endpoints/eventos, modelo de datos, auth/tenant, OTA, offline, SambaPOS/Shopify, remote access, optimización.
- Plan de spike: 2–3 equipos, criterios de aceptación, costo/riesgo, decisión go/no-go.
- Actualizar `SUMMARY_FOR_DEV.md`, `PM_PLAN.md` y `PROJECT_ARCHITECTURE.md` con la decisión.

## 5. Costos reales (no solo licencia)

- Software: Tilecast/ScreenTinker/Vitrail sin suscripción por pantalla (verificar plan/terminos); costo de servidor/VPS, almacenamiento, CDN/ancho de banda, copias de seguridad.
- Implementación: integración, adaptaciones, pruebas Windows/Linux, multi-tenant, remote access, cripto/OTA.
- Operación: parcheos, monitoreo, soporte, actualizaciones, compliance/legal.
- Opcional: soporte comercial/hosting si se quiere reducir carga; no necesariamente “gratis”.

## 6. Recomendación

1. Spike Tilecast (demo local/self-host) con 2–3 equipos y evalúa UI/CSS, player, API, multi-tenant, offline/OTA, Windows.
2. En paralelo, ScreenTinker trial (MIT) para comparar licencia/UX; Vitrail si el foco es fleet/OTA/proof-of-play.
3. No hagas fork hasta tener datos; si el encaje es bueno y AGPL es aceptable, fork/adapta; si necesitas control comercial/licencia limpia, envuelve por API o usa referencia/UI y construye.
4. Lo que casi seguro será de cero/adaptado: agente mínimo/enrolamiento/version gating, SambaPOS, Shopify/offline URL, optimización, remote access/Tailscale, cripto/OTA A/B y multi-tenant/RLS si el base no lo cubre.
5. Mejora lo que ya tengas: usa patrones/UI de Tilecast, player/fleet de referencia y documenta qué se toma, qué se adapta y qué se construye.

## 7. Resultado del spike de código y demos (2026-12-19)

Se verificaron los repos en GitHub, se clonaron los 3 prioritarios en `references/` y se analizó su
código (solo lectura). También se levantaron demos locales aislados de ScreenTinker (`v3.4.0`,
`127.0.0.1:33001`) y Tilecast (`v1.6.0`, Demo Mode en `127.0.0.1:38080`). Evidencia completa:
- [`UPSTREAM_CODE_REVIEW.md`](./UPSTREAM_CODE_REVIEW.md) (scorecard + demos)
- [`ADR_002_UPSTREAM_BASE.md`](./ADR_002_UPSTREAM_BASE.md) (decisión propuesta)
- [`spikes/screentinker.md`](./spikes/screentinker.md), [`spikes/tilecast.md`](./spikes/tilecast.md),
  [`spikes/vitrail.md`](./spikes/vitrail.md)

Hallazgos que cambian la comparativa inicial:

- **Tilecast (AGPL-3.0):** muy sólido en arquitectura/players/OTA/enrolamiento, pero **no tiene
  multi-tenant real** (“una instalación = una organización”, sin tabla de tenants ni RLS) y **no
  tiene agente OS** (solo `supervisor` para Managed y `tilecastd` no-root). Sin SambaPOS/Shopify ni
  version gating en manifiesto. El fork multi-tenant es inviable para producto propietario por
  AGPL y tamaño del monorepo. Útil para demo visual y como referencia de patrones (pairing,
  cola persistente de comandos, manifiesto/CAS, OTA firmado canary). SDKs/contratos/OpenAPI
  Apache-2.0 reutilizables con revisión de `LICENSING.md`.
- **ScreenTinker (MIT):** features muy amplias, seguridad cuidada y licencia permisiva, pero
  SQLite sin RLS (multi-tenant solo app-level), cola de comandos **en memoria** sin idempotencia/
  firma/ACK persistente, enrolamiento con tokens en texto plano, **sin agente OS separado**, sin
  SambaPOS/Shopify ni version gating. Portarlo a PostgreSQL/RLS + outbox firmado + agente separado
  equivale a reescribir. Útil como referencia/adaptación de piezas MIT (ota-rollout, SSRF guard,
  capabilities, PoP, UI).
- **Vitrail (AGPL-3.0-or-later):** mejor referencia de **multi-tenant con RLS PostgreSQL real**
  (`signflow_app` + `SET LOCAL app.current_org_id` + `FORCE RLS`), content store offline atómico,
  rollback automático de motor Electron y PoP Ed25519/Merkle; pero **comandos efímeros Redis→WS**
  (se pierden offline, sin idempotencia/TTL/ACK/firma), sin agente OS, OTA solo con SHA-256 (sin
  firma de bundles), sin SambaPOS/Shopify/optimización/remote access, stack pesado (12+
  contenedores) y proyecto muy joven.
- **Requisito confirmado de consola:** la plataforma debe ser consola central que controle toda la
  flota y, a la vez, consola por cliente con control directo de sus pantallas/dispositivos por
  usuarios con roles acotados (ver `PROJECT_ARCHITECTURE.md` §5.1). Ningún upstream lo cubre
  completo; Vitrail aporta el patrón RLS y ScreenTinker un modelo app-level, pero el modelo
  cliente→proyecto→sitio→dispositivo + consola central/tenant es nuestro.
- **Device layer (2026-12-20):** TomorrowOS y balena-supervisor se evaluaron como upstreams del
  agente/player. **Ninguno se integra como runtime/dependencia**: TomorrowOS no es standalone
  (host nativo ausente), su pairing es determinístico/permanente y sus comandos efímeros sin
  firma; balena-supervisor es Node/contenedores/balenaOS y su rollback lo hace el host OS. Ambos
  quedan como **solo patrones**: target-state/reconcile, ETag/304, jitter/backoff, update locks
  con `423`, healthcheck/watchdog, reporte por diff, API local, manifiesto/slots/rollback y
  capabilities. Detalle en `spikes/tomorrowos.md`, `spikes/balena-supervisor.md` y
  `OS_AGENT_ARCHITECTURE.md` §4.1.

### Recomendación actualizada

**No hacer fork de ninguno como base del MVP. Construir el núcleo propio** (API/tenant con RLS,
outbox de comandos firmados, agente OS Go con motor target-state/locks/self-update A/B, player
kiosco web, OTA firmado/version gating, SambaPOS/Shopify, optimización y remote access)
**reutilizando patrones y piezas aisladas**: patrones MIT de ScreenTinker, patrones
Apache/AGPL-referencia de Tilecast (sin copiar AGPL), patrones de Vitrail (RLS, content store,
rollback de motor, PoP/HMAC/SSRF) y patrones del agente de balena-supervisor/TomorrowOS
(reescritos en Go/PostgreSQL; ver `THIRD_PARTY_NOTICES.md`).

Para el **demo de 1 semana** hay dos caminos válidos:
1. Demo visual rápido con Tilecast/ScreenTinker ya operativos + mini-agente OS y puente
   SambaPOS construidos alrededor.
2. Vertical slice propio acotado (Postgres/RLS, auth, enrolamiento one-time, heartbeat,
   `screenshot`/`reboot` firmados e idempotentes, player web kiosco offline).

Ver decisión y consecuencias en `ADR_002_UPSTREAM_BASE.md`; próximos pasos en
`ONE_WEEK_DEMO_PLAN.md` §7.
