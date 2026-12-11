#!/usr/bin/env bash
# Synchronisiert docs/ in das GitHub-Wiki. Details: docs/wiki-sync.md
set -euo pipefail
exec python3 "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/wiki_sync.py" "$@"
