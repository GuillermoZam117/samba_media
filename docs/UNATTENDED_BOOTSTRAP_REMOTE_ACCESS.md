# Bootstrapper desatendido y acceso remoto seguro

## Alcance

Alcance inicial: aprovisionamiento y configuración de los equipos con el bootstrapper/agente.
SSH, RustDesk, RDP Wrapper (Windows) y Tailscale (centralización) ya existen y **no se
desarrollan** en esta fase; se usan/operacionan. El usuario por defecto y las credenciales
indicadas por el operador son operativas: no se hardcodean en repo/docs; se gestionan como
secretos/runtime y se aplican en el entorno dnode según runbook.

Incluido desde el inicio/piloto:

- Aprovisionamiento automatizado por el bootstrapper o agente de un usuario de soporte.
- Configuración/verificación del agente y acciones locales permitidas (reinicio/screenshot si aplica).
- Registro/estado del dispositivo y auditoría del aprovisionamiento.
- Uso/operación de las herramientas de acceso remoto existentes (sin desarrollo).

Fuera de alcance inicial:

- Desarrollo o modificación de SSH, RustDesk, RDP Wrapper o Tailscale.
- Abrir puertos públicos en el router/firewall hacia Internet.
- Montar un HelpDesk complejo de tickets.

Acceso remoto por esas herramientas queda como operación/uso existente, no como proyecto de
desarrollo ni como alcance del aprovisionamiento inicial.

## Arquitectura y capas

- **Plano de control y operación:** API Central, Web Admin, PostgreSQL + Outbox, Object Storage/CDN, conectores y observabilidad.
- **Borde (dispositivo):** Agente OS, Player en kiosco, orquestación del kiosco SambaPOS y
  uso/operación de las herramientas de acceso remoto existentes (SSH, RustDesk, RDP Wrapper,
  Tailscale). No se desarrollan como parte del aprovisionamiento inicial.
- **Soporte remoto sobre overlay Tailscale:** acceso por IP `100.x.y.z` de forma desatendida y segura para diagnóstico, consola y escritorio remoto, con auditoría de cambios y credenciales.

## Reglas de convivencia con player/kiosco

- El acceso remoto es independiente del player: si cae Tailscale/SSH/RDP/RustDesk, la pantalla sigue reproduciendo contenido.
- RDP Wrapper puede romperse con Windows Update (`termsrv.dll` vs `rdpwrap.ini`); mantener SSH + Tailscale y RustDesk (o RDP nativo donde aplique) como puertas de entrada alternas.
- En Linux ligero (Lubuntu/Mint/Debian), verificar que el entorno gráfico corra en X11 si se usan RustDesk/VNC sobre pantalla activa, para evitar pantallas negras o sesiones que no cargan.

## Regla de oro: el tráfico remoto entra por la interfaz de Tailscale (`tailscale0`/adaptador
Tailscale), nunca por un puerto público del router ni por el firewall abierto a la LAN
general. SSH/RDP se usan para operación/soporte; el agente sigue siendo la vía de
operación diaria.

## 1. Diseño del bootstrapper

- Automatización desatendida (unattended) para Windows y Linux, idempotente y con logs.
- Secretos por ejecución/orquestador: contraseñas, auth keys de Tailscale, claves SSH.
  No hardcodear secretos en el repositorio ni en el script distribuido.
- Preferir claves SSH y Tailscale SSH/ACLs donde aplique; contraseña solo como fallback
  con política fuerte.
- Pasos: preflight -> crear/validar usuario -> instalar/actualizar Tailscale ->
  autenticar con auth key/tag -> habilitar SSH -> habilitar escritorio remoto seguro ->
  firewall/ACL -> verificar -> resumir estado.
- Idempotencia: reejecutar no debe duplicar usuarios/ servicios ni romper configuración.
- Logging sin secretos; errores claros; rollback/reversión donde aplique.
- Integración con el agente: el bootstrapper puede ser una etapa del instalador; luego
  el agente toma operación diaria. No dejar el script como único mecanismo de acceso.

## 2. Windows (PowerShell como Administrador / agente)

### Usuario y acceso
- Usuario local dedicado para soporte (p. ej. `soporte_ops`), con contraseña fuerte
  generada/inyectada por el orquestador o gestor de secretos.
- Considerar separar: cuenta de administración para instalación/agentes y cuenta de
  soporte para RDP/SSH interactivo. Si RDP requiere administrador, agrupar en
  Administrators/Remote Desktop Users según política; evitar cuentas diarias con exceso
  de privilegios.
- Claves SSH preferentes para SSH; contraseña solo fallback. Habilitar NLA para RDP si
  aplica, contraseñas fuertes y bloqueo/lockout según política.

### Tailscale
- Instalar con winget/instalador silencioso; autenticar con Auth Key con tag de dispositivo
  (p. ej. `tag:kiosco`/`tag:pantalla`), idealmente efímera o reutilizable según política.
- Usar tags/ACLs para permitir solo el soporte necesario y evitar permisos laterales entre
  nodos. Definir expiración/rotación de keys.
- Verificar `tailscale status`, IP `100.x.y.z` y estado conectado.

### SSH
- Habilitar la característica opcional OpenSSH.Server, servicio automático y inicio.
- Restringir el firewall/regla para que SSH responda solo desde la interfaz/rango de
  Tailscale (100.64.0.0/10), no a la LAN pública. Si el SO lo permite, configurar
  `ListenAddress`; además endurecer `sshd_config` (`PermitRootLogin no`, claves, etc.).
- Tailscale SSH puede usarse en Linux; en Windows, lo práctico suele ser OpenSSH Server.
  Validar según versión/edición.

### Escritorio remoto
- RDP nativo en ediciones Pro/Enterprise es lo más predecible. Requiere habilitar escritorio
  remoto, NLA y firewall restringido a Tailscale.
- **RDP Wrapper:** automatizar su instalación es posible, pero es un parche de
  `termsrv.dll`/`rdpwrap.ini` y **no está soportado**; tras actualizaciones acumulativas
  puede quedar “Not Supported” hasta actualizar el `.ini`. No usar como única vía en
  producción. Si se usa, instalador silencioso, actualización controlada de `rdpwrap.ini`,
  validación del estado del servicio y mantener SSH/Tailscale como respaldo. En Home,
  RDP nativo no hostea; considerar RustDesk/VNC o RDP Wrapper con riesgo explícito.
- Alternativas: RustDesk (si ya se usa en soporte), VNC/TightVNC/UltraVNC con tunelado
  por Tailscale, según caso. Validar cifrado/autenticación y sesión.

### Verificación rápida
- Usuario existe y grupo correcto: `Get-LocalUser`, `Get-LocalGroupMember Administrators`.
- Tailscale: `tailscale status`, `tailscale ip -4`, conectado y `100.x.y.z`.
- SSH: servicio `sshd` Running; prueba `ssh usuario@IP-tailscale`; firewall/ListenAddress.
- Escritorio remoto: puerto 3389 escuchando (si aplica), prueba de login con NLA/riesgo;
  `qwinsta`/`Get-TerminalSession` para sesiones.
- Tras reinicio: servicios/Tailscale/SSH arrancan solos; login por IP de Tailscale.

## 3. Linux (Lubuntu/Mint/Debian/Ubuntu; Bash con sudo)

### Usuario y acceso
- `useradd -m -s /bin/bash -G sudo <usuario>` y asignar contraseña con `chpasswd`/orquestador.
- Preferir claves SSH; `sudo` reglas específicas, no root interactivo innecesario. Si se
  usa Tailscale SSH, la autenticación puede manejarse por Tailscale/ACLs.

### Tailscale
- Instalador oficial (`curl -fsSL https://tailscale.com/install.sh | sh` según versión),
  `tailscale up --authkey=...` con tag; `--ssh` si se usa Tailscale SSH. Alternativa:
  OpenSSH tradicional.
- Verificar `tailscale status`, `tailscale ip -4`, estado conectado.

### SSH
- `sudo apt install openssh-server` (según distro), `sudo systemctl enable --now ssh`.
- Endurecer `/etc/ssh/sshd_config`: `PermitRootLogin no`, claves, `AllowUsers`,
  `PasswordAuthentication no` si aplica. Restringir firewall a la interfaz/rango Tailscale;
  si el SO lo permite, `ListenAddress` a la IP/interfaz de Tailscale.
- Validar `ss -ltnp` y prueba `ssh usuario@IP-tailscale`.

### Escritorio remoto
- **XRDP:** servidor RDP estándar para clientes RDP. Requiere configurar sesión
  (`startxfce4`, `startlxqt`, etc.) y puede chocar si ya hay sesión gráfica local/X11;
  soporte Wayland limitado. Usar TLS/cifrado y restringir puerto a Tailscale.
- **x11vnc / RustDesk / WayVNC:** para ver/controlar la pantalla física activa (consola
  compartida) sin pelearse con sesiones paralelas. x11vnc anclado a `:0`; WayVNC para
  compositors wlroots según caso; RustDesk cross-platform. Validar autenticación/cifrado
  y que el puerto solo sea accesible por Tailscale.
- Para kiosco/escritorio ligero, probar X11 vs Wayland; no asumir que el mismo flujo funciona.

### Verificación rápida
- Usuario/grupos: `id <usuario>`, `groups`.
- Tailscale: `tailscale status`, `tailscale ip -4`.
- SSH: `systemctl status ssh`, `ss -ltnp`, prueba `ssh`.
- Escritorio remoto: servicio/escucha (3389 para xrdp/RDP, 5900/otros para VNC), prueba
  de login desde cliente usando IP de Tailscale.
- Tras reinicio: servicios/Tailscale/SSH/desktop session arrancan solos; login por IP de
  Tailscale.

## 4. Seguridad y secretos

- Nunca contraseñas hardcodeadas en el repositorio/instalador; generar por equipo o inyectar
  desde orquestador/gestor de secretos en runtime.
- Tailscale: tags/ACLs, auth keys con expiración/rotación, aprobación de dispositivos si
  aplica; evitar permisos laterales innecesarios.
- SSH: claves, `PermitRootLogin no`, usuarios limitados, firewall solo Tailscale; desactivar
  contraseña si no es necesaria.
- RDP: NLA, contraseñas fuertes, firewall solo Tailscale; evitar exponer 3389.
- VNC/XRDP: cifrado/TLS, restricción por Tailscale, autenticación fuerte; no confiar en VNC
  sin tunelado/red privada.
- RDP Wrapper: tratar como parche no soportado; Windows Update puede romperlo. Mantener
  SSH/Tailscale siempre como respaldo. Registrar estado y plan de actualización de `rdpwrap.ini`.
- Auditoría/registros de acceso; revisar logs; alertas por intentos fallidos y cambios de
  configuración.

## 5. Pruebas

1. Definir flujo de secretos/auth key y método de inyección sin fijar contraseñas.
2. Probar en VM/equipo limpio Windows y Linux, con Tailscale, usuario, SSH y escritorio
   remoto (RDP nativo/RDP Wrapper/xrdp/VNC/RustDesk según caso).
3. Verificar login SSH y escritorio remoto por IP de Tailscale; firewall sin puertos públicos.
4. Simular reinicio, caída de sesión gráfica y actualización de Windows; comprobar que
   Tailscale/SSH levantan solos y hay respaldo si falla la capa gráfica.
5. Probar actualización de `rdpwrap.ini`/estado RDP Wrapper si se usa; documentar rollback.
6. Validar ACLs/Tailscale: soporte entra, nodos no tienen lateral innecesario.

## 6. Integración con el agente/bootstrap

- El bootstrapper puede ser una etapa del instalador; el agente asume operación diaria.
- El script debe ser idempotente, loguear sin secretos y reportar estado al central.
- Si el bootstrapper falla a medias, dejar estado diagnóstico y reintento seguro; no
  dejar acceso remoto abierto como “parche”.
- El agente puede verificar servicios/tailscale/SSH/escritorio remoto y reportar salud; las
  acciones sensibles (crear usuarios, abrir puertos, cambiar sshd) pasan por la matriz de
  privilegios/auditoría.
- Mantener SSH/Tailscale como respaldo cuando RDP/RDP Wrapper/XRDP fallen.

## 7. Decisiones/abiertos

- ¿RDP nativo Pro/Enterprise o RustDesk/VNC para Home/ediciones sin RDP host?
- ¿Tailscale SSH o OpenSSH tradicional? (Linux: Tailscale SSH puede simplificar; Windows
  suele usar OpenSSH Server.)
- ¿XRDP vs x11vnc/RustDesk/WayVNC según X11/Wayland y sesión física vs multi-sesión?
- ¿Cómo se inyectan secretos y cómo rotan auth keys/claves?
- ¿Política de cuentas: soporte separado de administración y privilegios mínimos?
