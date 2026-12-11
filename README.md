# Werkstatt-Hub

**Der lokale Werkstattalltag. Auf einem Rechner. Ohne Cloud.**

Werkstatt-Hub bündelt Ideen, Aufgaben, Werkzeug, Verbrauchsmaterial und Wartung
in einer Web-App für Kfz-Werkstätten. Sie läuft als einzelner Go-Prozess mit
SQLite im lokalen Werkstattnetz – auf einem Linux-Rechner oder Raspberry Pi.

[![Release](https://img.shields.io/github/v/release/karst3nl/Werkstatt-Hub?label=Release&color=2ea44f)](https://github.com/karst3nl/Werkstatt-Hub/releases/latest)
[![CI](https://github.com/karst3nl/Werkstatt-Hub/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/karst3nl/Werkstatt-Hub/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-%E2%89%A51.26-00ADD8)](go.mod)
[![SQLite](https://img.shields.io/badge/SQLite-WAL-003B57)](docs/architektur.md)
[![Linux](https://img.shields.io/badge/Linux-AMD64%20%7C%20ARM64-555)](docs/betrieb-und-api.md)
[![Lizenz](https://img.shields.io/badge/Lizenz-MIT-2ea44f)](LICENSE)

[![Dashboard von Werkstatt-Hub](docs/images/startseite.png)](docs/images/startseite.png)

[Status](#status) · [Funktionen](#funktionen) · [Screenshots](#screenshots) ·
[Schnellstart](#schnellstart) · [Struktur](#projektstruktur) ·
[Dokumentation](#dokumentation) · [Roadmap](#roadmap)

> **Stand 0.1.1:** Das Grundgerüst steht. Dashboard, Systemstatus, SQLite-Basis,
> Migrationen, Tests und CI sind umgesetzt. Die Fachmodule werden jetzt Schritt
> für Schritt neu aufgebaut.

## Was ist Werkstatt-Hub?

Eine lokale Webanwendung für den Werkstattalltag. Keine Cloud, kein Abo, keine
Telemetrie. Alle Daten bleiben in einer SQLite-Datei auf dem eigenen Gerät.

- **Lokal:** Datenbank, Konfiguration und spätere Backups bleiben auf dem
  Rechner im Werkstattnetz.
- **Schnell:** Ein einzelnes Binary, kein Datenbankserver und kein
  Frontend-Build.
- **Nachvollziehbar:** Gemeinsame Benutzer-, Signatur- und Audit-Basis für alle
  kommenden Module.
- **Einfach:** Statisches HTML, CSS und Vanilla JavaScript; alle Dateien werden
  lokal ausgeliefert.

## Status

| Bereich | Stand |
| --- | --- |
| Grundgerüst, Dashboard, Systemstatus | ✅ umgesetzt |
| SQLite, Migrationen, Sicherung vor Upgrades | ✅ umgesetzt |
| Tests, CI, Makefile, Doku | ✅ umgesetzt |
| Benutzerverwaltung und Admin-Anmeldung | als Nächstes |
| Ideenboard, Aufgaben, Werkzeug, Material, Kummerkasten, Wartung | geplant |

Die fachlichen Regeln und der vollständige Anforderungsumfang stehen in
[AGENTS.md](AGENTS.md). Die Reihenfolge der Umsetzung steht in der
[Roadmap](docs/roadmap.md).

## Funktionen

| Bereich | Was bereits funktioniert |
| --- | --- |
| **Dashboard** | Modulübersicht, Systemstatus, Health-Anzeige und lokale Oberfläche |
| **API** | `GET /api/health` und `GET /api/dashboard` |
| **Datenbank** | SQLite im WAL-Modus, Fremdschlüssel, versionierte Migrationen mit Prüfsummen |
| **Sicherung** | Automatische Integritätsprüfung und Sicherung vor einem Schema-Upgrade |
| **Frontend** | Eingebettetes HTML, CSS und JavaScript ohne externe Abhängigkeiten |
| **Betrieb** | Datenverzeichnis außerhalb des Checkouts, systemd-Vorlage, AMD64- und ARM64-Builds |
| **Qualität** | Go-Tests, Race-Tests, Vet, JavaScript-Syntaxprüfung und Dokumentationslinkprüfung |

## Screenshots

| Desktop | Mobil |
| --- | --- |
| [![Dashboard am Desktop](docs/images/startseite.png)](docs/images/startseite.png) | [![Dashboard auf dem Smartphone](docs/images/startseite-mobil.png)](docs/images/startseite-mobil.png) |

Weitere Hinweise und Aufnahmedaten: [Screenshots](docs/screenshots.md).

## Schnellstart

### Lokaler Test ohne GitHub

Wenn der Projektordner bereits lokal liegt, reicht ein Befehl:

```sh
cd /home/karsten/coding/werkstatt-hub
./scripts/test-local.sh
```

Das Skript baut die Anwendung lokal, legt einen löschbaren Test-Datenordner
unter `${TMPDIR:-/tmp}/werkstatt-hub-test` an und startet den Server auf
**http://127.0.0.1:8080**. Es wird kein GitHub-Release und kein systemd
benötigt.

→ [Lokaler Test ohne GitHub](docs/lokal-testen.md)

### Sofort ausprobieren (Release)

Ein Befehl lädt das aktuelle Release und startet eine löschbare Testumgebung:

```sh
curl -fsSL https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/test-werkstatt-hub.sh | bash
```

Öffnen: **http://127.0.0.1:8080**

Der Ordner `./werkstatt-hub-test` enthält Programm und Daten und kann danach
komplett gelöscht werden. Wer das Skript herunterlädt, kann auch
`./test-werkstatt-hub.sh --reset` verwenden. So lädt man es vorher herunter:

```sh
curl --fail --location \
  https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/test-werkstatt-hub.sh \
  --output test-werkstatt-hub.sh
chmod +x test-werkstatt-hub.sh
./test-werkstatt-hub.sh
```

→ [Direktstart ohne systemd](docs/einfacher-start.md)

### Dauerbetrieb auf dem Raspberry Pi

```sh
curl --fail --location \
  https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/install-werkstatt-hub.sh \
  --output install-werkstatt-hub.sh
sudo bash install-werkstatt-hub.sh
```

Der Installer lädt das passende ARM64-Release, legt den Benutzer
`werkstatt-hub` an, installiert den systemd-Dienst und startet ihn. Danach ist
die App unter `http://<IP-des-Pi>:8080` erreichbar.

→ [Raspberry Pi und systemd](docs/raspberry-pi.md)

### Manuell aus dem Quellcode

Voraussetzung: **Go 1.26 oder neuer**. Für das erstmalige Laden der
Abhängigkeiten wird Internet benötigt. Die fertige Anwendung läuft offline.

```sh
git clone https://github.com/karst3nl/Werkstatt-Hub.git
cd Werkstatt-Hub
go mod download
go run .
```

Öffnen: **http://127.0.0.1:8080**

Die Datenbank wird beim ersten Start automatisch angelegt. Standardmäßig liegt
sie **außerhalb des Checkouts** unter `~/werkstatt-hub-data/`.

## Konfiguration

| Flag | Umgebung | Standard | Bedeutung |
| --- | --- | --- | --- |
| `-addr` | `WERKSTATT_HUB_ADDR` | `127.0.0.1:8080` | Listenadresse; für das Werkstattnetz z. B. `0.0.0.0:8080` |
| `-data-dir` | `WERKSTATT_HUB_DATA_DIR` | `~/werkstatt-hub-data` | Datenverzeichnis für SQLite und lokale Dateien |
| `-migrate-only` | – | `false` | Migrationen anwenden und ohne HTTP-Server beenden |
| `-version` | – | – | Build-Version ausgeben und beenden |

```sh
go run . -addr 0.0.0.0:8080 -data-dir ~/werkstatt-hub-data
```

Details: [Betrieb und HTTP-API](docs/betrieb-und-api.md).

## Projektstruktur

```text
main.go              Start, Flags, HTTP-Routen, Einbetten der Webdateien
startup.go           Datenverzeichnis und lokale Betriebspfade
static_cache.go      Cache-Regeln für CSS, JavaScript und HTML
internal/database/   SQLite öffnen, PRAGMAs, Migrationen, Sicherungen
internal/handlers/   JSON-API und statische Auslieferung
internal/system/     Datenverzeichnis, Umgebungsvariablen, Betriebsstatus
migrations/          Versionierte SQL-Migrationen und embed.go
web/                 HTML, CSS, JavaScript und Favicon
docs/                Architektur, Entwicklung, Betrieb, Roadmap und Screenshots
deploy/              systemd- und Umgebungsvorlagen
scripts/             Prüf-, Start- und Wiki-Skripte
```

## Technik

- **Backend:** Go ≥ 1.26 mit `net/http`, ohne Web-Framework.
- **Datenbank:** SQLite im WAL-Modus, versionierte SQL-Migrationen,
  Fremdschlüssel und transaktionale Vorgänge.
- **SQLite-Treiber:** `modernc.org/sqlite` (reines Go), Builds mit
  `CGO_ENABLED=0` für AMD64 und ARM64.
- **Frontend:** eingebettetes HTML, CSS und Vanilla JavaScript; kein
  Build-Schritt, kein SPA-Framework.
- **Auslieferung:** ein einzelnes Binary mit Webdateien und Migrationen.
- **Datenschutz:** keine Cloud, keine CDNs, keine externen Fonts, keine
  Telemetrie.

## Entwicklung

```sh
make test          # go test ./...
make race          # go test -race ./...
make vet           # go vet ./...
make check         # Vet, Doku-Links und JavaScript-Syntax
make build         # bin/werkstatt-hub (AMD64)
make build-arm64   # bin/werkstatt-hub-linux-arm64 (ARM64)
```

Voraussetzungen und Konventionen: [Entwicklung](docs/entwicklung.md) und
[CONTRIBUTING.md](CONTRIBUTING.md). Die Tests verwenden ausschließlich
temporäre Verzeichnisse. Datenbanken, Backups und lokale Konfigurationen dürfen
nicht versioniert werden.

## Dokumentation

| Thema | Einstieg |
| --- | --- |
| Einstieg | [Dokumentationsübersicht](docs/README.md) |
| Architektur | [Aufbau, Datenbank, Migrationen, Frontend](docs/architektur.md) |
| Entwicklung | [Lokales Setup, Tests, Konventionen](docs/entwicklung.md) |
| Betrieb | [Start, Datenverzeichnis, HTTP-API, systemd](docs/betrieb-und-api.md) |
| Installation | [Direktstart](docs/einfacher-start.md) · [Raspberry Pi](docs/raspberry-pi.md) |
| Screenshots | [Aufnahmen und Reproduktion](docs/screenshots.md) |
| Roadmap | [Reihenfolge der Module](docs/roadmap.md) |
| Wiki | [Wiki-Startseite](docs/wiki/Home.md) · [Wiki-Sync](docs/wiki-sync.md) |

## Roadmap

1. **Grundgerüst** – erledigt.
2. Benutzerverwaltung, Rollen und Admin-Anmeldung.
3. Gemeinsame Beitragsbasis mit Signaturen, Audit, Kommentaren und Prioritäten.
4. Ideenboard.
5. Aufgabenboard mit Erinnerungen und Abnahme.
6. Werkzeugbestand, Meldungen und Anschaffungen.
7. Verbrauchsmaterialien mit Bestandswarnungen.
8. Kummerkasten.
9. Werkstattwartung.
10. Pi-Deployment, Backups und Feinschliff.

## Mitmachen

Fehler oder Ideen als [Issue](https://github.com/karst3nl/Werkstatt-Hub/issues)
melden. Vor Änderungen [AGENTS.md](AGENTS.md) und
[CONTRIBUTING.md](CONTRIBUTING.md) lesen. In Tests, Screenshots und
Fehlerberichten nur **fiktive Daten** verwenden.

Sicherheitslücken bitte vertraulich über [SECURITY.md](SECURITY.md) melden.
Änderungen an der App: [CHANGELOG.md](CHANGELOG.md).

## Lizenz

[MIT-Lizenz](LICENSE) – kommerzielle Nutzung, Änderung und Weitergabe erlaubt.
Hinweise zu eingebetteten Bibliotheken: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
