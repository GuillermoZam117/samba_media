# SO y gestión de dispositivos

## 1. Panorama Windows

Se espera que ~90% de los equipos sean Windows 10/11 y quizá algunos 8.1. Es un escenario operativo plausible, pero con implicaciones de soporte y seguridad:

- **Windows 11:** recomendado cuando el hardware es compatible (TPM 2.0, Secure Boot, CPU soportada, RAM/disco mínimos). Es la versión con soporte actual.
- **Windows 10:** salió de soporte estándar en octubre de 2025; puede haber programas de extensión (ESU) para algunos escenarios. Si se usa, planear actualización y, como mínimo, red aislada/segmentada, parcheo crítico y monitoreo. No asumir soporte permanente.
- **Windows 8.1:** soporte terminado en enero de 2023. Riesgo alto; debe excepcional. Priorizar reemplazo/actualización; si no es posible, aislar, limitar funcionalidad y planificar salida.
- Muchos equipos antiguos no son compatibles con Windows 11. Revisar compatibilidad antes de prometer actualización; si no aplica, evaluar Linux ligero o ChromeOS Flex.

### Modo kiosco Windows

- Assigned Access / Shell Launcher o navegador en kiosco (Edge/Chrome).
- Autoarranque, inicio automático del navegador, pantalla completa.
- Deshacer/suspender según uso; configuración de energía y pantalla.
- Actualizaciones en ventana; evitar reinicios durante horario de operación.
- Cuenta local de trabajo restringida; evitar admin diario.
- RDP solo por VPN/ZTNA o herramienta de soporte, no expuesto a Internet.

### Gestión Windows

- Si existe: Microsoft Intune/SCCM/WSUS para parcheos y configuración.
- Si no: agente propio + PowerShell/WinRM por VPN; o herramienta de gestión de flota.
- Reinicio, despliegue de app/artefacto, configuración, estado y diagnóstico.
- RDP/SSH por VPN con cuentas restringidas, claves/MFA y auditoría.

## 2. Linux ligero para digital media

Opciones, de más recomendable a menos para este caso:

| Opción | Cuándo | Notas |
|---|---|---|
| **Ubuntu Server LTS 24.04 + LXQt + Chromium kiosk** | Equipos PC existentes si quieres base mínima y automatizar todo | LTS, paquetes, superficie menor que Ubuntu Desktop; buena base para agente/systemd. No es obligatorio; es una opción |
| **Lubuntu (LXQt) / Xubuntu (XFCE) / Linux Mint Xfce** | Quieres escritorio ligero y configuración más cómoda para montaje inicial | Más amigable que Server; sigue siendo ligero. Buena opción para kiosco con navegador en `--kiosk` |
| **Debian 12/13 + XFCE/LXQt/Openbox + Chromium** | Hardware más viejo o control total | Muy ligero y estable; más manual |
| **ChromeOS Flex** | Hardware antiguo y quieres kiosco/gestión simplificada | Buena compatibilidad en algunos equipos; menos control y dependencia de Google/verificación |
| **OS de signage propio/BrightSign** | Se compra hardware de signage | Rendimiento/estabilidad/control físico; no es para PCs existentes |

Sí: hay distros ligeras con desktop que sirven. Lubuntu, Xubuntu, Linux Mint Xfce y Debian con XFCE/LXQt son opciones válidas. Ubuntu Server no es la única vía; es útil si prefieres mínimo y automatizas el escritorio/player, pero si necesitas configuración visual/cómoda, un escritorio ligero es perfectamente viable. Para producción, lo importante es el kiosco, el autoarranque, el watchdog y el agente, no el escritorio en sí.

Para este proyecto, la opción principal es **Lubuntu o Linux Mint con escritorio ligero**, no Linux headless para el player. El headless solo tendría sentido para un servidor central de contenido, si se necesita. La arquitectura de control por agente está en `OS_AGENT_ARCHITECTURE.md`.

Evitar escritorios completos pesados (GNOME/KDE) en equipos de poca RAM.

### Lubuntu vs Linux Mint y hardware

- Referencias aproximadas, en reposo y sin navegador; varían por versión, servicios y paquetes.
  - Lubuntu (LXQt): ~0.5–0.9 GB RAM.
  - Linux Mint Cinnamon: ~1.2–1.8 GB; Mint Xfce/MATE suele quedar más cerca, ~0.8–1.2 GB.
  - Con Chromium/Edge abriendo contenido/vídeo, el navegador domina: ~0.5–2 GB o más según pestañas, vídeo y resolución.
- Para mini PCs con Celeron (N100/N200) o Ryzen, 4 GB es un mínimo práctico y 8 GB es más cómodo; SSD recomendado. 1080p suele ir bien con GPU integrada; 4K, múltiples salidas o vídeo exigente dependen de la GPU/decodificación.
- Verifica decodificación de vídeo por hardware (VA-API/VDPAU) y compatibilidad del navegador. Una tarjeta dedicada solo hace falta si hay 4K pesado, múltiples monitores o cargas gráficas; no es automático.

### Headless y servidor web

Primero definir el modelo, porque “headless” puede significar cosas distintas:

1. **Sin teclado/mouse pero con pantalla conectada:** lo más simple para un player. Lubuntu/Xubuntu con auto-login, navegador en `--kiosk`, sin escritorio visible, watchdog y agente. No es realmente headless, pero queda operativo.
2. **Servidor headless que solo sirve contenido:** Ubuntu Server/Debian mínimo con nginx/Caddy y API; las pantallas son clientes aparte (otros PCs, Raspberry Pi, TV con navegador). El servidor no necesita GPU/escritorio; sirve el menú, manifiesto y estado. Cada cliente pide su perfil/pantalla.
3. **Player headless que sí debe sacar imagen a una pantalla:** necesita un servidor de display y salida. Puede ser Xorg/Wayland con un adaptador/plug HDMI falso (EDID emulator) para que la GPU vea una pantalla, o una pantalla virtual (Xvfb/Wayland headless) si solo se necesita renderizar/streaming, no salida física. Un servidor web por sí solo no muestra nada; algo debe renderizar y enviar a la salida.

Configuración típica del servidor web:

- nginx/Caddy estático + API; TLS, caché correcta por versión/perfil, compresión y cabeceras de caché.
- Servir el manifiesto/contenido por pantalla; el cliente pide su perfil y contenido; fallback a última versión buena.
- Si hay comandos en tiempo real, websocket/polling corto; si no, polling simple.
- Health checks, logs y métricas; firewall sin exposición innecesaria a Internet; SSH/VPN para administración.
- Para varias pantallas, un servidor puede atender muchos clientes; prefiere un player/instancia por pantalla para aislar fallos. Un mismo PC con 3 salidas es un punto de fallo único para las tres.

### Requisitos prácticos

- CPU 64 bits; 2 GB RAM mínimo, 4 GB recomendado para vídeo/4K; SSD.
- GPU con decodificación de vídeo por hardware (VA-API) si hay vídeo; verificar compatibilidad del navegador.
- Red estable; NTP; firewall; discos/espacio para caché y actualizaciones.
- Si el hardware es de 32 bits, los navegadores modernos pueden no soportarlo: verificar antes. Es un factor limitante importante en equipos de 8.1.
- 1080p suele ser fácil; 4K requiere más CPU/GPU/RAM y buen transporte de vídeo.

### Configuración recomendada

- Instalación mínima, sin servicios innecesarios; LTS.
- Sesión ligera (LXQt/XFCE/Openbox) y navegador en `--kiosk`.
- Autoarranque del navegador/sesión mediante systemd/lightdm/gdm según caso.
- Resolución/rotación configurados por dispositivo (`xrandr`/configuración de pantalla); contenido responsive como respaldo.
- Vídeo en landscape 16:9, `object-fit: cover`; códecs ampliamente soportados (H.264/VP9/AV1 según hardware).
- Watchdog/reinicio automático del player; desactivar suspensión; apagado/energía controlados.
- Actualizaciones de seguridad automatizadas o programadas; navegador/player actualizados; rollback del artefacto.
- Logs y métricas locales; heartbeat al panel.

## 3. Cómo controlarlo

Recomendación general: **agente primero, acceso remoto solo para soporte**.

### Agente

- Servicio systemd (Linux) / servicio programado (Windows) que haga heartbeat y consulte comandos.
- Comandos permitidos: refrescar contenido, reiniciar player/servicio, reiniciar equipo, cambiar configuración básica (resolución/autoarranque/URL), actualizar/rollback de artefacto, diagnóstico.
- Comandos firmados, idempotentes, con límite de tiempo y auditoría.
- Reporte de estado, versión, errores y resultado.
- Mínimo privilegio; no dar shell general por defecto.

### Acceso remoto

- **Linux:** SSH por VPN/ZTNA, claves, sin login root, firewall, acceso just-in-time. No exponer SSH a Internet.
- **Windows:** RDP por VPN/ZTNA o herramienta de soporte; cuentas restringidas, MFA/claves, auditoría. No exponer RDP a Internet.
- Para soporte en vivo, aprobar sesión, registrar sesión y cerrar al terminar.

### Gestión de flota

- **Linux:** Ansible o gestor equivalente para parcheos/configuración; el agente para comandos y estado del signage.
- **Windows:** Intune/SCCM/WSUS si está disponible; si no, agente + PowerShell/WinRM por VPN.
- **Común:** panel central, inventario, grupos, rollout de actualizaciones, alertas y rollback.
- Evitar depender de SSH/RDP abierto para operar el día a día; el agente reduce superficie de ataque.

### Actualizaciones y rollback

- Parcheo de SO: automatizado o ventana programada; priorizar seguridad.
- Navegador/player/agente: versionado, rollout por grupos, verificación y rollback.
- Contenido: publicación por grupos y rollback por versión.
- Probar actualización en piloto antes de masificar.

## 4. Pantallas múltiples y fallos

### Un PC con 3 salidas/monitores

- El admin debe tratar cada salida/pantalla como una unidad lógica asignable, aunque comparta host.
- El agente detecta salidas (EDID/nombre), aplica layout (extend/primary), resolución/refresh por salida; el player puede usar una instancia por pantalla para aislar fallos y permitir contenido distinto.
- Si una salida falla, el equipo puede seguir con las otras; el panel marca la salida/instancia afectada. Para pantallas críticas, redundancia o PCs separados; un PC con 3 salidas es un punto de fallo único para las tres.

### Uno de 3 equipos se cae

- El panel muestra estado por equipo/pantalla; alerta y fallback.
- Si el contenido es crítico, redundancia (equipo espejo/repetidor) o recarga automática; si no, esperar recuperación.
- Definir si las 3 pantallas comparten contenido o perfiles distintos; la asignación debe ser por pantalla, no por “equipo” en general.

## 5. Piloto sugerido

- 1–2 Windows 11, 1 Windows 10 (si es necesario) y 1 Windows 8.1 solo si es unavoidable.
- 1–2 Linux ligero con escritorio (Lubuntu/Xubuntu/Debian XFCE/LXQt) y, si aplica, un equipo con múltiples salidas.
- Probar: enrolamiento, perfil de contenido, reproducción de vídeo landscape, resolución, reinicio, actualización/rollback, offline/fallback, soporte remoto por VPN, mapeo de múltiples salidas y fallo de una salida/equipo.
- Medir tiempo de despliegue, estabilidad, consumo y escalado.

## 6. Recomendación concreta

- Windows 11 cuando el hardware lo permita; Windows 10 con ESU/aislado si es unavoidable; 8.1 solo excepcional y con plan de salida.
- Linux: Lubuntu/Xubuntu/Linux Mint Xfce o Debian XFCE/LXQt para escritorio ligero; Ubuntu Server solo si quieres mínimo y automatizas todo; ChromeOS Flex para hardware muy antiguo; hardware de signage si se compra equipo nuevo.
- Control: agente propio integrado al panel + Ansible/Intune para parcheos según SO; SSH/RDP solo por VPN para soporte.
- Definir si “3 salidas” es un PC con 3 monitores o 3 equipos; mapear cada pantalla y prever redundancia si es crítica.
- Empezar con 2–3 equipos y validar antes de escalar.

Bootstrapper desatendido y acceso remoto (Tailscale/SSH/RDP/xrdp/RustDesk/RDP Wrapper): detalle en `UNATTENDED_BOOTSTRAP_REMOTE_ACCESS.md`.
