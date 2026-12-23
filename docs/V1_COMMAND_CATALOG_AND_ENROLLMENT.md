# Catálogo v1 de comandos y flujo de enrolamiento

Documento para bajar de abstracción y empezar el piloto. Principio: **el agente mínimo
viene antes que contenido/player**. No se debe publicar contenido ni controlar un player
real sin una versión mínima de agente/player compatible.

## 1. Principios

- Agente mínimo primero: enrolamiento, heartbeat, métricas básicas y comandos seguros.
- Comandos firmados, idempotentes, con TTL, allowlist y auditoría.
- Sin shell general en v1. Acción destructiva (reinicio) con política/aprobación segun
  caso.
- La API debe validar versiones mínimas de agente/player antes de publicar/desplegar
  contenido o comandos de player.
- Screenshot requiere sesion/display y permisos; en Wayland/headless puede no estar
  disponible. Fallback claro y reporte de error.
- Reboot puede dejar el dispositivo offline; el central debe esperar/recuperar y no
  reenviar duplicados.

## 2. Version gating

Cada dispositivo reporta `agent_version`, `player_version` (si existe), OS, arquitectura y
estado. El manifiesto de contenido incluye `min_agent_version` y `min_player_version`.

- La API rechaza o no enruta publicaciones a dispositivos con version menor.
- El rollout debe saltar/reportar incompatibles y permitir actualizar agente primero.
- Si el agente esta viejo, la accion recomendada es actualizar agente, no publicar
  contenido incompatible.
- v1 no necesita autoactualizacion agresiva; puede requerir aprobacion/ventana.
- Cada dispositivo reporta `capabilities`: mapa `{ "<método>": { "supported": bool } }`. El
  servidor no encola comandos no soportados y responde con error claro o sugiere actualizar agente.
- El estado de actualización del agente/player (`slot active/previous`, versión, `sha256`, último
  error) se reporta por heartbeat y por `/agent/updates/{updateId}/report`; el servidor puede ordenar
  `rollback` explicito y el agente nunca hace downgrade silencioso.
- Un `423 Locked` (lock de update/OS en curso) deja el comando `blocked` con `retryAfter`, no se
  pierde ni se duplica.

## 3. Flujo de enrolamiento

Prerrequisitos: acceso al central por HTTPS, codigo/token de un solo uso con TTL, y
instalador/bootstrap del agente (o agente ya instalado).

1. **Solicitud de enrolamiento:** el admin crea una solicitud/dispositivo sin asignar o
   con tenant/proyecto/sitio objetivos. Se genera un codigo/token **aleatorio** (nunca derivado de
   la identidad del equipo), de un solo uso, con TTL corto, hash en DB, `max_attempts` y rate limit
   por IP/dispositivo; el codigo no se reutiliza tras un pair/unpair.
2. **Bootstrap en el equipo:** el instalador/agente obtiene el codigo y la URL del central.
   Si no hay agente, instala la version minima; si ya existe, verifica/upgrades a la
   version minima (segun politica).
3. **Registro:** el agente envia metadata: hostname, OS/arquitectura, version de agente,
   version de player si existe, hardware, capacidad de display, red, etc. El central
   valida el codigo (TTL, un solo uso, alcance) y crea/el actualiza el dispositivo.
4. **Respuesta:** el central devuelve token de dispositivo, perfil inicial/default y
   version minima exigida. El agente guarda el token de forma segura.
5. **Heartbeat/telemetria:** el agente empieza a reportar estado, metricas basicas y
   versiones. El central marca online/stale/offline.
6. **Asignacion:** el admin asigna pantalla/perfil (o queda pendiente). El agente aplica
   configuracion segura/base (sin optimizaciones destructivas en v1) y verifica el
   player si existe.
7. **Confirmacion:** el dispositivo queda online/asignado; se registra auditoria. Si falla,
   se reintenta con backoff, se invalida el token/ codigo y se alerta.

Casos de error: codigo invalido/vencido/ya usado, version agente menor a minima, sin
conectividad, disco/permisos insuficientes, token invalido. No revelar secretos en logs.
El token debe rotarse/revocarse; el codigo no debe reutilizarse. En la API v1 la rotacion se
expone con `POST /v1/devices/{deviceId}/tokens/rotate` (revoca tokens activos y devuelve el
token nuevo una sola vez, con `ttlSeconds` opcional 300–31536000) y la revocacion con
`POST /v1/devices/{deviceId}/tokens/revoke`; ambas requieren `devices:write`, respetan
scope/cross-tenant (403 auditado `authz.denied`) y auditan `device.token.rotate` /
`device.token.revoke`.

## 4. Catálogo v1

### 4.1 Fase 1 — Agente mínimo (MVP)

| Comando | Proposito | Entrada | Salida/efecto | Notas |
|---|---|---|---|---|
| `heartbeat` / telemetria | Mantener estado y metricas basicas | Periodicidad del agente | Versiones, estado, CPU/RAM/disco, display, errores | No es comando remoto; evento periodico. Idempotente por latido. |
| `screenshot` | Capturar la pantalla actual | Opciones: ruta/calidad/formato; sin datos sensibles si es posible | Imagen/referencia y metadata; error si no hay display/permiso | Requiere sesion/display. Windows/Linux X11 tipico; Wayland/headless puede fallar. No leer contenido privado mas all de lo que la pantalla muestre. El agente sube el PNG con `POST /v1/screenshots?commandId=...` (deviceBearer, max 25 MiB, SHA-256) y el operador lo descarga con `GET /v1/screenshots/{id}` (`commands:read`, RLS/cross-tenant). |
| `reboot` | Reiniciar el equipo | Opciones: delay, motivo, flags segun SO | Aceptado/scheduled; luego offline/online | Requiere politica/aprobacion segun caso. Evitar durante actualizaciones criticas. Idempotente; esperar reconexion. |

Comandos no incluidos en v1: shell arbitrario, shutdown, cambios de red/firewall/usuarios,
optimizaciones destructivas, actualizaciones automagas. Se agregan en fases posteriores.

### 4.2 Fase 2 — Contenido + Player Kiosco

Estos comandos/operaciones requieren agente/player con version minima.

| Operacion | Proposito | Entrada | Salida/efecto | Notas |
|---|---|---|---|---|
| `start_player` | Iniciar/reanudar player | Perfil/URL/playlist o paquete | Player activo | Usar instancia/kiosco dedicado; evitar debugger/teclado remoto. |
| `restart_player` | Reiniciar player sin perder config | Opciones | Player activo o error | Util para bloqueos/fallos; preservar caché valida. |
| `load_content` | Aplicar paquete/URL/playlist | Manifiesto/hash, version | Contenido activo | Validar version minima, hash, caché atómica y fallback. |
| `get_player_state` | Consultar estado/diapositiva | Opciones | Estado, actual, errores | Puede ser telemetria en lugar de comando. |

No incluido en v1: optimizaciones avanzadas, actualizacion automatica agresiva, sync
Shopify completo, soporte remoto interactivo.

## 5. Estado/errores

- Estados de comando (canon): `CREATED`, `VALIDATED`, `SIGNED`, `QUEUED`, `DISPATCHED`,
  `ACKED`, `RUNNING`, `SUCCEEDED`, `FAILED`, `EXPIRED`, `CANCELLED`, `VERIFIED`.
  `DUPLICADO`/`EN_PROCESO` son respuestas, no estados de cola.
- `heartbeat` es evento periodico del agente, no un comando remoto.
- `screenshot`: success con referencia/metadata; failure sin display/permiso/driver.
- `reboot`: accepted/scheduled -> offline -> online; si no regresa, alerta y verificar
  acceso remoto/soporte. No reintentar automaticamente sin criterio.
- Idempotencia por `command_id`; reintentos con backoff; TTL; limite de intentos.
- `blocked`: comando aceptado pero retenido por un `423 Locked` (update de agente/player/OS o
  mantenimiento); se reintenta al liberar/expirar el lock. `423` no es fallo definitivo.
- Estado de despliegue del agente/player: `pending -> downloaded -> verified -> activated` o
  `failed -> rolled_back`; `safe_mode` tras 3 boots fallidos sin heartbeat/salud OK.
- Auditoria: quien/que/quando/dispositivo/resultado/evidencia.

## 6. Pruebas y criterio de hecho para el piloto

- Enrolamiento con codigo valido, invalido, vencido y reutilizado.
- Dispositivo con agente antiguo: publicacion/contenido rechazado o no enrutado.
- `screenshot` en Windows y Linux X11; caso Wayland/headless falla limpio.
- `reboot` en 2-3 equipos: reinicio, reconexion, idempotencia, ausencia de duplicados.
- Caida de red durante comando/heartbeat; recuperacion.
- Auditoria y version minima: no se publica contenido incompatible.
- Piloto 2-3 equipos antes de escalar.

## 7. Siguiente implementacion

1. Definir esquema de enrolamiento y endpoints (creacion de codigo, enroll, heartbeat,
   resultado de comando).
2. Implementar agente minimo para Windows/Linux con `screenshot` y `reboot`.
3. Implementar panel: solicitud de enrolamiento, lista de dispositivos, heartbeat/telemetria.
4. Validar con 2-3 equipos; solo luego desbloquear contenido/player y version minima.
5. Agregar comandos de player y publicacion cuando el agente/player cumplan version minima.
