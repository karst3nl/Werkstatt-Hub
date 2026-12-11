#!/usr/bin/env bash
# Baut Werkstatt-Hub und startet den Server mit einem löschbaren Testdatenordner.
# Der Server läuft im Vordergrund und wird mit Strg+C beendet.

set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

data_dir="${WERKSTATT_HUB_TEST_DIR:-${TMPDIR:-/tmp}/werkstatt-hub-test}"
binary="$root/bin/werkstatt-hub"

printf 'Baue Werkstatt-Hub …\n'
mkdir -p "$root/bin"
CGO_ENABLED=0 go build -trimpath -o "$binary" .

printf 'Starte mit Datenordner: %s\n' "$data_dir"
printf 'Öffnen: http://127.0.0.1:8080\n\n'
exec "$binary" -data-dir "$data_dir"
