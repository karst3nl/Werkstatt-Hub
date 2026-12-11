#!/usr/bin/env bash
# Installiert Werkstatt-Hub als systemd-Dienst auf Linux (AMD64 oder ARM64).
set -euo pipefail

REPO="${WERKSTATT_HUB_REPO:-karst3nl/Werkstatt-Hub}"
VERSION="latest"
BINARY_SOURCE=""
UNINSTALL=0
SERVICE="werkstatt-hub.service"
SERVICE_USER="werkstatt-hub"
INSTALL_DIR="/opt/werkstatt-hub"
DATA_DIR="/var/lib/werkstatt-hub"
ENV_DIR="/etc/werkstatt-hub"
ENV_FILE="$ENV_DIR/werkstatt-hub.env"
UNIT_FILE="/etc/systemd/system/$SERVICE"

usage() {
  cat <<'EOF'
Werkstatt-Hub als systemd-Dienst installieren

  sudo ./install-werkstatt-hub.sh                 neueste Version installieren
  sudo ./install-werkstatt-hub.sh --version TAG   bestimmte Version installieren
  sudo ./install-werkstatt-hub.sh --binary PFAD   lokale Binärdatei installieren
  sudo ./install-werkstatt-hub.sh --uninstall     Dienst und Programm entfernen

Der Dienst läuft als Benutzer "werkstatt-hub", speichert Daten unter
/var/lib/werkstatt-hub und startet automatisch mit dem System.
Die Daten bleiben bei --uninstall erhalten.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      [[ $# -ge 2 ]] || { echo "--version benötigt einen Tag, z. B. v0.2.0" >&2; exit 1; }
      VERSION="$2"
      shift 2
      ;;
    --binary)
      [[ $# -ge 2 ]] || { echo "--binary benötigt einen Pfad" >&2; exit 1; }
      BINARY_SOURCE="$2"
      shift 2
      ;;
    --uninstall)
      UNINSTALL=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unbekannte Option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ $EUID -ne 0 ]]; then
  echo "Bitte mit sudo starten: sudo ./install-werkstatt-hub.sh" >&2
  exit 1
fi

if ! command -v systemctl >/dev/null 2>&1; then
  echo "systemd/systemctl ist auf diesem System nicht verfügbar." >&2
  exit 1
fi

if [[ $UNINSTALL -eq 1 ]]; then
  systemctl disable --now "$SERVICE" 2>/dev/null || true
  rm -f "$UNIT_FILE" "$INSTALL_DIR/bin/werkstatt-hub"
  systemctl daemon-reload 2>/dev/null || true
  echo "Werkstatt-Hub-Dienst entfernt."
  echo "Daten bleiben erhalten: $DATA_DIR"
  exit 0
fi

required_commands=(useradd install)
if [[ -z "$BINARY_SOURCE" ]]; then
  required_commands+=(curl sha256sum)
fi
for command in "${required_commands[@]}"; do
  if ! command -v "$command" >/dev/null 2>&1; then
    echo "Benötigter Systembefehl fehlt: $command" >&2
    exit 1
  fi
done

case "$(uname -m)" in
  x86_64|amd64) ASSET="werkstatt-hub-linux-amd64" ;;
  aarch64|arm64) ASSET="werkstatt-hub-linux-arm64" ;;
  *)
    echo "Nicht unterstützte Architektur: $(uname -m)" >&2
    exit 1
    ;;
esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

if [[ "$VERSION" != "latest" && "$VERSION" != v* ]]; then
  VERSION="v$VERSION"
fi

if [[ -n "$BINARY_SOURCE" ]]; then
  if [[ ! -x "$BINARY_SOURCE" ]]; then
    echo "Binärdatei nicht ausführbar: $BINARY_SOURCE" >&2
    exit 1
  fi
  cp "$BINARY_SOURCE" "$tmp/werkstatt-hub"
else
  if [[ "$VERSION" == "latest" ]]; then
    URL="https://github.com/$REPO/releases/latest/download/$ASSET"
  else
    URL="https://github.com/$REPO/releases/download/$VERSION/$ASSET"
  fi
  echo "Lade: $URL"
  curl --fail --location --progress-bar "$URL" --output "$tmp/$ASSET"
  curl --fail --location --silent --show-error "${URL%/*}/SHA256SUMS" --output "$tmp/SHA256SUMS"
  checksum_line="$(grep -F "  $ASSET" "$tmp/SHA256SUMS" || true)"
  if [[ -z "$checksum_line" ]]; then
    echo "Prüfsumme für $ASSET fehlt im Release." >&2
    exit 1
  fi
  ( cd "$tmp" && printf '%s\n' "$checksum_line" | sha256sum -c - )
  mv "$tmp/$ASSET" "$tmp/werkstatt-hub"
fi
chmod +x "$tmp/werkstatt-hub"
echo "Version: $("$tmp/werkstatt-hub" -version)"

if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
  useradd --system --user-group --home-dir "$DATA_DIR" --shell /usr/sbin/nologin "$SERVICE_USER"
fi

install -d -m 0755 "$INSTALL_DIR" "$INSTALL_DIR/bin" "$ENV_DIR"
install -d -m 0700 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_DIR"

if systemctl is-active --quiet "$SERVICE"; then
  systemctl stop "$SERVICE"
fi
install -m 0755 "$tmp/werkstatt-hub" "$INSTALL_DIR/bin/werkstatt-hub"

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd || true)"
service_template="$script_dir/../deploy/werkstatt-hub.service"
if [[ -n "$script_dir" && -f "$service_template" ]]; then
  install -m 0644 "$service_template" "$UNIT_FILE"
else
  curl --fail --location --silent --show-error \
    "https://raw.githubusercontent.com/$REPO/main/deploy/werkstatt-hub.service" \
    --output "$UNIT_FILE"
fi

if [[ ! -f "$ENV_FILE" ]]; then
  env_template="$script_dir/../deploy/werkstatt-hub.env.example"
  if [[ -n "$script_dir" && -f "$env_template" ]]; then
    install -m 0644 "$env_template" "$ENV_FILE"
  else
    curl --fail --location --silent --show-error \
      "https://raw.githubusercontent.com/$REPO/main/deploy/werkstatt-hub.env.example" \
      --output "$ENV_FILE"
  fi
fi

systemctl daemon-reload
if ! systemctl enable --now "$SERVICE"; then
  echo "Dienst konnte nicht gestartet werden." >&2
  echo "Logs: sudo journalctl -u $SERVICE -n 100" >&2
  exit 1
fi

healthy=0
for _ in $(seq 1 40); do
  if curl --fail --silent --max-time 2 http://127.0.0.1:8080/api/health >/dev/null 2>&1; then
    healthy=1
    break
  fi
  sleep 0.5
done

if [[ $healthy -ne 1 ]]; then
  echo "Dienst wurde installiert, aber der Healthcheck ist fehlgeschlagen." >&2
  echo "Logs: sudo journalctl -u $SERVICE -n 100" >&2
  exit 1
fi

ip="$(hostname -I 2>/dev/null | awk '{print $1}')"
echo
echo "Werkstatt-Hub läuft als systemd-Dienst und startet automatisch."
echo "Aufruf im Werkstattnetz: http://${ip:-127.0.0.1}:8080"
echo "Daten: $DATA_DIR"
echo "Logs: sudo journalctl -u $SERVICE -f"
