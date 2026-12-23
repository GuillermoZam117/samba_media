#!/usr/bin/env bash
# Instala samba-agent como servicio systemd endurecido en Linux.
# Uso (como root):
#   agent/packaging/scripts/install-linux.sh [RUTA_BINARIO] [--start]
# Variables opcionales:
#   SAMBA_AGENT_ENV_SOURCE=/ruta/agent.env  -> copia como /etc/samba-media/agent.env si no existe.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PACKAGING_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../../.." && pwd)"

BINARY=""
START=0
for arg in "$@"; do
  case "${arg}" in
    --start) START=1 ;;
    -h|--help)
      echo "Uso: $0 [RUTA_BINARIO] [--start]"
      exit 0
      ;;
    *)
      if [[ -z "${BINARY}" ]]; then
        BINARY="${arg}"
      else
        echo "Argumento desconocido: ${arg}" >&2
        exit 2
      fi
      ;;
  esac
done
BINARY="${BINARY:-${REPO_ROOT}/bin/samba-agent}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "Este script debe ejecutarse como root." >&2
  exit 1
fi
if [[ ! -x "${BINARY}" ]]; then
  echo "Binario no encontrado o no ejecutable: ${BINARY}" >&2
  echo "Compila primero: go build -trimpath -o bin/samba-agent ./agent/cmd/samba-agent" >&2
  exit 1
fi

SERVICE_USER="samba-agent"
SERVICE_GROUP="samba-agent"
STATE_DIR="/var/lib/samba-agent"
CONFIG_DIR="/etc/samba-media"
ENV_FILE="${CONFIG_DIR}/agent.env"
UNIT_FILE="/etc/systemd/system/samba-agent.service"
POLKIT_RULE="/etc/polkit-1/rules.d/50-samba-media-agent.rules"

if ! getent group "${SERVICE_GROUP}" >/dev/null; then
  groupadd --system "${SERVICE_GROUP}"
fi
if ! id -u "${SERVICE_USER}" >/dev/null 2>&1; then
  useradd --system --gid "${SERVICE_GROUP}" --home-dir "${STATE_DIR}" \
    --shell /usr/sbin/nologin --no-create-home "${SERVICE_USER}"
fi
for group in video render; do
  if getent group "${group}" >/dev/null; then
    usermod -a -G "${group}" "${SERVICE_USER}"
  fi
done

install -d -m 0755 /usr/local/bin "${CONFIG_DIR}"
install -m 0755 "${BINARY}" /usr/local/bin/samba-agent

if [[ ! -d "${STATE_DIR}" ]]; then
  install -d -m 0700 -o "${SERVICE_USER}" -g "${SERVICE_GROUP}" "${STATE_DIR}"
fi
chown "${SERVICE_USER}:${SERVICE_GROUP}" "${STATE_DIR}"
chmod 0700 "${STATE_DIR}"

if [[ ! -f "${ENV_FILE}" ]]; then
  if [[ -n "${SAMBA_AGENT_ENV_SOURCE:-}" && -f "${SAMBA_AGENT_ENV_SOURCE}" ]]; then
    install -m 0600 -o root -g root "${SAMBA_AGENT_ENV_SOURCE}" "${ENV_FILE}"
  else
    install -m 0600 -o root -g root "${PACKAGING_DIR}/systemd/agent.env.example" "${ENV_FILE}"
  fi
  echo "Configuración creada en ${ENV_FILE} (0600); edítala antes de arrancar."
else
  echo "Configuración existente conservada en ${ENV_FILE}."
fi

install -m 0644 "${PACKAGING_DIR}/systemd/samba-agent.service" "${UNIT_FILE}"
if [[ -d /etc/polkit-1/rules.d || -d /etc/polkit-1 ]]; then
  install -d -m 0755 /etc/polkit-1/rules.d
  install -m 0644 "${PACKAGING_DIR}/polkit/50-samba-media-agent.rules" "${POLKIT_RULE}"
fi

systemctl daemon-reload
systemctl enable samba-agent.service

if [[ "${START}" -eq 1 ]]; then
  systemctl restart samba-agent.service
  if systemctl is-active --quiet samba-agent.service; then
    echo "Servicio samba-agent iniciado y activo."
  else
    echo "El servicio no quedó activo; revisa: journalctl -u samba-agent -n 50" >&2
    exit 1
  fi
else
  echo "Servicio instalado y habilitado. Edita ${ENV_FILE} y ejecuta: systemctl restart samba-agent"
fi
