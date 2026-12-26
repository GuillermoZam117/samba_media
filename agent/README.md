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
- [x] `screenshot` en Linux X11/Wayland con fallo limpio y `FAILED` si no hay display o herramienta.
  En X11 intenta `import -window root`, `scrot`, `gnome-screenshot -f` y como fallback
  `ffmpeg -f x11grab`; en Wayland intenta `grim`.
- [x] Subida de la captura a la API (`POST /v1/screenshots?commandId=...`, `image/png`, máx
  25 MiB, SHA-256) tras `SUCCEEDED`, enriqueciendo `outputText` con
  `screenshotId`/`url`/`bytes`/`sha256`/`tool`; si la subida falla el comando termina `FAILED`
  con `screenshot upload failed: ...`. El journal registra `screenshot_uploaded`.
- [x] `reboot` controlado en Linux/Windows (`shutdown`/`systemctl`) con `delaySeconds` 0–3600 y
  `reason` ≤200; rechaza payload inválido sin ejecutar.
- [x] Compilación cruzada Linux/Windows (`linux/amd64`, `windows/amd64`).
- [x] Configuración por archivo `KEY=VALUE` (`--env-file`/`SAMBA_AGENT_ENV_FILE`) con precedencia
  de variables de entorno y flags; unit systemd endurecido, scripts de instalación Linux,
  servicio Windows (`golang.org/x/sys/windows/svc`) con `-install-service`/`-uninstall-service`,
  recuperación automática y Event Log.
- [ ] Instalación y operación del servicio en VM reales Windows/Linux: scripts, unit y binario
  verificados localmente; la ejecución en VM real se trasladó a **US-037 (S8)** por cambio de
  alcance aprobado (no waiver).
- [ ] Broker Windows Session 1 para `screenshot`: diferido a **US-037 (S8)**; en Windows la
  capability `screenshot.supported` se reporta `false` hasta implementarlo.
- [ ] Persistencia local SQLite con migraciones embebidas: en esta iteración se usa
  `state.json` + `journal.jsonl` + `commands.json` para evitar CGO/dependencias nativas; el
  contrato de eventos se conserva y se implementa en US-024 (S5, target-state/self-update).

> **Gate S1:** **APROBADO el 2026-12-26** en alcance revisado local/demo (UAT local 10/10
> firmada por el sponsor, equipo unipersonal §7). La matriz OS real en VMs (Windows Session 1,
> Wayland, servicio y reboot real) y el piloto de campo se trasladaron a US-037/US-038 (S8,
> no waiver); ver [`docs/delivery/sprints/sprint-01-scope-change.md`](../docs/delivery/sprints/sprint-01-scope-change.md).

## Compilar

```bash
go build -o bin/samba-agent ./agent/cmd/samba-agent
GOOS=windows GOARCH=amd64 go build -o bin/samba-agent.exe ./agent/cmd/samba-agent
GOOS=linux   GOARCH=amd64 go build -o bin/samba-agent ./agent/cmd/samba-agent
```

## Configuración

Variables de entorno y flags equivalentes (`--api-url`, `--state-dir`, `--interval`, `--version`,
`--command-key-id`, `--command-public-key`). Precedencia: flags > variables de entorno >
archivo `--env-file`. El archivo se activa con `--env-file /ruta/agent.env` o
`SAMBA_AGENT_ENV_FILE`; formato `KEY=VALUE`, ignora líneas vacías y `#`, admite comillas
simples/dobles y BOM UTF-8 (útil para servicios Windows sin entorno heredado).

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
| `SAMBA_AGENT_ENV_FILE` | — | Ruta alternativa a `--env-file` para cargar configuración `KEY=VALUE`. |
| `DISPLAY` / `WAYLAND_DISPLAY` | — | Sesión gráfica para `screenshot` (X11/ffmpeg o Wayland/grim). |

### Archivos locales

| Archivo | Permisos | Contenido |
|---|---|---|
| `state.json` | `0600` | `deviceId`, `tenantId`, `token`, `apiUrl`, `enrolledAt`. El token nunca se escribe en logs ni journal. |
| `journal.jsonl` | `0600` | Eventos append-only: `enrolled`, `heartbeat`, `heartbeat_error`, `command_started`, `command_finished`, `command_rejected`, etc. Sin secretos. |
| `commands.json` | `0600` | Estado por `commandId` (`RUNNING`, `PRE_REBOOT`, `SUCCEEDED`, `FAILED`, `EXPIRED`) y resultado local para redelivery idempotente. |
| `screenshots/<commandId>.png` | directorio `0700` | Salida PNG temporal de `screenshot` en Linux; se valida firma PNG, tamaño ≤25 MiB, se calcula SHA-256 y se sube al API (`POST /v1/screenshots`). |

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
- X11 (`DISPLAY`): `import -window root` (ImageMagick), `scrot`, `gnome-screenshot -f` y
  fallback `ffmpeg -hide_banner -loglevel error -f x11grab -i <DISPLAY> -frames:v 1 -y <out.png>`.

Si no hay sesión gráfica o herramienta disponible, el comando termina `FAILED` con mensaje
explicable y el agente sigue activo. La captura real X11 está cubierta por
`scripts/e2e-s1.sh` con Xvfb + ffmpeg (verificación de PNG, SHA-256, descarga y journal).

## Servicio como proceso del sistema

El agente corre en primer plano por defecto. Como servicio:

### Linux (systemd)

Archivos en `agent/packaging/`:

- `systemd/samba-agent.service`: unidad hardened (`User=samba-agent`, `ProtectSystem=strict`,
  `NoNewPrivileges`, `PrivateTmp`, `RestrictAddressFamilies`, `ReadWritePaths=/var/lib/samba-agent`,
  `CapabilityBoundingSet=CAP_SYS_BOOT` solo para `reboot`).
- `systemd/agent.env.example`: configuración en `/etc/samba-media/agent.env` (`0600`).
- `polkit/50-samba-media-agent.rules`: autoriza al usuario `samba-agent` a solicitar reboot vía
  login1 (comando allowlisted `reboot`).
- `scripts/install-linux.sh`: valida root/binario, crea usuario/grupos (`video`/`render`),
  instala binario, estado (`0700`), config (`0600`), unidad y polkit; habilita el servicio y
  opcionalmente `--start`. Conserva config/estado existentes.
- `scripts/uninstall-linux.sh`: detiene/deshabilita y quita unidad/binario/polkit; `--purge`
  elimina también config/estado/usuario.

```bash
go build -trimpath -o bin/samba-agent ./agent/cmd/samba-agent
sudo agent/packaging/scripts/install-linux.sh bin/samba-agent
sudo editor /etc/samba-media/agent.env
sudo systemctl restart samba-agent
journalctl -u samba-agent -f
```

### Windows (Windows Service)

`agent/packaging/windows/`:

- `install-service.ps1` (Administrador): escribe `%ProgramData%\SambaMedia\agent.env` con ACL
  restringida (SYSTEM/Administrators), ejecuta
  `samba-agent.exe -env-file <ruta> -install-service`, registra recuperación automática
  (restart 5s/15s, reset 24h), Event Log origen `SambaMediaAgent` e inicia con `-Start`.
- `uninstall-service.ps1`: detiene/elimina el servicio; `-Purge` elimina `%ProgramData%\SambaMedia`.

```powershell
go build -o bin\samba-agent.exe .\agent\cmd\samba-agent  # desde el repo
.\agent\packaging\windows\install-service.ps1 -ApiUrl https://api.example.com `
    -EnrollmentCode 123456 -CommandKeyId prod-1 -CommandPublicKey <clave> -Start
```

El binario reconoce `-install-service` y `-uninstall-service` solo en Windows; en otros SO
devuelve un error explícito. El servicio corre como LocalSystem, lee la config del `--env-file`
y escribe logs JSON también al Event Log.

> **Estado honesto:** unidad systemd validada con `systemd-analyze verify`, sintaxis de scripts
> Bash/PowerShell verificada, cross-compile Windows OK y `go vet` Windows OK; la instalación real
> y el reinicio en VMs Windows/Linux quedan diferidos a US-037 (S8) por cambio de alcance
> aprobado (no waiver).

## Pruebas

```bash
go test -count=1 ./agent/...
# E2E local real (API + agente + display headless + comando firmado): desde la raíz
./scripts/e2e-s1.sh
```

Cobertura de este módulo: parseo de configuración (entorno, `--env-file` y flags) y claves de
firma, persistencia `0600` y journal sin secretos, backoff/jitter con tope, enrolamiento +
heartbeat + reanudación sin re-enrolar, verificación de firma/TTL/tenant/dispositivo/allowlist,
deduplicación local, `PRE_REBOOT` y reconciliación, conflictos 409 idempotentes, subida de
screenshot (`UploadScreenshot` y metadata enriquecida), executor Linux X11/Wayland/headless con
procesos simulados, fallback `ffmpeg`, reboot Linux/Windows con comandos inyectados y
`serviceArgs`/comportamiento no-Windows del servicio.

`scripts/e2e-s1.sh` cubre además la captura real con Xvfb + ffmpeg (o herramienta X11
disponible), subida PNG, descarga autenticada `GET /v1/screenshots/{id}`, verificación de
SHA-256/bytes/PNG mágico, evento `screenshot_uploaded` en journal y ausencia de token en
archivos locales (caso headless sin display se mantiene como `FAILED` limpio).
