#!/usr/bin/env bash
# Prüft lokale Markdown-Links in README.md und docs/**/*.md.
# Externe Ziele (http/https/mailto/tel), reine Anker und absolute Pfade werden
# übersprungen. Fehlende lokale Ziele führen zu Exitcode 1.

set -u

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root" || exit 2

errors=0
warnings=0
checked=0

fail() {
  errors=$((errors + 1))
  printf 'FEHLER: %s\n' "$*" >&2
}

warn() {
  warnings=$((warnings + 1))
  printf 'HINWEIS: %s\n' "$*" >&2
}

if [[ ! -f README.md ]]; then
  fail "README.md fehlt"
fi
if [[ ! -d docs ]]; then
  fail "docs/ fehlt"
fi

files=()
if [[ -f README.md ]]; then
  files+=("README.md")
fi
if [[ -d docs ]]; then
  while IFS= read -r file; do
    [[ "$file" == docs/wiki/* ]] && continue
    files+=("$file")
  done < <(find docs -type f -name '*.md' | sort)
fi

for file in "${files[@]}"; do
  dir="$(dirname "$file")"

  while IFS= read -r hit; do
    [[ -z "$hit" ]] && continue
    line="${hit%%:*}"
    match="${hit#*:}"

    target="${match#](}"
    target="${target%)}"
    target="${target#"${target%%[![:space:]]*}"}"
    target="${target%"${target##*[![:space:]]}"}"
    target="${target#<}"
    target="${target%>}"
    target="${target%%[[:space:]]*}"

    case "$target" in
      ''|'#'*|http://*|https://*|mailto:*|tel:*|/*) continue ;;
    esac

    target="${target%%#*}"
    target="${target%%\?*}"
    target="${target//%20/ }"
    [[ -z "$target" ]] && continue

    checked=$((checked + 1))

    if [[ ! -e "$dir/$target" ]]; then
      fail "$file:$line -> '$target' existiert nicht"
    fi
  done < <(grep -noE '\]\([^)]+\)' "$file" || true)
done

if [[ -f docs/wiki-map.tsv ]]; then
  while IFS=$'\t' read -r source page; do
    [[ -z "$source" || "$source" == \#* ]] && continue
    if [[ ! -f "$source" ]]; then
      fail "Wiki-Mapping: Quelle '$source' existiert nicht"
    fi
    if [[ -z "$page" ]]; then
      fail "Wiki-Mapping: Zielseite für '$source' fehlt"
    fi
  done < <(grep -v '^[[:space:]]*$' docs/wiki-map.tsv)
fi

if [[ -f docs/README.md ]]; then
  for file in docs/*.md; do
    [[ -f "$file" ]] || continue
    base="$(basename "$file")"
    [[ "$base" == "README.md" ]] && continue

    count="$(grep -oF "]($base" docs/README.md | wc -l | tr -d '[:space:]')"
    if [[ "$count" -eq 0 ]]; then
      warn "docs/$base ist nicht in docs/README.md verlinkt"
    elif [[ "$count" -gt 1 ]]; then
      warn "docs/$base ist mehrfach in docs/README.md verlinkt"
    fi
  done
else
  warn "docs/README.md fehlt; Verweisprüfung übersprungen"
fi

if [[ "$errors" -gt 0 ]]; then
  printf '\n%d lokale Link(s) geprüft, %d Fehler, %d Hinweis(e).\n' "$checked" "$errors" "$warnings" >&2
  exit 1
fi

printf 'Dokumentation OK: %d lokale Link(s) geprüft, %d Hinweis(e).\n' "$checked" "$warnings"
