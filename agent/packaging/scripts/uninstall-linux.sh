#!/usr/bin/env bash
# Desinstala el servicio systemd de samba-agent.
# Uso (como root):
#   agent/packaging/scripts/uninstall-linux.sh [--purge]
# --purge elimina también /etc/samba-media/agent.env, /var/lib/samba-agent y el usuario/grupo.
set -euo pipefail

PURGE=0
for arg in "$@"; do
  case "${arg}" in
    --purge) PURGE=1 ;;
    -h|--help)
      echo "Uso: $0 [--purge]"
      exit 0
      ;;
    *)
      echo "Argumento desconocido: ${arg}" >&2
      exit 2
      ;;
  esac
done

if [[ "${EUID}" -ne 0 ]]; then
  echo "Este script debe ejecutarse como root." >&2
  exit 1
fi

SERVICE_USER="samba-agent"
SERVICE_GROUP="samba-agent"
STATE_DIR="/var/lib/samba-agent"
CONFIG_DIR="/etc/samba-media"
UNIT_FILE="/etc/systemd/system/samba-agent.service"
POLKIT_RULE="/etc/polkit-1/rules.d/50-samba-media-agent.rules"
BINARY="/usr/local/bin/samba-agent"

systemctl disable --now samba-agent.service 2>/dev/null || true
rm -f "${UNIT_FILE}" "${POLKIT_RULE}" "${BINARY}"
systemctl daemon-reload 2>/dev/null || true

if [[ "${PURGE}" -eq 1 ]]; then
  rm -rf "${CONFIG_DIR}" "${STATE_DIR}"
  if id -u "${SERVICE_USER}" >/dev/null 2>&1; then
    userdel "${SERVICE_USER}" 2>/dev/null || true
  fi
  if getent group "${SERVICE_GROUP}" >/dev/null; then
    groupdel "${SERVICE_GROUP}" 2>/dev/null || true
  fi
  echo "Servicio y datos locales eliminados (--purge)."
else
  echo "Servicio desinstalado. Se conservaron ${CONFIG_DIR} y ${STATE_DIR} (usa --purge para eliminarlos)."
fi
