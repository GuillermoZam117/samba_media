# Plan: demo en menos de una semana (spike realista)

Este plan es un **spike paralelo para demo/revisión**, no una reducción de alcance. El
alcance completo del producto sigue en `PM_PLAN.md` y `PROJECT_ARCHITECTURE.md`. Lo que no
se incluye en la demo de la semana se entrega después; no se descarta.

> **Sprint Gate también aplica a la demo:** no se declara demo cerrada ni se pasa a la siguiente
> fase sin backlog/sprint plan, historias con tasks, DoR/DoD, smoke/unit/integration/e2e y UAT
> firmada. Ver `AGENTS.md` y `docs/delivery/README.md`.

Objetivo: un demo funcional en <7 días, no un producto producción. Alcance de la demo: 2–3 pantallas,
contenido/playlist, player, estado/enrolamiento básico y aprovisionamiento/configuración inicial
de los equipos con el agente. No se asume Tailscale ni RustDesk en la inicial; el acceso remoto
gráfico/SSH, si se necesita, se define aparte. No prometer OTA completo, optimización avanzada ni
multi-tenant enterprise en la semana.

## 1. Definir “listo”

Demo aceptable:
- 2–3 pantallas/players (navegador/Android/Linux/Windows según base).
- Contenido: al menos una playlist/imágenes/vídeo, horario o publicación.
- Estado/enrolamiento básico: dispositivo visible, online, última versión/playback.
- Una acción remota simple (reinicio o screenshot) desde el agente.
- Fallback básico: el player sigue con contenido en caché si el central no responde.
- Documento de decisiones: qué se reutilizó, qué se adaptó, qué se construyó, licencias.

Acceso remoto existente (no desarrollo):
- SSH, RustDesk, RDP Wrapper en Windows y Tailscale para centralizar ya existen; no se
  desarrollan ni se agregan como fase inicial. Se usan/operacionan en el aprovisionamiento
  y la operación, según el entorno dnode y la política del equipo.
- Usuario por defecto y credenciales indicadas por el operador: no se hardcodean en repo/docs;
  se gestionan como secretos/runtime y se aplican en el entorno correspondiente.
- El alcance inicial sigue siendo el aprovisionamiento/configuración con el agente/bootstrap.

No incluido en la semana: OTA A/B completo, optimización OS, SambaPOS/Shopify profundos,
multi-tenant enterprise, cripto/anti-replay completa, soporte 24/7.

## 2. Estructura y .gitignore

- Repo del proyecto: `samba_media`.
- Referencias/upstreams en `references/` o `third_party/`, ignorados para no subir clones
  ni artefactos; no como código de entrega salvo decisión explícita y con licencias.
- Patches/diff generados en `patches/` (seguidos) o en una rama/spike aparte; no mezclar
  cambios propios con upstream sin trazabilidad.
- Ignorar: `references/`, `third_party/`, `vendor-spike/`, `node_modules/`, `dist/`,
  `.env`, secretos, caches, `*.log` (ajustar según stack).
- No confiar en `.gitignore` para cumplir licencias: AGPL/MIT/HL3 siguen aplicando al
  código desplegado/modificado. Registra commit/tag, licencia, cambios y notificaciones
  en `THIRD_PARTY_NOTICES.md`.
- No se propone un sistema de “keys” aparte: las credenciales de aprovisionamiento
  (auth keys/tokens de dispositivo) son secretos operativos del proceso, no un producto.
- Para reproducibilidad: `git clone --depth 1 --branch <tag>` y anotar commit; no clonar
  `main` ciego.
- Si el upstream es grande, usa Docker/compose para no copiar node_modules/build al repo.

Ejemplo `.gitignore`:

```gitignore
references/
third_party/
spike-*/
node_modules/
dist/
build/
.env
*.log
```

## 3. Elección de base (spike)

Evaluar en paralelo, no todo:
- **Tilecast:** UI/CSS/Studio/player/fleet; demo local `make demo` -> `http://localhost:18080`.
  AGPL-3.0; verificar multi-tenant, Windows, offline/OTA.
- **ScreenTinker:** MIT, trial/self-host; más simple licenciamiento; comparar UI/player.
- **Vitrail:** AGPL-3.0; multi-tenant/fleet/OTA/proof-of-play; proyecto nuevo.
- **TomorrowOS (patterns only) / MeshCentral (remoto opcional):** TomorrowOS no es un CMS
  completo ni un runtime autónomo (exige host nativo); solo aporta patrones. MeshCentral es capa
  de gestión remota, no base de UI.

Criterios: encaje visual, tiempo a demo, player Windows/Linux, enrollment/pairing, comandos,
offline/OTA, multi-tenant real, licencia, costo de operación, comunidad/madurez.

## 3.1 Mapa a la arquitectura plantada

Este spike no sustituye la arquitectura; la valida por componentes.

- **Plano de control/operación:** API Central, Web Admin, PostgreSQL/Outbox, observabilidad.
  Si Tilecast/ScreenTinker aportan UI/CMS, cubren parte del control de contenido; el
  multi-tenant/RLS, comandos, optimización y orquestación de SambaPOS siguen siendo nuestra
  capa o integración.
- **Plano de contenido/datos:** Object Storage/CDN, manifiesto, conectores SambaPOS/Shopify.
  Tilecast/ScreenTinker/Vitrail pueden aportar almacenamiento/player/playlists; los conectores
  y la política de offline URL siguen siendo nuestra decisión.
- **Borde:** Agente OS, Player, orquestación de kiosco SambaPOS y aprovisionamiento/configuración
  inicial del agente. El player de Tilecast puede ser el player; el agente/optimización se integra
  o se construye. Si el player no cumple Windows/multi-salida/fallback, se adapta o se reemplaza.
- **Soporte remoto:** no se asume Tailscale/RustDesk en la inicial. Si se requiere acceso remoto
  gráfico/SSH, se define aparte con la tecnología/política existente. No cambia la regla: sin puertos públicos.
- **Multi-tenant/RLS:** verificar si el base lo soporta; si es una organización por instancia,
  se resuelve con instancias/fork o una capa de tenant propia. No se asume gratis.
- **Seguridad/OTA/cripto:** version gating, OTA A/B, anti-replay y auditoría son requisitos
  propios; el base puede aportar piezas pero no los reemplaza sin validar.

El spike no reemplaza la arquitectura plantada: identifica qué piezas se pluguean y qué
construimos/adaptamos. Si el base contradice requisitos (tenant, Windows, offline, OTA),
se documenta como riesgo/decisión, no se cambia la arquitectura por convenience.

## 4. Plan de 5 días (1 dev, demo)

Día 1 — Alcance y base
- Definir demo: pantallas, contenido, acceso remoto, criterios de éxito.
- Crear repo, `.gitignore`, README, `THIRD_PARTY_NOTICES.md`.
- Clonar Tilecast/ScreenTinker en `references/` (ignorado), correr demo/contenedor.
- Elegir base provisional; dejar alternativa documentada.

Día 2 — Demo visual y contenido
- 1–2 players/navegador, pairing/enrolamiento.
- Subir/imágenes/vídeo, playlist/horario, tema/CSS si el base lo permite.
- Probar offline/cache y estado.
- Capturas para comparar UX.

Día 3 — Aprovisionamiento/agentes mínimos
- Instalar/verificar el agente en los equipos de demo, su estado/configuración y la acción
  simple que permita (reinicio/screenshot) si el base/agente lo permite.
- No instalar Tailscale/RustDesk como parte de la inicial; acceso remoto, si se requiere, se
  define aparte con la tecnología/política existente.
- Documentar límites (Windows Session 0/1, Wayland/X11, RDP Wrapper).

Día 4 — Slice de integración
- Conectar central/admin al base o al player/estado; si el base ya lo tiene, usar.
- Un comando/acción remota y una página de estado/health.
- Si falta agente mínimo, implementar solo lo necesario para el demo (no full).
- Fallback: contenido en caché / mensaje de espera.

Día 5 — Pruebas, análisis y paquete
- Pruebas: reinicio/red caída/demonio, estado del agente, actualización simple si aplica.
- Matriz: qué se reutilizó, qué se adaptó, qué se construyó, licencias, riesgos, costos.
- Demo grabada/guion; decisiones go/no-go para producto.
- Documentar siguientes pasos y no prometer producción.

## 5. Qué tomar/adaptar/construir

- Reutilizar: UI/Studio/player/fleet de Tilecast/ScreenTinker/Vitrail solo si encaja (el
  resultado del spike es no forkear); patrones de TomorrowOS (manifiesto/slots/rollback) y de
  balena-supervisor (target-state, locks, health, API local) como referencia del agente Go. No
  Tailscale/RustDesk por defecto.
- Adaptar: multi-tenant/cliente-proyecto-sitio, perfiles por pantalla, SambaPOS, Shopify/
  offline URL, version gating, optimización.
- Construir: agente mínimo/enrolamiento si el base no lo cubre; cripto/OTA A/B; remote
  access integrado; kiosco Session 0/1/Chrome flags; auditoría.

## 6. Riesgos/realismo

- “Listo en menos de una semana” es demo, no producción. Con 1 dev y dependencias externas,
  es ajustado; con 2 devs y base adecuada, factible para un vertical slice.
- Si el base no tiene multi-tenant/Windows/offline/OTA, la semana se consume en adaptaciones.
- AGPL/licencias y secretos: no distribuir sin revisión; `.gitignore` no elimina obligaciones.
- Mantener un fallback: si el base falla, demo con navegador/player simple y estado del agente.

## 7. Hallazgos del spike de código y demos (2026-12-19)

Se clonaron y analizaron ScreenTinker `v3.4.0` (MIT), Tilecast `v1.6.0` (AGPL core) y Vitrail
`v1.1.0` (AGPL). Se validaron demos locales de ScreenTinker y Tilecast (demo local, datos
sembrados, API/auth/enrolamiento). Detalle en `UPSTREAM_CODE_REVIEW.md`, `spikes/` y
`ADR_002_UPSTREAM_BASE.md`.

Implicaciones para el plan de demo:

- **Ningún upstream cubre el núcleo requerido**: consola central + consola por cliente con control
  directo de dispositivos/screens por usuarios, agente OS separado, comandos persistentes/firmados,
  version gating, SambaPOS/Shopify/optimización/remote access. No hacer fork en la semana.
- **Opción recomendada de demo (diferenciador):** vertical slice propio acotado con
  PostgreSQL/RLS, auth, enrolamiento one-time, heartbeat, `screenshot`/`reboot` firmados e
  idempotentes y player web kiosco con offline simple. Factible en ~5–7 días con 1 dev (3–4 con 2
  devs) con alcance estricto.
- **Opción demo visual rápida:** usar Tilecast Demo Mode (`127.0.0.1:38080` en el spike) o
  ScreenTinker (MIT, `127.0.0.1:33001` en el spike) para mostrar contenido/player/UI y construir
  alrededor solo un mini-agente OS y el puente SambaPOS. No presentar el demo como producto.
- **Qué mostrar de contenido/player:** playlists, layouts, scheduling, offline/caché y estado de
  pantallas del demo existente; el valor propio a demostrar es enrolamiento, heartbeat, acción
  remota desde el agente (screenshot/reboot) y visibilidad multi-tenant (central + cliente).
- **Fuera de la semana (se mantiene):** OTA A/B firmado completo, optimización, SambaPOS/Shopify
  profundos, multi-tenant enterprise, anti-replay completo, acceso remoto.
- **Día 1 actualizado:** no perder tiempo forkeando; clonar/levantar demo de referencia solo si se
  usa para la demo visual; iniciar el vertical slice propio y contratos (OpenAPI/DDL) desde el
  inicio.
- **Limpieza:** los demos del spike dejan contenedores/imágenes Docker
  (`samba-media-screentinker`, `samba-media-tilecast-demo-*`); usar los comandos de limpieza de
  `UPSTREAM_CODE_REVIEW.md` §2 cuando ya no se necesiten.

### 7.1 Hallazgos de device layer (2026-12-20)

Se analizaron **TomorrowOS** (central + SDK + Runtime, Apache-2.0) y **balena-supervisor**
(`v20.1.2`, Apache-2.0); informes en `spikes/tomorrowos.md` y `spikes/balena-supervisor.md`.
Ambos quedan como **solo patrones**; no se integran como runtime ni dependencia.

- **Para el agente OS Go:** target-state firmado (`GET /device/desired-state` con ETag/304),
  reconciliación por diff serializada/cancelable, jitter/backoff, update locks con `423`,
  healthcheck/watchdog, reporte de estado por diff, cache offline, API local loopback/Tailscale
  con scopes y migraciones idempotentes (balena-supervisor).
- **Para player/agente:** manifiesto estricto, slots `active`/`previous` con rollback por fallo
  de health, mapa de capabilities, policy con `revision`/`syncMode`, bridge nonce/`MessageChannel`
  y guard de path traversal ZIP (TomorrowOS), añadiendo firma Ed25519, `sha256`, anti-downgrade y
  `safe_mode` por boot loop (que ninguno de los dos implementa como necesitamos).
- **Fuera de la semana:** el self-update A/B del agente y el reconciliador target-state completo
  siguen fuera del demo de 1 semana; los contratos y esquema ya los dejan preparados
  (`OS_AGENT_ARCHITECTURE.md` §4.1, `ALGORITHM.md` §11, `openapi/v1.yaml`,
  `db/schema.postgres.sql`). Trazabilidad de licencias en `THIRD_PARTY_NOTICES.md`.
- **Demos:** siguen disponibles en el tailnet en `http://100.65.223.7:33001` (ScreenTinker) y
  `http://100.65.223.7:38080` (Tilecast Demo Mode); no exponerlos a LAN/internet.
