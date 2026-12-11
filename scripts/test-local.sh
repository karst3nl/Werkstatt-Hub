#!/usr/bin/env bash
# Baut Werkstatt-Hub lokal aus dem Projektordner und startet einen Testserver.
# Es wird kein GitHub-Release und kein systemd benötigt.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

data_dir="${WERKSTATT_HUB_TEST_DIR:-${TMPDIR:-/tmp}/werkstatt-hub-test}"
binary="$root/bin/werkstatt-hub"
offline=0
reset=0
passthrough=()

usage() {
  cat <<'EOF'
Lokaler Test ohne GitHub

  ./scripts/test-local.sh                  bauen und Testserver starten
  ./scripts/test-local.sh --reset          Testdaten löschen
  ./scripts/test-local.sh --offline        ohne Netzzugriff bauen
  ./scripts/test-local.sh --data-dir PFAD  anderen Datenordner verwenden
  ./scripts/test-local.sh -- --addr ...    weitere Optionen weiterreichen

Standard-Datenordner: ${TMPDIR:-/tmp}/werkstatt-hub-test
Der Server läuft danach auf http://127.0.0.1:8080.
Beenden mit Strg+C.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --reset)
      reset=1
      shift
      ;;
    --offline)
      offline=1
      shift
      ;;
    --data-dir)
      [[ $# -ge 2 ]] || { echo "--data-dir benötigt einen Pfad" >&2; exit 1; }
      data_dir="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      passthrough+=("$@")
      break
      ;;
    *)
      passthrough+=("$1")
      shift
      ;;
  esac
done

if [[ $reset -eq 1 ]]; then
  rm -rf -- "$data_dir"
  echo "Testdaten gelöscht: $data_dir"
  exit 0
fi

if ! command -v go >/dev/null 2>&1; then
  echo "Go fehlt. Auf CachyOS installieren mit: sudo pacman -S --needed go" >&2
  exit 1
fi

# Kein automatischer Toolchain-Download aus dem Netz.
export GOTOOLCHAIN=local
if [[ $offline -eq 1 ]]; then
  export GOPROXY=off
fi

echo "Baue Werkstatt-Hub lokal …"
mkdir -p "$root/bin"
CGO_ENABLED=0 go build -trimpath -o "$binary" .
mkdir -p "$data_dir"

addr="127.0.0.1:8080"
for ((i = 0; i < ${#passthrough[@]}; i++)); do
  case "${passthrough[$i]}" in
    --addr=*|-addr=*)
      addr="${passthrough[$i]#*=}"
      ;;
    --addr|-addr)
      if [[ $((i + 1)) -lt ${#passthrough[@]} ]]; then
        addr="${passthrough[$((i + 1))]}"
      fi
      ;;
  esac
done
echo
echo "Datenordner: $data_dir"
echo "Öffnen:      http://${addr/0.0.0.0/127.0.0.1}"
echo "Beenden:     Strg+C"
echo
exec "$binary" -data-dir "$data_dir" ${passthrough[@]+"${passthrough[@]}"}
