# Wiki-Abgleich

Die Dateien unter `docs/` sind die Quelldateien für das
[Dokumentations-Wiki](https://github.com/karst3nl/Werkstatt-Hub/wiki). Der
Abgleich läuft lokal über `scripts/sync-wiki.sh`; CI und Release-Workflow
veröffentlichen nur Binärdateien und keine Wiki-Seiten.

## Ablauf

Voraussetzung: Python 3, Git und Zugriff auf das Wiki-Repository. Das Ziel ist
standardmäßig `/tmp/werkstatt-hub-wiki` und lässt sich über `WIKI_DIR` ändern.

1. Änderungen unter `docs/` lokal prüfen und committen.
2. Vorschau ohne Schreiben erzeugen:

   ```bash
   ./scripts/sync-wiki.sh --dry-run
   ```

3. Wiki-Repository klonen beziehungsweise aktualisieren und Änderungen lokal
   committen:

   ```bash
   ./scripts/sync-wiki.sh
   ```

   Ohne `--push` wird nur im lokalen Wiki-Repository committet.

4. Erst nach Prüfung veröffentlichen:

   ```bash
   ./scripts/sync-wiki.sh --push
   ```

`--push` committet die geänderten Seiten und pusht sie anschließend. Eine eigene
Commit-Nachricht ist mit `--message "…"` möglich. Zugangsdaten kommen aus der
lokalen Git-Konfiguration.

## Seiten-Mapping

Maßgeblich ist `docs/wiki-map.tsv`. Relative `.md`-Links werden anhand dieser
Tabelle in Wiki-Seiten umgeschrieben; der Anker hinter `#` bleibt erhalten.

| Quelldatei | Wiki-Seite |
| --- | --- |
| `docs/architektur.md` | `Architektur` |
| `docs/entwicklung.md` | `Entwicklung` |
| `docs/betrieb-und-api.md` | `Betrieb-und-API` |
| `docs/benutzer-und-anmeldung.md` | `Benutzer-und-Anmeldung` |
| `docs/ideenboard.md` | `Ideenboard` |
| `docs/einfacher-start.md` | `Direktstart` |
| `docs/lokal-testen.md` | `Lokaler-Test` |
| `docs/raspberry-pi.md` | `Raspberry-Pi` |
| `docs/screenshots.md` | `Screenshots` |
| `docs/roadmap.md` | `Roadmap` |
| `docs/wiki-sync.md` | `Wiki-Sync` |

Zusätzlich werden die vorbereiteten Seiten unter `docs/wiki/` übernommen:
`Home`, `_Sidebar` und `_Footer`. Diese Seiten dürfen Wiki-relative Links wie
`(Direktstart)` enthalten.

`docs/README.md` ist die Übersicht im Repository und wird nicht als eigene
Wiki-Seite gespiegelt. Die Wiki-Startseite ist `docs/wiki/Home.md`.

## Link-Regeln

- Links innerhalb der gemappten `docs/`-Dateien werden auf Wiki-Seiten
  umgeschrieben.
- `README.md` wird auf den GitHub-README verlinkt.
- Bilder unter `docs/images/` werden auf die Rohdatei im `main`-Branch verlinkt.
- Externe `http://`- und `https://`-Links bleiben unverändert.
- Nicht gemappte lokale Ziele werden als Warnung gemeldet.
- `docs/` bleibt die einzige Quelle. Das Wiki wird nicht von Hand gepflegt.

## Keine Auto-Pushes

Der Abgleich ist ein bewusster lokaler Schritt. CI und Release-Pipeline pushen
weder Wiki-Seiten noch Dokumentationszweige. Ein fehlgeschlagener oder
unvollständiger Abgleich bleibt dadurch sichtbar und kann vor dem Push korrigiert
werden.
