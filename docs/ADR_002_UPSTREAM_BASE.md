# ADR-002: base upstream para Samba Media (usar / fork / envolver / construir)

- Estado: propuesto
- Fecha: 2026-12-19
- Alcance: decisión sobre usar Tilecast, ScreenTinker, Vitrail u otro upstream como base del
  CMS/player/fleet, o construir núcleo propio.
- Evidencia:
  - [`UPSTREAM_SPIKE.md`](./UPSTREAM_SPIKE.md) (repos verificados y clones)
  - [`UPSTREAM_CODE_REVIEW.md`](./UPSTREAM_CODE_REVIEW.md) (scorecard, demos y hallazgos)
  - [`spikes/screentinker.md`](./spikes/screentinker.md), [`spikes/tilecast.md`](./spikes/tilecast.md),
    [`spikes/vitrail.md`](./spikes/vitrail.md)
  - [`spikes/tomorrowos.md`](./spikes/tomorrowos.md) (runtime/SDK/pairing/manifiesto) y
    [`spikes/balena-supervisor.md`](./spikes/balena-supervisor.md) (target-state, locks, agente)
- Relacionado: [`ADR_STACK.md`](./ADR_STACK.md), [`WRAP_VS_BUILD.md`](./WRAP_VS_BUILD.md),
  [`PROJECT_ARCHITECTURE.md`](./PROJECT_ARCHITECTURE.md) (§5.1)

## Contexto

Samba Media necesita una **consola central multi-tenant** que:

- Controle toda la flota desde plataforma (todos los clientes/proyectos/sitios/dispositivos).
- Permita a cada cliente gestionar y controlar directamente sus propios dispositivos/pantallas
  desde su consola, con usuarios/roles acotados por proyecto/sitio/dispositivo, y con RLS/aislamiento
  real en base de datos.
- Tenga un **agente OS separado** (Windows service / systemd Linux) con heartbeat, enrolamiento
  one-time, comandos firmados persistentes (idempotencia, TTL, ACK/resultado, anti-replay),
  screenshot/reboot real, optimización reversible, OTA firmado con rollback y version gating.
- Integre orquestación del kiosco SambaPOS, Shopify opcional, optimización por perfiles y acceso
  remoto por Tailscale/SSH/RDP (sin puertos públicos).

El spike de código (2026-12-19) encontró que ninguno de los tres candidatos cubre ese núcleo:

- **Tilecast (AGPL-3.0 core; SDKs Apache-2.0):** arquitectura/players/OTA/enrolamiento sólidos,
  pero **una instalación = una organización** (sin multi-tenant), sin agente OS, sin SambaPOS/
  Shopify, sin versión mínima en manifiesto; monorepo grande (Go+TS+Rust+Kotlin, 6+ toolchains).
- **ScreenTinker (MIT):** muy completo en contenido/player/OTA/seguridad y licencia permisiva, pero
  SQLite sin RLS, multi-tenant solo a nivel app, cola de comandos **en memoria** sin idempotencia/
  firma/ACK persistente, sin agente OS separado, sin SambaPOS/Shopify ni version gating; codebase
  grande y mantenido por una persona.
- **Vitrail (AGPL-3.0-or-later):** mejor referencia de multi-tenant con **RLS PostgreSQL real**,
  content store offline atómico, OTA con rollback automático y PoP Ed25519/Merkle; pero comandos
  efímeros por Redis/WebSocket (sin persistencia/idempotencia/firma/ack), sin agente OS, OTA sin
  firma criptográfica de bundles, sin SambaPOS/Shopify/optimización/remote access; stack pesado
  (12+ contenedores) y proyecto muy joven.
- **Segunda pasada (2026-12-20), device layer:** se evaluaron **TomorrowOS** (Runtime + SDK +
  central, Apache-2.0) y **balena-supervisor** (`v20.1.2`, Apache-2.0).
  - TomorrowOS: el Runtime exige un host nativo no incluido en el repo; el SDK es Node de un solo
    tenant, sin auth/multi-tenancy, pairing determinístico/permanente, tokens en claro y comandos
    efímeros sin firma. **No se integra**; solo patrones (manifiesto, `active`/`previous` +
    rollback, capabilities, policy/schedules, bridge nonce/`MessageChannel`, guard de ZIP).
  - balena-supervisor: agente maduro para balenaOS/contenedores; no reutilizable en Go/Windows/
    Linux/player web, pero es la **referencia principal** de poll con ETag/304, jitter/backoff,
    reconcile serializado/cancelable, update locks (`423`), healthcheck/watchdog, reporte por diff,
    cache offline y API local con scopes. **Solo patrones**; además su rollback lo delega al host
    OS, así que el self-update/rollback del agente lo diseñamos nosotros.

## Opciones evaluadas

| Opción | Ventaja | Riesgo/costo | Veredicto |
|---|---|---|---|
| **A. Fork Tilecast** (AGPL) | Reutiliza Studio/players/fleet/OTA | AGPL incompatible con producto propietario; multi-tenant real exige fork profundo; monorepo enorme; sin agente OS ni integraciones | ❌ No |
| **B. Envolver Tilecast por API** | Menos fork; demo rápida | Dependencia de API/campos AGPL; una instancia por cliente; sin agente OS/integraciones propias; costo de licencias/operación | 🟡 Solo demo o producto si se acepta AGPL y se valida legalmente |
| **C. Fork/adaptar ScreenTinker** (MIT) | Licencia limpia; mucha funcionalidad | Portar SQLite→PostgreSQL/RLS, cola en memoria→outbox firmado y helpers→agente separado es reescritura encubierta; codebase acoplado | ❌ No como base; sí piezas/patrones MIT |
| **D. Fork Vitrail** (AGPL) | RLS/offline/OTA/PoP ya resueltos | AGPL; sin agente OS ni comandos persistentes/firmados; OTA sin firma; stack pesado; proyecto de un autor y muy joven | ❌ No como base; sí patrones |
| **E. Núcleo propio + patrones/piezas selectivas** | Control de licencia, multi-tenant real, agente/comandos/OTA/integraciones diseñados al requisito; equipo pequeño puede podar alcance | Más construcción inicial; requiere disciplina de contratos/alcance | ✅ **Recomendada** |

## Decisión

Adoptar la **opción E**:

1. **Construir el núcleo propio** de Samba Media: API central, multi-tenant con RLS PostgreSQL
   (incluyendo consola central + consola por cliente + control directo por dispositivo/usuario),
   outbox de comandos firmados, agente OS Go para Windows/Linux, player kiosco web, OTA firmado con
   rollback/version gating, conectores SambaPOS/Shopify, optimización y acceso remoto.
2. **No forkear** Tilecast, ScreenTinker, Vitrail, TomorrowOS ni balena-supervisor como base del
   producto; tampoco adoptar sus runtimes como dependencia.
3. **Reutilizar patrones y piezas permitidas** con trazabilidad y avisos de licencia:
   - **ScreenTinker (MIT):** piezas/patrones aislados (ota-rollout con olas/soak/auto-halt/breaker,
     SSRF guard con DNS pinning, capabilities de player, proof-of-play, security scan, ideas de
     UI/UX), con atribución MIT en `THIRD_PARTY_NOTICES.md`.
   - **Tilecast:** patrones de enrolamiento/pairing, cola persistente de comandos
     (idempotencia/TTL/ACK/at-most-once), manifiesto+CAS offline, OTA firmado Ed25519/ML-DSA con
     canary/anti-downgrade/rollback; SDKs/contratos/OpenAPI Apache-2.0 pueden reutilizarse según
     `LICENSING.md`. No copiar código AGPL al producto.
   - **Vitrail:** patrones de RLS (`signflow_app` + `SET LOCAL app.current_org_id` + worker
     `BYPASSRLS` acotado + `FORCE RLS` + tests), content store offline (sha256/rename
     atómico/watermarks/suelo de disco), `engine_guard` de rollback, PoP Ed25519/Merkle, webhook
     HMAC y SSRF guard. No copiar código AGPL al producto.
   - **balena-supervisor (Apache-2.0):** patrones del agente on-device: poll target-state con
     ETag/304, jitter y backoff, reconcile por diff serializado/cancelable, estado deseado vs actual,
     update locks por ámbito con `423`, healthcheck/watchdog, reporte por diff con cache, API local
     con scopes y migraciones idempotentes. No copiar runtime Node/Docker ni locks con `lockfile`.
   - **TomorrowOS (Apache-2.0):** formas de contrato y máquinas de estado: manifiesto de bundle y
     validación, slots `active`/`previous` con rollback por fallo, mapa de capabilities, policy con
     `revision`/`syncMode`/schedules/`references` acotadas, bridge nonce/`MessageChannel` y
     normalización de rutas ZIP. **No** usar su pairing/tokens/comandos ni el Runtime como base.
   - Cualquier fragmento derivado se documenta en `THIRD_PARTY_NOTICES.md` (licencia, copyright,
     cambios); los patrones descritos aquí no copian código.
4. **Demo < 1 semana:** usar Tilecast o ScreenTinker en local como demo visual de contenido/player
   (ya validados: Tilecast Demo Mode y ScreenTinker MIT) y construir en paralelo el vertical slice
   propio del diferenciador (Postgres/RLS + auth + enrolamiento one-time + heartbeat +
   `screenshot`/`reboot` firmados e idempotentes + player web kiosco con offline simple). No
   presentar el demo como producto ni asumir OTA/optimización/SambaPOS/Shopify en la semana.
5. **Revisión legal:** validar con alguien cualificado las obligaciones AGPL antes de cualquier uso
   de código Tilecast/Vitrail que no sea lectura de referencia; documentar todo en
   `THIRD_PARTY_NOTICES.md`.

## Consecuencias

- Positivo: licencia y arquitectura bajo control; multi-tenant real (central + clientes +
  dispositivos) y agente/comandos/OTA alineados al producto; sin deuda de fork AGPL ni de portar
  SQLite/cola en memoria.
- Negativo: más trabajo inicial de backend/UI/player que partir de un CMS existente; el demo de una
  semana debe ser un vertical slice acotado, no producto completo.
- Riesgo mitigado: dependencia de mantenimiento de upstreams jóvenes (Tilecast/ScreenTinker/
  Vitrail) y de sus decisiones de licencia/arquitectura.
- Referencia de esfuerzo (orientativa, ver `UPSTREAM_CODE_REVIEW.md` §5): MVP ~6–10 semanas con 2
  devs con núcleo propio y patrones selectivos; demo de 1 semana ajustada a 5–7 días con 1 dev o
  3–4 con 2 devs.

## Disparadores para revisar

- El negocio decide aceptar AGPL y desea reducir tiempo a mercado envolviendo Tilecast por API
  (revisar opción B con memo legal y spike de integración).
- El equipo no puede sostener el núcleo propio en el plazo requerido y acepta un fork AGPL con
  presupuesto de mantenimiento (revisar opciones A/D).
- Cambio de alcance que haga que Vitrail/ScreenTinker cubran el multi-tenant/agente requerido sin
  adaptaciones profundas (poco probable con lo observado).
- Requisitos regulatorios/contractuales que prohíban AGPL o exijan licencia propietaria.

## No incluido en este ADR

- Stack final del backend/agente (ver `ADR_STACK.md` y `GO_BACKEND_AND_FRONTEND.md`).
- Diseño detallado de protocolo de comandos firmados/OTA (ver `ALGORITHM.md`,
  `V1_COMMAND_CATALOG_AND_ENROLLMENT.md` y futuros contratos OpenAPI/DDL).
- Asesoría legal: este ADR no sustituye revisión legal de licencias.
