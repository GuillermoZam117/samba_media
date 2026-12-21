# Diseño técnico (Tech Lead)

## 1. Principios

- Desacoplar contenido, player, agente y conectores.
- Multi-tenant desde el modelo de datos, no como parche.
- Comandos idempotentes, firmados y auditados.
- Fallback conservador: última versión válida.
- Integraciones por API/eventos, no duplicando lógica de SambaPOS/Shopify.
- Empezar con piloto y escalar por grupos.

Ver `PROJECT_ARCHITECTURE.md` para la visión consolidada de todos los componentes; `ALGORITHM.md` para la lógica detallada y `ARCHITECTURE.md` para direcciones/red y despliegue.

## 2. Arquitectura propuesta

- Web Admin (React/TypeScript) -> API Central (Node/TypeScript o Python) -> PostgreSQL.
- API -> Object Storage/CDN para contenido y medios.
- API -> Cola de comandos (BD o Redis) -> Agentes OS (salida HTTPS).
- Agentes -> Player/navegador kiosco -> contenido.
- Conectores: Kiosco SambaPOS y Shopify opcional.
- Observabilidad: logs estructurados, métricas, alertas, auditoría.

## 3. Stack recomendado y alternativas

La arquitectura importa más que el lenguaje. La elección depende del equipo, la flota (mayoría Windows) y la operación.

- **Frontend:** React + TypeScript + Vite + Tailwind es versátil y tiene gran ecosistema. Si el equipo quiere todo en C#, Blazor (Server/WASM) es viable; evaluar ecosistema, contratación y madurez de componentes. Para el player, navegador en kiosco.
- **Backend/API:**
  - **C#/ASP.NET Core:** muy fuerte si hay equipo .NET, infraestructura Windows/AD/Intune/WSUS y prioridad a integración Windows/empresa. Rendimiento bueno, asincronía madura, toolchain completa; funciona en Linux también. Buena opción para el API central.
  - **Go:** excelente para servicios de red/agente, despliegue con binario único, concurrencia y bajo consumo. Para CRUD/admin puede no ser más productivo que C#/Python; su ventaja es operación/despliegue y servicios concurrentes.
  - **Python/FastAPI:** rápido de desarrollar, buen ecosistema de integración y prototipado; runtime más lento y empaquetado/despliegue más trabajo. A esta escala (dispositivos moderados, CRUD/órdenes) el rendimiento probablemente no sea el cuello de botella; es válido si el equipo es fuerte en Python.
  - **C++:** no recomendado para el backend/admin general salvo requisito específico de alto rendimiento/baja latencia, hardware/driver o procesamiento de vídeo. Añade complejidad, gestión de memoria y mantenimiento; el flujo es mayormente I/O/CRUD/comandos. C++ tendría sentido en recortes concretos (vídeo/display) si hace falta.
- **Agente:** Go recomendado por binario único y compilación cruzada; C#/.NET es natural en Windows y también corre en Ubuntu; C++ solo para necesidades low-level/display/vídeo. Núcleo común + adaptador por OS.
- **Base de datos:** PostgreSQL.
- **Cola:** respaldada en BD para simplicidad; Redis si alto rendimiento.
- **Almacenamiento:** S3-compatible + CDN.
- **Infra:** Docker Compose para piloto; Kubernetes/managed cloud si escala.
- **Auth:** OAuth2/OIDC o JWT con RBAC; MFA para admins.

**Recomendación según contexto**
- Mayoría Windows + equipo .NET: backend C#/ASP.NET Core, frontend React/TypeScript (o Blazor si quieren C# puro), agente C# en Windows y .NET/Go en Ubuntu.
- Enfoque plataforma/operaciones: backend Go, frontend TypeScript, agente Go.
- Equipo Python: FastAPI + frontend TypeScript, agente Python/Go.
- Evitar C++ en el backend salvo justificación técnica concreta.

**Productividad:** la habilidad del equipo pesa más que el lenguaje. Go brinda despliegue/concurrencia/binario único; Python, velocidad de desarrollo/ecosistema; C#, integración Windows/empresa/rendimiento. Elegir por ajuste, mantenimiento y equipo, no por moda.

## 4. Modelo de datos

Tablas/entidades clave:

- `clients`, `projects`, `sites`.
- `users`, `roles`, `permissions`, `memberships`.
- `devices`, `screens` (o unión `devices` con tipo), `device_groups`.
- `content_profiles`, `profile_overrides` (o config JSON por nivel).
- `content_versions`, `playlists`, `playlist_items`, `content_items`, `media`.
- `commands`, `command_results`, `command_targets`.
- `audit_logs`.
- `sync_states`, `sync_runs`.
- `kiosk_deployments`.

Campos importantes:

- `devices`: id, client_id, project_id, site_id, screen_id, name, os, arch, agent_version, resolution, token_hash, last_seen, status, metadata.
- `content_profiles`: id, nivel (client/project/site/screen/device), parent_id, config JSON, version.
- `content_versions`: id, profile_id/version, manifest, hash, status (draft/published/rolled_back).
- `commands`: id, type, payload, signature, targets, status, idempotency_key, created_by, ttl, attempts.
- `command_results`: command_id, device_id, status, exit_code, output, started_at, finished_at, error.

Regla: la configuración efectiva se resuelve por jerarquía; no se copia todo a cada dispositivo, se guarda el perfil/overrides y el dispositivo cachea el paquete.

## 5. API (contratos iniciales)

Autenticación:

- `POST /auth/login`, `POST /auth/refresh`.
- `POST /devices/enroll` (código/token).
- `POST /devices/:id/heartbeat`.

Tenancy/dispositivos:

- `GET/POST /clients`, `/projects`, `/sites`.
- `GET/POST/PATCH /devices`, `GET /devices/:id`.
- `POST /devices/:id/commands` (o cola central).

Contenido:

- `GET/POST /profiles`, `PATCH /profiles/:id`.
- `GET /profiles/:id/resolve` (interno/para player).
- `POST /content/versions`, `POST /content/versions/:id/publish`.
- `POST /content/rollout`, `POST /content/versions/:id/rollback`.

Comandos:

- `POST /commands`, `GET /commands/:id`.
- Agente: `GET /commands/next`, `POST /commands/:id/result`.
- `POST /commands/:id/cancel`.

Sync Shopify:

- `POST /sync/shopify`, `GET /sync/runs/:id`.

Kiosco SambaPOS:

- `GET /kiosk/deployments`, `POST /kiosk/deployments/:id/deploy`.
- `POST /kiosk/deployments/:id/config`, `POST /kiosk/deployments/:id/rollback`.
- `GET /kiosk/deployments/:id/status`.

Convenciones:

- Autenticación por bearer/JWT; tokens de dispositivo para agente/player.
- Idempotencia por header/clave en comandos y sincronizaciones.
- Pagination/filtering estándar; errores con código y mensaje.
- Versionado de API (`/v1`).
- No exponer secretos en respuestas.

## 6. Protocolo del agente

1. Enrolamiento: dispositivo presenta código/token; recibe token de dispositivo y perfil asignado.
2. Heartbeat periódico con métricas y estado.
3. Polling de comandos (o push opcional).
4. Ejecución de comandos permitidos; límites/timeouts.
5. Reporte de resultado y auditoría.
6. Actualización del agente/player con versión y rollback.
7. Reconexión con backoff y cola local cuando sea posible.

Consideraciones:

- Comunicación saliente TLS; sin puertos de entrada.
- Firma/hash de comandos y paquetes.
- Idempotencia por `command_id`.
- Bloqueos de seguridad (no reiniciar durante actualización crítica, etc.).
- Logs locales acumulados y reportados.

## 7. Algoritmos

Referencia `ALGORITHM.md`:

- resolución de contenido por jerarquía/overrides;
- reproducción/rotación;
- heartbeat/estado;
- ciclo de vida de comandos;
- publicación/rollout/rollback;
- sincronización Shopify;
- orquestación del kiosco;
- fallback/watchdog.

Incluir tests de casos límite: override inválido, playlist vacía, caché corrupta, comando duplicado, dispositivo offline, publicación parcial, sync con conflictos.

## 8. Integración con Kiosco SambaPOS

- El kiosco es una app satélite; el admin no duplica el menú ni procesa pagos.
- Despliegue/actualización del artefacto; configuración de entidad/departamento/tipo de ticket/comando/terminal.
- Estado/versión/salud por API o agente.
- Diagnóstico de impresión/ticket; evitar reenvío duplicado.
- Rollback de versión del kiosco.
- Definir si el admin solo orquesta o también consulta órdenes/impresión; si consulta, usar las APIs/middleware existentes y respetar permisos.

## 9. Integración opcional con Shopify

- Fetch/paginación/webhooks; límites de tasa y reintentos.
- Mapeo a `content_items`/`media`; transformación de idioma/moneda.
- Diff y publicación selectiva; respetar overrides manuales.
- Registro de ejecución, errores y conflictos.
- Shopify no es fuente de verdad salvo configuración explícita.

## 10. Seguridad

- TLS, OAuth2/OIDC o JWT con expiración/refresh; MFA para admins.
- RBAC por tenant/recurso; mínimo privilegio.
- Tokens de dispositivo con rotación/revocación.
- Firma de comandos/paquetes; validación de esquema/hash.
- Secretos en gestor; sin secretos en frontend/repositorio.
- Auditoría de acciones y cambios.
- RDP/SSH solo por VPN/ZTNA o jump host; claves/MFA; sin exposición pública.
- Parcheo, escaneos y gestión de vulnerabilidades.

## 11. Despliegue y operación

- Entornos: dev/staging/pilot/prod.
- Migraciones de BD versionadas; backup/restore probado.
- CDN para medios; caché con claves por versión/perfil.
- Despliegue del agente por OS; autoactualización y rollback.
- Player configurado en kiosco, autoarranque y watchdog.
- Monitoreo: dispositivos, comandos, publicaciones, sync, versiones.
- Ventanas de mantenimiento y políticas de rollout.

## 12. Testing/QA

**Regla obligatoria de sprint:** el set mínimo es **smoke, unit, integration y e2e**, todos
planificados, ejecutados y con evidencia; más DoR/DoD y UAT firmada antes de cerrar el sprint.
Detalle y checklist en `docs/delivery/README.md` y `AGENTS.md` (Sprint Gate).

- Smoke: rutas críticas (login, enrolamiento, heartbeat, publicar, comando, health, rollback).
- Unit: resolución de perfiles, fusión/overrides, idempotencia, ciclo de comandos.
- Integration: API/BD/colas/conectores y RLS.
- Contract: contratos de agente y conectores.
- E2E: enrollar -> asignar perfil -> publicar -> dispositivo actualiza -> comando -> rollback.
- Dispositivo: Windows y Ubuntu; navegadores en kiosco; offline/fallback.
- Carga: muchos dispositivos/heartbeats y comandos.
- Seguridad: tokens, firma, RBAC, intentos de commandos no autorizados.
- Pruebas de caída: API/CMS caída, CDN lenta, dispositivo offline.

## 13. Plan de implementación

Orden realista: agente mínimo antes que contenido/player.

- Fase 1: fundación + agente mínimo (multi-tenant, enrolamiento, heartbeat, métricas básicas,
  `screenshot`/`reboot`, privilegios/auditoría). Piloto 1–2 equipos.
- Fase 2: contenido/player (perfiles/overrides, URL/slides/mixto, caché atómica/fallback),
  con gate de versión mínima; piloto 2–3 equipos.
- Fase 3: kiosco SambaPOS (deploy/config/status/diagnóstico/rollback).
- Fase 4: optimización avanzada y expansión (perfiles con dry-run/verificación/rollback,
  Shopify opcional, VPN/ZTNA JIT, más dispositivos, observabilidad).

Cada fase con criterios de aceptación y despliegue en piloto antes de escalar. Ver
`V1_COMMAND_CATALOG_AND_ENROLLMENT.md` para comandos v1 y flujo de enrolamiento.

## 14. SO y dispositivos

Ver `OS_SUPPORT.md`. Consideraciones técnicas:

- Windows 11 preferido; Windows 10 con ESU/aislado si es unavoidable; 8.1 solo excepcional. Validar compatibilidad antes de prometer actualización a Windows 11.
- Linux: Ubuntu Server 24.04 LTS + LXQt + Chromium kiosk; Debian mínimo para más control; ChromeOS Flex para hardware antiguo. Revisar 64 bits, RAM, SSD y decodificación de vídeo por hardware; 32 bits puede impedir navegadores modernos.
- Agente: systemd (Linux) / servicio programado (Windows), heartbeat, polling de comandos, ejecución permitida y reporte. Ansible/Intune/WSUS para parcheos según SO.
- Acceso remoto: SSH/RDP solo por VPN/ZTNA o jump host, just-in-time, claves/MFA y auditoría; no por defecto.
- Piloto con Windows 10/11, 8.1 si es necesario y 1–2 Linux antes de escalar.

## 15. Riesgos técnicos y abiertos

- Variabilidad de OS/navegadores y privilegios de instalación; fin de soporte de Windows 10/8.1.
- Conectividad y latencia en sitios.
- Complejidad de overrides y compatibilidad de contenido.
- Seguridad del acceso remoto.
- Dependencias de SambaPOS/Shopify.
- Definir stack final, direcciones reales, volumen de dispositivos y políticas de comando.
