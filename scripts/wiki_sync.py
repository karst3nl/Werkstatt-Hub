#!/usr/bin/env python3
"""Synchronisiert docs/ in das GitHub-Wiki von Werkstatt-Hub."""

from __future__ import annotations

import argparse
import os
import posixpath
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MAP_FILE = ROOT / "docs" / "wiki-map.tsv"
WIKI_REMOTE = "https://github.com/karst3nl/Werkstatt-Hub.wiki.git"
REPO_URL = "https://github.com/karst3nl/Werkstatt-Hub"
RAW_URL = "https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/"
WIKI_DIR = Path(os.environ.get("WIKI_DIR", "/tmp/werkstatt-hub-wiki"))

LINK_RE = re.compile(r"\]\(([^)\s]+)(?:\s+\"[^\"]*\")?\)")
IMG_RE = re.compile(r'(<img\s+[^>]*src=")([^"]+)(")', re.IGNORECASE)


def run(*args: str, cwd: Path | None = None, dry_run: bool = False) -> None:
    if dry_run:
        print("+", " ".join(args))
        return
    subprocess.run(args, cwd=cwd, check=True)


def load_mapping() -> dict[str, str]:
    mapping: dict[str, str] = {}
    for line in MAP_FILE.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        source, page = line.split("\t", 1)
        mapping[source.strip()] = page.strip()
    return mapping


def wiki_target(target: str, source: Path, mapping: dict[str, str]) -> str:
    if not target or target.startswith(("#", "/", "http://", "https://", "mailto:", "tel:")):
        return target
    base, sep, anchor = target.partition("#")
    if not base:
        return target
    source_dir = source.parent.relative_to(ROOT)
    resolved = posixpath.normpath(posixpath.join(source_dir.as_posix(), base))
    resolved_path = ROOT / resolved
    if resolved.startswith("docs/images/") or resolved.startswith("images/"):
        return RAW_URL + resolved + (sep + anchor if sep else "")
    if resolved in mapping:
        return mapping[resolved] + (sep + anchor if sep else "")
    if resolved == "README.md":
        return REPO_URL + "#readme"
    if resolved.startswith("docs/archiv/"):
        return REPO_URL + "/blob/main/" + resolved + (sep + anchor if sep else "")
    if resolved_path.is_file():
        return REPO_URL + "/blob/main/" + resolved + (sep + anchor if sep else "")
    print(f"WARNUNG: Linkziel nicht gemappt: {source.relative_to(ROOT)} -> {target}", file=sys.stderr)
    return target


def rewrite(content: str, source: Path, mapping: dict[str, str]) -> str:
    def repl(match: re.Match[str]) -> str:
        return "](" + wiki_target(match.group(1), source, mapping) + ")"

    content = LINK_RE.sub(repl, content)

    def img_repl(match: re.Match[str]) -> str:
        target = wiki_target(match.group(2), source, mapping)
        return match.group(1) + target + match.group(3)

    return IMG_RE.sub(img_repl, content)


def ensure_wiki(dry_run: bool) -> None:
    if dry_run:
        return
    if (WIKI_DIR / ".git").is_dir():
        run("git", "pull", "--ff-only", cwd=WIKI_DIR)
    elif WIKI_DIR.exists() and any(WIKI_DIR.iterdir()):
        sys.exit(f"Wiki-Ziel ist kein Git-Repository: {WIKI_DIR}")
    else:
        WIKI_DIR.parent.mkdir(parents=True, exist_ok=True)
        run("git", "clone", "--depth", "1", WIKI_REMOTE, str(WIKI_DIR))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dry-run", action="store_true", help="nur Änderungen anzeigen")
    parser.add_argument("--push", action="store_true", help="Wiki-Repository committen und pushen")
    parser.add_argument("--message", default="Wiki aktualisieren", help="Commit-Nachricht")
    args = parser.parse_args()

    mapping = load_mapping()
    missing = [source for source in mapping if not (ROOT / source).is_file()]
    if missing:
        for source in missing:
            print(f"FEHLER: Quelle fehlt: {source}", file=sys.stderr)
        return 1

    ensure_wiki(args.dry_run)
    changed: list[str] = []
    expected_pages = set(mapping.values()) | {"Home", "_Sidebar", "_Footer"}

    for source, page in mapping.items():
        source_path = ROOT / source
        content = source_path.read_text(encoding="utf-8")
        if source.startswith("docs/wiki/"):
            rendered = content
        else:
            rendered = rewrite(content, source_path, mapping)
        target = WIKI_DIR / f"{page}.md"
        previous = target.read_text(encoding="utf-8") if target.is_file() else None
        if previous != rendered:
            changed.append(f"{page}.md")
            if not args.dry_run:
                target.write_text(rendered, encoding="utf-8")

    for name in ("Home", "_Sidebar", "_Footer"):
        source = ROOT / "docs" / "wiki" / f"{name}.md"
        content = source.read_text(encoding="utf-8")
        target = WIKI_DIR / f"{name}.md"
        previous = target.read_text(encoding="utf-8") if target.is_file() else None
        if previous != content:
            changed.append(f"{name}.md")
            if not args.dry_run:
                target.write_text(content, encoding="utf-8")

    if args.dry_run:
        print(f"Wiki-Ziel: {WIKI_DIR}")
        print("Geänderte Seiten:", ", ".join(changed) if changed else "keine")
        return 0

    unresolved = []
    for path in WIKI_DIR.glob("*.md"):
        for match in LINK_RE.finditer(path.read_text(encoding="utf-8")):
            target = match.group(1).partition("#")[0]
            if target.endswith(".md") and not target.startswith(("http://", "https://")):
                unresolved.append(f"{path.name} -> {target}")
    if unresolved:
        print("WARNUNG: Nicht aufgelöste Markdown-Links:", file=sys.stderr)
        for item in unresolved:
            print("  " + item, file=sys.stderr)

    if not changed:
        print("Wiki ist bereits aktuell.")
        return 0
    print("Geänderte Seiten:", ", ".join(changed))
    run("git", "add", "-A", cwd=WIKI_DIR)
    run("git", "commit", "-m", args.message, cwd=WIKI_DIR)
    if args.push:
        run("git", "push", cwd=WIKI_DIR)
    else:
        print("Nicht gepusht. Mit --push veröffentlichen.")
    print("Erwartete Wiki-Seiten:", len(expected_pages))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
