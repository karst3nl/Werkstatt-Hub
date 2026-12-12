# Dokumentation

Der [Projekt-README](../README.md) erklärt in Kurzform, was die App ist, wie sie
gestartet wird und welche Struktur das Repository hat. Hier stehen die Details.

## Einstieg

| Dokument | Inhalt |
| --- | --- |
| [Architektur](architektur.md) | Aufbau, Schichten, Datenbank, Migrationen und Frontend |
| [Entwicklung](entwicklung.md) | Lokales Setup, Tests, Konventionen und neue Module |
| [Betrieb und HTTP-API](betrieb-und-api.md) | Start, Datenverzeichnis, Endpunkte, Migrationen und systemd |
| [Benutzer und Anmeldung](benutzer-und-anmeldung.md) | Admin-Login, Passwortwechsel und Benutzerverwaltung |
| [Roadmap](roadmap.md) | Reihenfolge der Module und Abnahmekriterien |

## Werkstattfunktionen

| Dokument | Inhalt |
| --- | --- |
| [Ideenboard](ideenboard.md) | Ideen, Namenssitzung, Status, Prioritäten, Kommentare und Rechte |
| [Aufgabenboard](aufgabenboard.md) | Aufgaben, Zuweisung, Fälligkeiten, Status, Prioritäten und Abnahme |

## Installation und Betrieb

| Dokument | Inhalt |
| --- | --- |
| [Lokaler Test ohne GitHub](lokal-testen.md) | Schritt für Schritt aus dem lokalen Projektordner |
| [Direktstart](einfacher-start.md) | Lokal starten, Testdatenordner und eigener Datenordner |
| [Raspberry Pi und systemd](raspberry-pi.md) | ARM64-Build, Installation, Dienst, Logs und Sicherung |
| [Screenshots](screenshots.md) | Aufnahmedaten und Reproduktion |

## Projekt und Wiki

| Dokument | Inhalt |
| --- | --- |
| [Wiki-Startseite](wiki/Home.md) | Einstieg für das GitHub-Wiki |
| [Wiki-Abgleich](wiki-sync.md) | `docs/` lokal in das Wiki übertragen |

## Grundsätze

- Alles läuft lokal im Werkstattnetz. Keine Cloud, keine CDNs und keine
  Telemetrie.
- SQLite ist die einzige Datenquelle. Schemaänderungen laufen ausschließlich
  über versionierte Migrationen.
- Das Frontend ist statisches HTML, CSS und JavaScript ohne Build-Schritt.
- Jedes Fachmodul bekommt ein eigenes Paket unter `internal/`, nutzt aber die
  gemeinsame Benutzer-, Audit- und Prioritätsbasis.
- In Tests, Screenshots und Fehlerberichten nur fiktive Daten verwenden.
