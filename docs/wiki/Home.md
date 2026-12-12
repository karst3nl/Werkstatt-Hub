# Werkstatt-Hub

**Der lokale Werkstattalltag. Auf einem Rechner. Ohne Cloud.**

Werkstatt-Hub ist eine lokale Web-App für Kfz-Werkstätten. Ideen, Aufgaben,
Werkzeug, Verbrauchsmaterial und Wartung sollen an einem Ort zusammenlaufen –
ohne Cloud, ohne Abo und ohne Telemetrie.

![Dashboard mit dem aktuellen Grundgerüst](https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/docs/images/startseite.png)

**Aktuelle Version:** [v0.2.1](https://github.com/karst3nl/Werkstatt-Hub/releases/tag/v0.2.1) ·
[Repository](https://github.com/karst3nl/Werkstatt-Hub) ·
[Issues](https://github.com/karst3nl/Werkstatt-Hub/issues) ·
[README](https://github.com/karst3nl/Werkstatt-Hub#readme)

## Schnellstart

Ein Befehl lädt das aktuelle Release und startet eine löschbare Testumgebung:

```sh
curl -fsSL https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/test-werkstatt-hub.sh | bash
```

| Ziel | Anleitung |
| --- | --- |
| Erste Admin-Anmeldung | [Benutzer und Anmeldung](Benutzer-und-Anmeldung) |
| Ideen, Prioritäten und Kommentare | [Ideenboard](Ideenboard) |
| Aufgaben, Fälligkeiten und Abnahme | [Aufgabenboard](Aufgabenboard) |
| Lokaler Test ohne GitHub | [Lokaler Test](Lokaler-Test) |
| Lokal starten | [Direktstart](Direktstart) |
| Dauerbetrieb auf dem Raspberry Pi | [Raspberry Pi und systemd](Raspberry-Pi) |
| API und Datenverzeichnis | [Betrieb und API](Betrieb-und-API) |
| Screenshots | [Screenshots](Screenshots) |

## Status

Das **Grundgerüst** ist umgesetzt:

- Dashboard und Systemstatus
- Admin-Anmeldung mit Startpasswort und Pflicht-Passwortwechsel
- Benutzerverwaltung mit Rollen, Mitarbeiterarten und Sitzungswiderruf
- Ideenboard mit Namenssitzung, Signaturen, Kommentaren und zwei Prioritäten
- Aufgabenboard mit Zuweisung, Fälligkeiten, Kanban-Status und Abnahme
- SQLite im WAL-Modus
- versionierte Migrationen mit Prüfsummen und Sicherung
- Health-, Dashboard- und Admin-API
- statisches Frontend ohne Build-Schritt
- Tests, CI, Makefile und systemd-Vorlage

Die Fachmodule folgen Schritt für Schritt. Die Reihenfolge steht in der
[Roadmap](Roadmap).

## Technik und Entwicklung

- [Benutzer und Anmeldung](Benutzer-und-Anmeldung) – Admin-Login und Benutzerverwaltung
- [Ideenboard](Ideenboard) – Ideen, Namenssitzung, Prioritäten und Kommentare
- [Aufgabenboard](Aufgabenboard) – Aufgaben, Fälligkeiten und Abnahme
- [Architektur](Architektur) – Aufbau, Datenbank, Migrationen und Frontend
- [Entwicklung](Entwicklung) – lokales Setup, Tests und Konventionen
- [Betrieb und API](Betrieb-und-API) – Start, Datenverzeichnis und Endpunkte
- [Wiki-Sync](Wiki-Sync) – Dokumentation in das Wiki übertragen

## Grundsätze

- Alle Daten bleiben lokal in SQLite.
- Der Server lauscht standardmäßig nur auf `127.0.0.1`.
- Keine externen Dienste, CDNs oder Telemetrie.
- Backups enthalten Werkstattdaten und gehören nicht in Git oder öffentliche
  Fehlerberichte.
- In Tests, Screenshots und Fehlerberichten nur fiktive Daten verwenden.
