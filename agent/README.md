# Agente OS Samba Media

Agente Go de **Sprint S1 (US-006, US-007, US-008)**: enrolamiento de un solo uso,
identidad persistente, heartbeat con jitter/backoff, journal local append-only,
polling de comandos firmados y ejecución allowlisted de `screenshot`/`reboot`.
Solo realiza conexiones HTTP/HTTPS **salientes**; no abre puertos de entrada ni expone shell.

- Contrato: [`openapi/v1.yaml`](../openapi/v1.yaml) y
  [`docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`](../docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md).
- Arquitectura: [`docs/OS_AGENT_ARCHITECTURE.md`](../docs/OS_AGENT_ARCHITECTURE.md).
- Evidencia S1: [`docs/delivery/evidence/sprint-01/RESULTS.md`](../docs/delivery/evidence/sprint-01/RESULTS.md).
- Set de pruebas S1: [`docs/delivery/qa/sprint-01/README.md`](../docs/delivery/qa/sprint-01/README.md).

## Estado

- [x] Enrolamiento (`POST /v1/device/enroll`) con código de un solo uso y token de dispositivo.
- [x] Heartbeat (`POST /v1/device/heartbeat`) con `bootId`, uptime, versión, protocolo y capabilities.
- [x] Identidad persistida localmente (`state.json`, `0600`) y reanudación sin re-enrolar.
- [x] Journal append-only (`journal.jsonl`, `0600`) sin secretos.
- [x] Backoff exponencial con tope y jitter acotado.
- [x] Polling de comandos en la respuesta del heartbeat (`pendingCommands`), procesamiento secuencial.
- [x] Verificación Ed25519 sobre JSON canónico, `keyId`, TTL, tenant, dispositivo y allowlist de payload.
- [x] ACK y reporte de resultado (`POST /v1/commands/{id}/ack` y `/result`); redelivery reenvía el
  resultado local sin re-ejecutar.
- [x] Idempotencia local (`commands.json`, `0600`): `RUNNING` antes de ejecutar y `PRE_REBOOT`
  antes de un reinicio, con reconciliación a `SUCCEEDED` tras volver a arrancar.
- [x] `screenshot` en Linux X11/Wayland con fallo limpio y `FAILED` si no hay display o herramienta;
  devuelve metadata (path, bytes, SHA-256, herramienta) en `outputText`.
- [x] `reboot` controlado en Linux/Windows (`shutdown`/`systemctl`) con `delaySeconds` 0–3600 y
  `reason` ≤200; rechaza payload inválido sin ejecutar.
- [x] Compilación cruzada Linux/Windows (`linux/amd64`, `windows/amd64`).
- [ ] Servicio instalado (systemd/Windows Service) y matriz de soporte en VM reales.
- [ ] Broker Windows Session 1 para `screenshot` (pendiente; en Windows la capability
  `screenshot.supported` se reporta `false` hasta implementarlo).
- [ ] Persistencia local SQLite con migraciones embebidas: en esta iteración se usa
  `state.json` + `journal.jsonl` + `commands.json` para evitar CGO/dependencias nativas; el
  contrato de eventos se conserva y puede migrarse en S5 (target-state/self-update).
- [ ] Subida de la imagen de screenshot al API/panel: S1 devuelve metadata y guarda el PNG en
  el directorio de estado; el almacenamiento/ entrega de media queda pendiente.

> **Gate S1:** el agente está implementado y verificado localmente, pero S1 sigue **EN CURSO**
> y el gate **NO APROBADO**; faltan pruebas reales Windows/Linux, UAT con firma y code review.

## Compilar

```bash
go build -o bin/samba-agent ./agent/cmd/samba-agent
GOOS=windows GOARCH=amd64 go build -o bin/samba-agent.exe ./agent/cmd/samba-agent
GOOS=linux   GOARCH=amd64 go build -o bin/samba-agent ./agent/cmd/samba-agent
```

## Configuración

Variables de entorno (los flags `--api-url`, `--state-dir`, `--interval` y `--version` las
sobreescriben cuando se usan):

| Variable | Default | Descripción |
|---|---|---|
| `SAMBA_API_URL` | `http://127.0.0.1:18081` | URL base de la API central (HTTPS en producción). |
| `SAMBA_AGENT_STATE_DIR` | `<user-config>/samba-media/agent` | Directorio privado (`0700`) para `state.json`, `journal.jsonl`, `commands.json` y `screenshots/`. |
| `SAMBA_ENROLLMENT_CODE` | — | Código de un solo uso; solo se requiere si no existe identidad persistida. |
| `SAMBA_AGENT_INTERVAL` | `30s` | Intervalo base de heartbeat. |
| `SAMBA_AGENT_REQUEST_TIMEOUT` | `10s` | Timeout por petición HTTP. |
| `SAMBA_AGENT_VERSION` | `0.1.0` | Versión reportada del agente. |
| `SAMBA_COMMAND_KEY_ID` | `dev-1` | `keyId` aceptado en comandos firmados. |
| `SAMBA_COMMAND_PUBLIC_KEY` | clave dev (`dev-1`) | Clave pública Ed25519 en base64/hex. En producción es obligatoria junto con `COMMAND_SIGNING_KEY` del API. |

### Archivos locales

| Archivo | Permisos | Contenido |
|---|---|---|
| `state.json` | `0600` | `deviceId`, `tenantId`, `token`, `apiUrl`, `enrolledAt`. El token nunca se escribe en logs ni journal. |
| `journal.jsonl` | `0600` | Eventos append-only: `enrolled`, `heartbeat`, `heartbeat_error`, `command_started`, `command_finished`, `command_rejected`, etc. Sin secretos. |
| `commands.json` | `0600` | Estado por `commandId` (`RUNNING`, `PRE_REBOOT`, `SUCCEEDED`, `FAILED`, `EXPIRED`) y resultado local para redelivery idempotente. |
| `screenshots/<commandId>.png` | directorio `0700` | Salida PNG de `screenshot` en Linux; se valida firma PNG, tamaño ≤25 MiB y se calcula SHA-256. |

## Ejecución

```bash
export SAMBA_API_URL=http://127.0.0.1:18081
export SAMBA_AGENT_STATE_DIR=/var/lib/samba-agent
export SAMBA_ENROLLMENT_CODE=<código-generado-por-admin>
export SAMBA_COMMAND_KEY_ID=dev-1
# En producción: export SAMBA_COMMAND_PUBLIC_KEY=<clave-pública-ed25519>
./bin/samba-agent
```

Tras el primer enrolamiento el código ya no se necesita: al reiniciar reutiliza `state.json`
y solo envía heartbeats. Si el equipo no tiene `DISPLAY` ni `WAYLAND_DISPLAY`, el agente
reporta `screenshot.supported=false` y, si llega un comando `screenshot`, responde `FAILED`
con error claro sin bloquear el heartbeat ni el proceso.

### Herramientas de captura en Linux

Para `screenshot` en Linux se busca en orden según sesión:

- Wayland (`WAYLAND_DISPLAY`): `grim`.
- X11 (`DISPLAY`): `import -window root` (ImageMagick), `scrot` o `gnome-screenshot -f`.

Si no hay sesión gráfica o herramienta disponible, el comando termina `FAILED` con mensaje
explicable y el agente sigue activo.

### systemd (ejemplo mínimo)

```ini
[Unit]
Description=Samba Media Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
Environment=SAMBA_API_URL=https://api.example.com
Environment=SAMBA_AGENT_STATE_DIR=/var/lib/samba-agent
Environment=SAMBA_ENROLLMENT_CODE=
Environment=SAMBA_COMMAND_PUBLIC_KEY=
ExecStart=/usr/local/bin/samba-agent
Restart=always
RestartSec=5
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
```

> El archivo de unidad es ejemplo operativo; la instalación automatizada como servicio y su
> validación en VM real siguen pendientes para cerrar US-006.

## Pruebas

```bash
go test -count=1 ./agent/...
# E2E local real (API + agente + display headless + comando firmado): desde la raíz
./scripts/e2e-s1.sh
```

Cobertura de este módulo: parseo de configuración y claves de firma, persistencia `0600` y
journal sin secretos, backoff/jitter con tope, enrolamiento + heartbeat + reanudación sin
re-enrolar, verificación de firma/TTL/tenant/dispositivo/allowlist, deduplicación local,
`PRE_REBOOT` y reconciliación, conflictos 409 idempotentes, executor Linux X11/Wayland/headless
con procesos simulados y reboot Linux/Windows con comandos inyectados.
