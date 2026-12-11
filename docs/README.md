# Dokumentation

Der [Projekt-README](../README.md) erklärt in Kurzform, was die App ist, wie sie
gestartet wird und welche Struktur das Repository hat. Hier stehen die Details.

## Einstieg

| Dokument | Inhalt |
| --- | --- |
| [Architektur](architektur.md) | Aufbau, Schichten, Datenbank, Migrationen und Frontend |
| [Entwicklung](entwicklung.md) | Lokales Setup, Tests, Konventionen und neue Module |
| [Betrieb und HTTP-API](betrieb-und-api.md) | Start, Datenverzeichnis, Endpunkte, Migrationen und systemd |
| [Roadmap](roadmap.md) | Reihenfolge der Module und Abnahmekriterien |

## Grundsätze

- Alles Läuft lokal im Werkstattnetz. Keine Cloud, keine CDNs und keine
  Telemetrie.
- SQLite ist die einzige Datenquelle. Schemaänderungen laufen ausschließlich
  über versionierte Migrationen.
- Das Frontend ist statisches HTML, CSS und JavaScript ohne Build-Schritt.
- Jedes Fachmodul bekommt ein eigenes Paket unter `internal/`, nutzt aber die
  gemeinsame Benutzer-, Audit- und Prioritätsbasis.
