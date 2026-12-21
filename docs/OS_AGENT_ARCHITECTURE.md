# Arquitectura de gestión de sistemas operativos y agentes

## 1. Decisión recomendada

Para este proyecto, no hace falta complicar con Linux headless como opción principal para las pantallas. Usar **Lubuntu o Linux Mint con escritorio ligero**, navegador en kiosco y un agente de gestión. El headless solo tendría sentido para un servidor central de contenido, si se necesita, y no para el player que debe mostrar la pantalla.

El control se hace por **agente en cada equipo**, no por SSH/RDP abierto. SSH/RDP quedan para soporte remoto por VPN/ZTNA, just-in-time y auditado.

## 2. Principios

- **Agent-first:** el agente establece salida saliente HTTPS hacia el panel; no se abren puertos de entrada en los dispositivos.
- **Plano de control separado del plano de datos:** el panel órdena; el contenido/media se sirve por CDN/almacenamiento; el player reproduce.
- **Protocolo normalizado + adaptadores por OS:** el panel no conoce los detalles de Windows/Ubuntu; el agente traduce comandos comunes a interfaces nativas.
- **Mínimo privilegio:** comandos permitidos, sin shell general por defecto; auditoría y firma/idempotencia.
- **Soporte separado:** acceso remoto interactivo solo cuando se necesite, con aprobación y registro.

## 3. Componentes

- **Plano de control central:** API/admin, autenticación/tenants, inventario de dispositivos, perfiles, cola de comandos, telemetría, auditoría, rollout/rollback.
- **Plano de contenido:** almacenamiento de objetos/CDN, API de contenido, player.
- **Agente:** servicio en cada equipo; núcleo portable + adaptador de OS; heartbeat, polling de comandos, ejecución, reporte, actualización/rollback del propio agente.
- **Soporte remoto:** SSH/RDP por VPN/ZTNA, cuentas restringidas, claves/MFA, acceso just-in-time, auditoría.

```text
Admin/Operadores
   | HTTPS
API Central ---> Cola de comandos ---> Agentes (outbound HTTPS)
   |                                   |
   +-> Contenedor/CDN de contenido     v
   |                              Dispositivo/Player
   +-> Conector Kiosco SambaPOS
   +-> Conector Shopify (opcional)
```

### Qué corre dónde

| Componente | Dónde corre | Función |
|---|---|---|
| App central (API + panel web) | Servidor/nube | Tenants, inventario, perfiles, cola de comandos, telemetría, auditoría, rollout |
| Agente/middleware | Cada equipo (servicio Windows o systemd) | Heartbeat, polling/ejecución de comandos, configuración local de display/player, actualización/rollback |
| Contenido/CDN | Servidor/nube | Medios y manifiestos; opcionalmente API de contenido |
| Player | Cada equipo (navegador kiosco) | Reproduce el contenido asignado |
| Soporte remoto | Equipo/central | SSH/RDP por VPN/ZTNA, just-in-time y auditado |

El backend no corre completo en cada equipo: corre un agente liviano. La app central es el controlador/orquestador; los agentes ejecutan y reportan. Ese es el modelo “un central que controla muchos”, no un backend completo replicado en cada dispositivo.

C# puede usarse para la API central y/o el agente; no obliga para el frontend. Para el panel web, React/TypeScript es una opción común; Blazor si se quiere C# end-to-end. La clave es separar responsabilidades y contratos, no forzar un lenguaje en todas las capas.

## 4. Protocolo del agente

1. **Enrolamiento:** dispositivo presenta código/token; recibe token de dispositivo y perfil asignado.
2. **Heartbeat:** estado, versión de agente/OS/player, métricas básicas, diapositiva actual, errores.
3. **Polling de comandos:** el agente pide comandos pendientes; el panel puede empujar por push si se necesita baja latencia.
4. **Ejecución:** solo comandos permitidos, con timeout, límites y validación de parámetros.
5. **Reporte:** resultado, código de salida, mensajes/logs truncados, duración.
6. **Idempotencia:** `command_id` único; reintentos sin duplicar efectos.
7. **Firma/integridad:** comandos y paquetes firmados/haseados; verificación antes de aplicar.
8. **Actualización del agente:** rollout por grupos, verificación y rollback.

Comandos iniciales recomendados (pocos y bien definidos):

- `telemetry` / heartbeat.
- `refresh_content`.
- `restart_player` o `restart_service`.
- `reboot`.
- `set_display_config` (resolución, rotación, layout; según OS).
- `update_artifact` / `rollback_artifact`.
- `diagnostics`.

Es mejor empezar con estos que intentar un API de escritorio general.

## 4.1 Motor del agente: target-state, reconciliación, locks y self-update

Referencias de patrón: [`spikes/balena-supervisor.md`](./spikes/balena-supervisor.md) (target-state,
apply serializado, update locks, healthcheck, API local) y [`spikes/tomorrowos.md`](./spikes/tomorrowos.md)
(manifiesto, slots `active`/`previous`, rollback). No se copia código de esos repos; se reescriben
los patrones en Go/PostgreSQL con nuestras garantías.

### 4.1.1 Dos estados, no una cola de órdenes

- **Estado deseado (target state):** documento versionado y firmado por el servidor
  (`GET /device/desired-state`), con `deviceId`, `revision` monótona, `issuedAt`, `expiresAt`,
  `config` (display/energía/red/perfil de optimización), `content` (versión, manifiesto, `sha256`),
  `player` (versión, URL, entry, `sha256`), `agentUpdate` (versión, URL, `sha256`, firma, `keyId`,
  `minAgentVersion`) y `locks`/ventana de mantenimiento. Se valida con JSON Schema + firma Ed25519
  sobre JSON canónico.
- **Estado actual (current state):** lo que el agente observa y aplica localmente. Se reporta por
  diff (`POST /device/state`), no se envía completo en cada latido.
- **El comando firmado sigue siendo el mecanismo de acciones puntuales** (screenshot, reboot,
  refresh). El target state es la configuración convergente; no sustituye al outbox de comandos.
- El agente persiste el último target válido en SQLite. Al arrancar sin red, aplica/verifica ese
  target y sigue operando; cuando vuelve la red, hace poll con `If-None-Match` (`ETag`), acepta
  `304` y solo reconcilia si cambió `revision`.

### 4.1.2 Poll, jitter y backoff

- Intervalo base configurable (p. ej. 15–60 s) + **jitter aleatorio** (0–30 s) por dispositivo para
  no sincronizar la flota.
- Fallo de red/HTTP: backoff exponencial con tope (p. ej. `min(intervalo, 5s × 2^n)`), con
  `Retry-After` del servidor si existe; al éxito se resetea.
- Fallo de apply: backoff exponencial propio (`500 ms × 2^failedUpdates`, tope = intervalo de poll)
  y contador `failedUpdates` persistido; se resetea al converger o al recibir un target nuevo.
- Push/WebSocket es opcional para baja latencia; el polling sigue como fallback. Un `304` no es error.

### 4.1.3 Reconciliación (apply) serializada y cancelable

- Un solo `reconcile` por dispositivo a la vez (mutex local + lease en DB). Un target nuevo cancela
  el apply en curso con `context.Context` (`AbortSignal` en balena) y programa otro.
- El apply calcula un diff `current` vs `target` y produce pasos **idempotentes** con timeout
  (`noop`, `download`, `verify`, `install`, `switchSlot`, `reloadPlayer`, `applyConfig`, `reboot`).
- Acciones de usuario (restart de player, rollback, purge) tienen prioridad alta y cancelan un apply
  normal en curso, pero nunca dos applies simultáneos.
- Cada paso escribe su resultado en el journal SQLite **antes** de tener efecto externo; si el
  proceso muere, al reiniciar se reconcilia sin repetir efectos (p. ej. no re-rebootear).
- Estados reportados: `applying`, `applied`, `failed`, `rolled_back`, `blocked` (lock), `safe_mode`.
  `update_pending`, `update_failed`, `update_downloaded` se derivan de estos; no se confunden con el
  estado online/stale/offline del dispositivo.

### 4.1.4 Update locks

- Un lock indica que una operación incompatible está en curso. Tabla `device_update_locks` en
  PostgreSQL + archivo/lease local en el agente.
- Ámbitos (`scope`): `agent`, `player`, `content`, `os`, `maintenance`. Cada lock tiene
  `reason`, `locked_by` (usuario/servidor/agente), `locked_at`, `expires_at` y `released_at`.
- Operaciones como `reboot`, `update_agent`, `update_player`, `update_content`, `purge` consultan
  los locks (locales y del target). Si hay conflicto: `423 Locked` con `reason` y `retryAfter`; el
  comando no se pierde, queda `blocked` con TTL.
- Adquisición en orden determinista (`device_id`, `scope`) y TTL con heartbeat para que un agente
  caído no deje locks huérfanos. `force`/`lockOverride` solo para admin autorizado y auditado.
- Si el lock es de actualización del SO (u otra ventana de mantenimiento), el agente no reinicia
  aunque tenga un `reboot` pendiente; reintenta con backoff cuando expira.
- Semántica HTTP: `423` para lock, `202` para comando encolado, `204` si no hay cambios.

### 4.1.5 Self-update, boot loop y rollback

- **Slots A/B**: `active` y `previous` por componente (`agent`, `player`, `content` bundle). La
  descarga va a `.part`, se verifica `sha256` + firma Ed25519 + `keyId`, se extrae con límites
  (entradas, bytes, sin symlinks, sin `..`, allowlist de extensiones) en el slot inactivo y se
  marca `pending`.
- **Activación**: cambiar slot + reiniciar componente + health check (proceso vivo, player
  renderizando/proof-of-play reciente, heartbeat OK). Si pasa, se promueve a `active`; si falla, se
  vuelve a `previous` y se reporta `rolled_back`.
- **Anti-downgrade**: se rechazan versiones menores salvo `action: rollback` explícito firmado por
  el servidor. `minAgentVersion`/`minPlayerVersion` bloquean manifiestos incompatibles.
- **Boot loop**: el agente cuenta `boot_count` y `last_successful_boot_at` en SQLite/DB. Tras N
  (p. ej. 3) arranques sin heartbeat/salud OK, entra en `safe_mode`: no aplica updates automáticos,
  mantiene el player en la última versión buena y reporta para intervención.
- **Watchdog**: el healthcheck local (`GET /healthz`) verifica target fresco, apply no trabado,
  player vivo, disco/espacio y conectividad. Si el watchdog del servicio ve fallos repetidos,
  reinicia el agente; si está en `safe_mode`, solo reporta.
- El rollback del **agente** es nuestro (no se delega al SO del cliente). El agente se actualiza
  con el mismo mecanismo que el player, en una ventana sin locks críticos.

### 4.1.6 Reporte de estado y heartbeat

- **Heartbeat liviano** (cada 15–30 s): `deviceId`, `bootId`, `uptime`, `agentVersion`,
  `playerVersion`, `appliedRevision`, `playerHealth`, `capabilities`, `lockStatus` y errores
  recientes. Es la señal de `online/stale/offline` con el sweeper del servidor.
- **Reporte de estado por diff** (máx. cada 10 s o ante cambio): solo cambios contra el último
  reporte confirmado; métricas (CPU/RAM/disco/temperatura) cada 5 min o por cambio significativo.
- Cachear el último reporte confirmado en disco para no reenviar todo tras reiniciar. Coalescer
  cambios que llegan mientras un reporte está en vuelo y respetar `Retry-After`.
- `capabilities` es un mapa `{ "<método>": { "supported": bool } }`; el servidor no despacha
  comandos que el dispositivo/versión no soporta.

### 4.1.7 API local y persistencia

- API HTTP local bind a `127.0.0.1` y, si se habilita, a la IP Tailscale; nunca `0.0.0.0`/LAN por
  defecto. Token local rotativo con scopes (`health`, `diagnostics`, `player`, `update`), sin bypass
  de auth por “modo local”.
- Endpoints mínimos: `GET /healthz`, `GET /state`, `POST /reconcile`, `POST /player/restart`,
  `POST /screenshot`, `GET /logs?tail=N`. Es diagnóstico/control directo; la fuente de verdad sigue
  siendo el servidor.
- Persistencia local SQLite (WAL, `busy_timeout`, migraciones embebidas idempotentes): config,
  tokens (hash), último target y su `revision`/`sha256`, journal de comandos (`PRE_REBOOT`), journal de
  apply, `boot_count`, último reporte y locks locales. Si una migración queda bloqueada, se resetea
  el lock de migración al arrancar.

### 4.1.8 Contratos y esquema

- OpenAPI: `GET /device/desired-state` (ETag/304), `POST /device/state` (diff), heartbeat extendido,
  `/agent/updates` con manifiesto firmado y `action`, y `POST /agent/updates/{updateId}/report`.
- PostgreSQL: `device_desired_states`, `device_deployments` (slots), `device_update_locks`,
  `agent_update_targets`, `agent_updates` ampliado y columnas de capabilities/boot/safe_mode en
  `devices`. Ver `db/schema.postgres.sql`.
- Pruebas obligatorias: 304 sin cambios, target vencido/firma inválida, caída de red durante apply,
  reboot a mitad de update, lock `423` y liberación por TTL, rollback por health check fallido,
  3 boots fallidos → `safe_mode`, dos applies concurrentes y comando duplicado.

## 5. Adaptadores por sistema operativo

### Windows

- **Ejecución:** servicio de Windows (cuenta de servicio), no una sesión de usuario interactiva.
- **Consultas:** CIM/WMI, Event Log, contadores de rendimiento, estado de servicios/procesos, discos/red.
- **Acciones:** reinicio/apagado, control de servicios/procesos, tareas programadas, configuración de pantalla (API de display/WMI según caso), instalación/actualización de artefactos, diagnóstico.
- **Actualizaciones:** WSUS/Intune/SCCM si existen; el agente para artefactos/app y rollback.
- **Acceso remoto:** WinRM/RDP solo por VPN/ZTNA para soporte; no para operación diaria. El agente cubre el día a día.
- Nota: no depender de WinRM para todo; usar la API local a través del servicio.

### Ubuntu / Lubuntu / Linux Mint

- **Ejecución:** servicio systemd (system y/o user) para el agente y el player/autostart.
- **Consultas:** `systemctl`, `journalctl`, CPU/memoria/disco, red, hardware, estado del navegador/player.
- **Acciones:** `systemctl` (restart/reboot), configuración de display según compositor (X11 `xrandr`; Wayland según compositor/API), actualización/rollback de artefactos, paquetes del SO con apt/unattended-upgrades.
- **Display:** probar X11 vs Wayland; Lubuntu/Mint pueden cambiar según versión/compositor. La configuración de pantalla debe ser por perfil y validarse.
- **Acceso remoto:** SSH por VPN/ZTNA, claves, sin login root, JIT; no exponer a Internet. No usar SSH para operar todo el día.
- **Player:** navegador en `--kiosk` en sesión de usuario/autoarranque; watchdog y reinicio automático.

## 6. Desarrollo y stack

- **Agente:** Go es una opción práctica (binario único, compila para Windows/Linux, servicio systemd/Windows). Alternativas: C# para Windows + Node/Go para Linux, o TypeScript si el equipo ya lo domina, con cuidado del empaquetado de servicio/systemd. La clave es tener un núcleo común y un adaptador por OS, no duplicar la lógica.
- **API central:** usar el stack del proyecto (Node/TypeScript o Python) con PostgreSQL, cola de comandos y almacenamiento de objetos/CDN.
- **Agente:** módulos de núcleo (autenticación, heartbeat, comandos, logging, config), adaptador de OS, handlers de comandos, actualizador/rollback, telemetría.
- **Empaquetado:** instalador/servicio en Windows; paquete/script + unidad systemd en Linux; autoactualización firmada y rollback.
- **Pruebas:** comandos en ambos OS, comando duplicado, dispositivo offline, reinicio durante actualización, configuración de pantalla, vídeo, múltiples salidas, caída de red y rollback.
- **Piloto:** 1 Lubuntu/Mint + 2 Windows; validar heartbeat, refresh, restart player, reboot, display config, diagnóstico y update/rollback. Luego expandir comandos y flota.

## 7. Seguridad y operación

- TLS, tokens de dispositivo con rotación/revocación, comandos firmados, RBAC/MFA para usuarios.
- Mínimo privilegio donde sea posible; el agente no ejecuta comandos arbitrarios por defecto. El control completo se expone mediante una lista blanca de operaciones y, si se requiere acceso interactivo, un canal de soporte separado, just-in-time y auditado.
- Auditoría de comandos, resultados y cambios de configuración.
- SSH/RDP solo por VPN/ZTNA, just-in-time, claves/MFA, sin exposición pública.
- Parcheo de SO y agente; monitoreo de versión, fallos y desincronización; ventanas de mantenimiento.
- Secretos en gestor de secretos; sin secretos en el frontend/repositorio.

## 8. Qué evitar

- Construir un escritorio remoto general por defecto.
- Exponer SSH/RDP a Internet.
- Dar shell general al agente.
- Depender de una sola API de OS si hay variantes (X11/Wayland, Windows versions, Intune/WSUS disponibles o no).
- Complejizar con headless para el player cuando un escritorio ligero + kiosco resuelve.

## 9. Control completo del SO sin convertir al agente en un shell general

El requerimiento de controlar todas las configuraciones del SO es válido: display, energía, servicios, red, firewall, usuarios/grupos, actualizaciones, instalación de artefactos, logs, etc. Muchas requieren privilegio administrativo/root. La clave es dar ese control mediante operaciones definidas y auditables, no una shell arbitraria por defecto.

Modelo recomendado:

1. **Privilegio adecuado al servicio:** el agente corre como servicio con la cuenta/privilegios necesarios (Windows service dedicado/SYSTEM solo si justificado; Linux systemd con root o capacidades específicas). Separa el agente de gestión del player/sesión de usuario cuando sea posible.
2. **Lista blanca de comandos y validación de parámetros:** cada comando declara qué configura, qué privilegio requiere y sus límites. El agente valida contexto (dispositivo, tenant, proyecto) y política antes de ejecutar.
3. **Operaciones de alto riesgo con control:** reinicio, actualización de SO/agente, cambios de red/firewall/usuarios pueden requerir aprobación, ventana o límites. No todo debe ejecutarse sin revisión.
4. **Helper privilegiado acotado:** si una operación es compleja, un helper pequeño expone solo esa operación; el agente no necesita ser root para todo. En Linux, polkit/sudo para comandos específicos; en Windows, cuenta/servicio con los derechos mínimos para la tarea.
5. **Comandos firmados y auditados:** firma/integridad desde el central, idempotencia, TTL, límites de tasa y auditoría previa/durante/posterior. Registrar antes/después y diff de configuración cuando aplique.
6. **Acceso interactivo separado:** si se necesita control total/manual, use un canal de soporte (SSH/RDP por VPN/ZTNA) just-in-time, aprobado, con MFA, límite de tiempo y auditoría; o una sesión del agente con registro. No lo dejes como comando normal del día a día.
7. **Actualización y rollback del agente:** firmado, por grupos, con verificación y rollback. Un agente con mucho privilegio es un objetivo crítico; protege su token, código y canal de actualización.
8. **Detección de drift/monitoreo:** alertar cambios no autorizados, configuración inusual, fallos de servicio y uso de comandos sensibles. Revisar logs.

En la práctica: el admin puede configurar todo lo soportado mediante comandos tipados; si aparece una funcionalidad nueva, se agrega un comando/adaptador, no se abre una shell general. Si el cliente exige control arbitrario total, el agente puede ejecutar comandos, pero entonces el riesgo de seguridad y la responsabilidad aumentan; conviene un modo separado, aprobado y auditado.

Windows: servicio con cuenta adecuada, CIM/WMI/PowerShell para tareas específicas, evitando PowerShell no restringido para todo; actualizaciones por WSUS/Intune/SCCM o agente. Linux: systemd, polkit/sudo para operaciones puntuales, D-Bus donde aplique, apt/unattended-upgrades; evitar root innecesario y shell general. Prueba los límites de privilegio, comandos denegados, aprobaciones, auditoría y rollback.

## 10. Optimización y perfiles por dispositivo

El agente también debe poder aplicar perfiles de optimización: servicios/tareas no necesarias, aplicaciones basura de lista permitida, autostart, energía/pantalla (signage always-on vs laptop), swap/zram/pagefile, límites de recursos del player, limpieza de cachés/logs con retención y políticas de actualización. Deben ser curados, medibles y reversibles, con dry-run/impacto, aprobación para acciones destructivas, verificación y rollback. No deshabilitar seguridad/actualizaciones críticas ni componentes requeridos; la optimización de RAM es reducir carga en segundo plano y monitorear fugas, no “limpiadores” mágicos.

Detalle, esquema de perfil, flujo y ejemplos por OS en `OPTIMIZATION_PROFILES.md`.

## 12. Bootstrapper desatendido y acceso remoto

El instalador/bootstrap puede automatizar usuario, Tailscale, SSH y escritorio remoto en
Windows/Linux, pero debe ser idempotente, sin secretos hardcodeados y con verificación.
El tráfico remoto entra solo por Tailscale; SSH/RDP no se exponen públicos. RDP Wrapper es
un parche no soportado de `termsrv.dll`/`rdpwrap.ini` y puede romperse con Windows Update;
usar RDP nativo (Pro/Enterprise), RustDesk/VNC o alternativas, y mantener SSH/Tailscale
como respaldo. En Linux, xrdp para RDP, x11vnc/RustDesk/WayVNC para pantalla física según
X11/Wayland. Verificar usuarios/grupos, `tailscale status`/IP 100.x, servicio SSH, puerto
de escritorio remoto y login de prueba; probar reinicio/actualización/fallo de capa gráfica.

Detalle, comandos de verificación, riesgos y pruebas en `UNATTENDED_BOOTSTRAP_REMOTE_ACCESS.md`.

## 11. Agente en partes y modos de reproductor

Sí, conviene separar responsabilidades; puede ser un binario/servicio con módulos, pero mejor procesos/servicios independientes para el player:

1. **Bootstrap/instalador y dependencias:** enrolar dispositivo, descargar/instalar navegador (Chrome/Chromium/Edge según SO), codecs/fuentes, artefactos del player, servicio/autoarranque, configuración base del SO y actualización/rollback del propio agente.
2. **Agente de control del SO:** heartbeat, polling/ejecución de comandos, servicios, display, energía, red, actualizaciones, telemetría y auditoría.
3. **Reproductor/player:** navegador en kiosco o player ligero; carga contenido, reproduce slides/URL, transiciones, caché, watchdog y reporte de la diapositiva actual.

Recomendación: agente y player como procesos/servicios separados; el agente controla el player localmente (API/socket/CLI) y reinicia/verifica. Así una actualización del agente o el SO no necesariamente apaga la pantalla. El instalador es la parte de bootstrap del agente.

**Modos de contenido**
- **URL:** el navegador carga una página generada/publicada por el CMS. Buena para diseño HTML dinámico; depende del servidor/CMS y requiere caché/fallback.
- **Slides:** playlist de imágenes, vídeos y URLs con duración/transiciones; el player las muestra. Ideal para signage simple; permite caché local y puede incluir páginas URL como slide.
- **Mixto:** slides para imágenes/vídeo y pantalla completa URL para contenido dinámico/interactivo. El perfil define el modo y la secuencia.
- **Imágenes como slides:** sí; se suben al CMS/almacenamiento, se ordenan con duraciones/transiciones y el player las descarga/cachea. Pueden llevar overlay/texto y vídeo.

**Control**
- El central asigna perfil/URL/playlist por pantalla; el agente/player descarga y aplica. Comandos para cambiar ahora/siguiente, refrescar, reiniciar, programar y verificar; reporte de diapositiva actual.
- No controlar Chrome por debugger/teclado; usar perfil kiosco, flags y una instancia dedicada; el agente gestiona proceso/versión.
- Contenido de confianza; CSP/caché/fallback. Si se carga una URL, esa página puede ejecutar JS; confía en el CMS. Slides locales reducen superficie.
- Versionar navegador, agente y contenido; rollback y verificación de codecs/decodificación.
