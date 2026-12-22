# Agente OS Samba Media

Agente mínimo de **Sprint S1 (US-006)**: enrolamiento de un solo uso, identidad persistente,
heartbeat periódico con jitter/backoff y journal local append-only. Solo realiza conexiones
HTTPS/HTTP **salientes**; no abre puertos de entrada ni expone shell.

- Contrato: [`openapi/v1.yaml`](../openapi/v1.yaml) y
  [`docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`](../docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md).
- Arquitectura: [`docs/OS_AGENT_ARCHITECTURE.md`](../docs/OS_AGENT_ARCHITECTURE.md).
- Backlog: [`docs/delivery/backlog/sprint-01.yaml`](../docs/delivery/backlog/sprint-01.yaml).

## Estado

- [x] Enrolamiento (`POST /v1/device/enroll`) con código de un solo uso y token de dispositivo.
- [x] Heartbeat (`POST /v1/device/heartbeat`) con `bootId`, uptime, versión, protocolo y capabilities.
- [x] Identidad persistida localmente (`state.json`, `0600`) y reanudación sin re-enrolar.
- [x] Journal append-only (`journal.jsonl`, `0600`) sin secretos.
- [x] Backoff exponencial con tope y jitter acotado.
- [x] Compilación cruzada Linux/Windows (`linux/amd64`, `windows/amd64`).
- [ ] Servicio instalado (systemd/Windows Service), SQLite local, polling de comandos y
  `screenshot`/`reboot` se completan en el resto de US-006/US-007/US-008.

> Nota: la persistencia local usa JSON + JSONL en lugar de SQLite para mantener el binario
> sin CGO/dependencias nativas en esta iteración. El journal conserva el mismo contrato de
> eventos y puede migrarse a SQLite en S5 (target-state/self-update).

## Compilar

```bash
go build -o bin/samba-agent ./agent/cmd/samba-agent
GOOS=windows GOARCH=amd64 go build -o bin/samba-agent.exe ./agent/cmd/samba-agent
GOOS=linux   GOARCH=amd64 go build -o bin/samba-agent ./agent/cmd/samba-agent
```

## Configuración

Variables de entorno (los flags `--api-url`, `--state-dir`, `--interval` y `--version` las
sobreescriben):

| Variable | Default | Descripción |
|---|---|---|
| `SAMBA_API_URL` | `http://127.0.0.1:18081` | URL base de la API central (HTTPS en producción). |
| `SAMBA_AGENT_STATE_DIR` | `<user-config>/samba-media/agent` | Directorio privado (`0700`) para `state.json` y `journal.jsonl`. |
| `SAMBA_ENROLLMENT_CODE` | — | Código de un solo uso; solo se requiere si no existe identidad persistida. |
| `SAMBA_AGENT_INTERVAL` | `30s` | Intervalo base de heartbeat. |
| `SAMBA_AGENT_REQUEST_TIMEOUT` | `10s` | Timeout por petición HTTP. |
| `SAMBA_AGENT_VERSION` | `0.1.0` | Versión reportada del agente. |

## Ejecución

```bash
export SAMBA_API_URL=http://127.0.0.1:18081
export SAMBA_AGENT_STATE_DIR=/var/lib/samba-agent
export SAMBA_ENROLLMENT_CODE=<código-generado-por-admin>
./bin/samba-agent
```

Tras el primer enrolamiento el código ya no se necesita: al reiniciar reutiliza `state.json`
y solo envía heartbeats. El token nunca se escribe en logs ni en el journal.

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
ExecStart=/usr/local/bin/samba-agent
Restart=always
RestartSec=5
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
```

## Pruebas

```bash
go test -count=1 ./agent/...
```

Cobertura de este módulo: parseo de configuración, persistencia `0600` y journal sin
secretos, backoff/jitter con tope, enrolamiento + heartbeat contra servidor HTTP de prueba y
reanudación sin re-enrolar.
