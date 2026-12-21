# Windows: Session 0 vs Session 1 y Chrome Kiosk

Nota corta para el dev. El agente como servicio corre en Session 0 (no interactivo);
no puede mostrar UI ni capturar la sesión gráfica del usuario. Para screenshot/Chrome
kiosco se necesita un broker/helper en Session 1 y comunicación autenticada.

## 1. Modelo

- **Agente/servicio (Session 0):** heartbeat, comandos, telemetría, privilegios,
  reinicio, actualizaciones, configuración de SO. No lanza Chrome visible ni toca la
  pantalla del usuario.
- **Broker/UI en Session 1:** proceso/servicio por usuario o app de inicio que mantiene
  la sesión interactiva, lanza Chrome en kiosco y expone operaciones seguras (screenshot,
  estado, restart, cambio de perfil).
- **IPC autenticado:** named pipe con ACL, socket local con token, o HTTP local TLS; el
  agente Session 0 se autentica y autoriza por dispositivo/operación. No exponer IPC sin
  auth.
- **Chrome:** instancia/kiosco dedicada por pantalla/dispositivo, con `--user-data-dir`
  aislado. El broker lo lanza/controla y lo recicla según política.

## 2. Flags/ajustes de Chrome (Windows)

- `--kiosk`
- `--user-data-dir=C:\...\kiosk-<screen-or-device>` (aislar por pantalla/dispositivo)
- `--window-position=...` calculado dinámicamente por `Screen.AllScreens`/monitores,
  incluyendo DPI 150% y posiciones negativas/multi-monitor
- `--autoplay-policy=no-user-gesture-required` para vídeo/autostart
- `--no-first-run`, `--disable-features`/banderas para suprimir crash bubble, traducción,
  actualizaciones de componente/navegador a media jornada (según política y versión)
- `--force-device-scale-factor` solo si se necesita forzar escala; validar con DPI 150%
  y multi-monitor; preferible respetar Windows DPI y ajustar ventana.
- Reciclaje nocturno/por tiempo: cerrar Chrome, limpiar perfil/caché según política,
  volver a lanzar; evitar perfiles corruptos.
- Versión de Chrome/Edge y actualizaciones: decidir si se actualiza en ventana o se
  fija; el bootstrapper/agente debe verificar versión y flags.

## 3. Screenshot

- El broker en Session 1 captura la pantalla/ventana (UI automation, PrintScreen, API de
  captura) y devuelve imagen/metadata al agente por IPC.
- El agente en Session 0 no debe intentar capturar directamente. Si no hay sesión
  interactiva o el usuario no está logueado, screenshot falla limpio.
- Restringir qué se captura/metadatos; no exfiltrar datos sensibles más allá de la
  pantalla; auditoría.
- Alternativa: no screenshot en Session 0; usar telemetría/estado del player y logs.

## 4. IPC y seguridad

- Named pipe con ACL por SID del servicio/usuario; o loopback TLS + token de dispositivo.
- Autorización por operación (screenshot, restart, start/stop player), no shell general.
- Nunca pasar comandos del central a un shell interactivo; allowlist.
- Logs sin secretos; límites de tamaño; rotación.
- Si el broker cae, el agente reporta y puede reintentar; el player/Chrome puede seguir
  reproduciendo.

## 5. Arranque y reciclado

- Chrome/kiosco en sesión de usuario (Startup/Task Scheduler “al iniciar sesión” o
  integración con Assigned Access/shell custom), no como servicio Session 0.
- Broker/servicio de apoyo en Session 1; el agente Session 0 lo coordina.
- Watchdog del broker/Chrome: reiniciar instancia, reciclar perfil si necesario; no
  matar todo el equipo por un fallo de Chrome.
- Reciclaje nocturno: cerrar Chrome, limpiar caché/perfil según política, reiniciar;
  validar que no afecte reproducción ni contenido.

## 6. Pruebas

- VM Windows limpia, usuario de soporte y usuario kiosco.
- Arranque reiniciado: servicio/agentes y broker/Chrome levantan solos.
- Screenshot con sesión activa y sin sesión (fallo limpio).
- Multi-monitor y DPI 150%: ventana/posición/escala correctos.
- Chrome actualización/crash/reciclaje: el player sigue operando o recupera.
- RDP/RustDesk/SSH sobre Tailscale independiente del player.
