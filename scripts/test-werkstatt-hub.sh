#!/usr/bin/env bash
# Startet oder aktualisiert eine löschbare Werkstatt-Hub-Testumgebung.
set -euo pipefail

REPO="${WERKSTATT_HUB_REPO:-karst3nl/Werkstatt-Hub}"
UPDATE=0
RESET=0
PASSTHROUGH=()

usage() {
  cat <<'EOF'
Werkstatt-Hub-Testumgebung

  ./test-werkstatt-hub.sh                 Testordner anlegen und Server starten
  ./test-werkstatt-hub.sh --update        neueste Release-Datei laden und starten
  ./test-werkstatt-hub.sh --dir PFAD      anderen Testordner verwenden
  ./test-werkstatt-hub.sh --reset         Testordner löschen (Server muss gestoppt sein)
  ./test-werkstatt-hub.sh -- --addr ...   weitere Optionen an Werkstatt-Hub weiterreichen

Der Testordner enthält Programm und Daten und kann nach dem Test komplett
gelöscht werden. Standard ist ./werkstatt-hub-test.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --update)
      UPDATE=1
      shift
      ;;
    --dir)
      [[ $# -ge 2 ]] || { echo "--dir benötigt einen Pfad" >&2; exit 1; }
      TEST_DIR="$2"
      shift 2
      ;;
    --reset)
      RESET=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      PASSTHROUGH+=("$@")
      break
      ;;
    *)
      PASSTHROUGH+=("$1")
      shift
      ;;
  esac
done

TEST_DIR="${TEST_DIR:-$PWD/werkstatt-hub-test}"
case "$TEST_DIR" in
  /*) ;;
  *) TEST_DIR="$PWD/$TEST_DIR" ;;
esac
TEST_DIR="$(realpath -m "$TEST_DIR")"

running() {
  pgrep -x werkstatt-hub >/dev/null 2>&1
}

if [[ $RESET -eq 1 ]]; then
  case "$TEST_DIR" in
    /|"$HOME")
      echo "Unsicherer Testordner: $TEST_DIR" >&2
      exit 1
      ;;
  esac
  if [[ "$(basename "$TEST_DIR")" != *werkstatt-hub* ]]; then
    echo "Zum Löschen muss der Ordnername 'werkstatt-hub' enthalten: $TEST_DIR" >&2
    exit 1
  fi
  if running; then
    echo "Der Testserver läuft noch. Bitte zuerst mit Strg+C beenden." >&2
    exit 1
  fi
  rm -rf -- "$TEST_DIR"
  echo "Testordner gelöscht: $TEST_DIR"
  exit 0
fi

if running; then
  echo "Der Testserver läuft bereits. Bitte zuerst mit Strg+C beenden." >&2
  exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
  echo "curl wird benötigt." >&2
  exit 1
fi

case "$(uname -m)" in
  x86_64|amd64) ASSET="werkstatt-hub-linux-amd64" ;;
  aarch64|arm64) ASSET="werkstatt-hub-linux-arm64" ;;
  *)
    echo "Nicht unterstützte Architektur: $(uname -m)" >&2
    exit 1
    ;;
esac

BIN="$TEST_DIR/werkstatt-hub"
DATA="$TEST_DIR/daten"
DOWNLOAD="$TEST_DIR/werkstatt-hub.download"
URL="https://github.com/$REPO/releases/latest/download/$ASSET"

mkdir -p "$TEST_DIR"

if [[ ! -x "$BIN" || $UPDATE -eq 1 ]]; then
  echo "Lade: $URL"
  rm -f "$DOWNLOAD"
  trap 'rm -f "$DOWNLOAD"' EXIT INT TERM
  curl --fail --location --progress-bar "$URL" --output "$DOWNLOAD"
  chmod +x "$DOWNLOAD"

  VERSION="$("$DOWNLOAD" -version)"
  echo "Version: $VERSION"

  mkdir -p "$DATA"
  "$DOWNLOAD" -data-dir "$DATA" -migrate-only

  if [[ -f "$BIN" ]]; then
    mv -f "$BIN" "$TEST_DIR/werkstatt-hub.previous"
  fi
  mv "$DOWNLOAD" "$BIN"
  trap - EXIT INT TERM
fi

mkdir -p "$DATA"
echo "Starte Werkstatt-Hub ..."
exec "$BIN" -data-dir "$DATA" ${PASSTHROUGH[@]+"${PASSTHROUGH[@]}"}
