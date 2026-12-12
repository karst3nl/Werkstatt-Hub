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
[![Lizenz](https://img.shields.io/badge/Lizenz-AGPLv3-2ea44f)](LICENSE)

[![Dashboard von Werkstatt-Hub](docs/images/startseite.png)](docs/images/startseite.png)

[Status](#status) · [Funktionen](#funktionen) · [Screenshots](#screenshots) ·
[Schnellstart](#schnellstart) · [Struktur](#projektstruktur) ·
[Dokumentation](#dokumentation) · [Roadmap](#roadmap)

> **Stand:** Grundgerüst, Administration, Ideenboard und Aufgabenboard sind im
> Arbeitsstand umgesetzt. Dashboard, SQLite-Basis, Migrationen, Admin-Anmeldung,
> Benutzerverwaltung mit Azubi/Geselle/Büro, Namenssitzung, Signaturen, Audit,
> Kommentare, beide Prioritäten, Aufgaben mit Fälligkeit und Abnahme sind
> enthalten. Als Nächstes folgt der Werkzeugbestand.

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
| Benutzerverwaltung und Admin-Anmeldung | ✅ umgesetzt |
| Gemeinsame Beitragsbasis und Ideenboard | ✅ umgesetzt |
| Mitarbeiterarten Azubi, Geselle und Büro | ✅ umgesetzt |
| Aufgabenboard, Erinnerungen und Abnahme | ✅ umgesetzt |
| Tests, CI, Makefile, Doku | ✅ umgesetzt |
| Werkzeug, Material, Kummerkasten, Wartung | geplant |

Die fachlichen Regeln und der vollständige Anforderungsumfang stehen in
[AGENTS.md](AGENTS.md). Die Reihenfolge der Umsetzung steht in der
[Roadmap](docs/roadmap.md).

## Funktionen

| Bereich | Was bereits funktioniert |
| --- | --- |
| **Dashboard** | Kennzahlen, Bereiche, letzte Ideen, offene Aufgaben und Systemstatus auf einen Blick |
| **Administration** | Admin-Anmeldung, Pflicht-Passwortwechsel und Benutzerverwaltung mit Rollen und Mitarbeiterarten |
| **Ideenboard** | Ideen anlegen, kommentieren, priorisieren und Status führen |
| **Aufgabenboard** | Aufgaben zuweisen, Kanban-Status führen, Fälligkeiten behalten und signiert abnehmen |
| **Mitarbeiterarten** | Azubi, Geselle und Büro; Büro-Mitarbeiter handeln als Vorgesetzte |
| **Beitragsbasis** | Unveränderliche Signaturen, Audit-Log, Kommentare und zwei Prioritäten |
| **Namenssitzung** | Mitarbeiter und Vorgesetzte wählen ihren Namen ohne Passwort |
| **Sicherheit** | PBKDF2-SHA256, HttpOnly-/SameSite-Cookies, CSRF-Schutz und signierte Sitzungen |
| **API** | Health, Dashboard, Ideen, Aufgaben, Namenssitzung und geschützte Admin-Endpunkte |
| **Datenbank** | SQLite im WAL-Modus, Fremdschlüssel, versionierte Migrationen mit Prüfsummen |
| **Sicherung** | Automatische Integritätsprüfung und Sicherung vor einem Schema-Upgrade |
| **Frontend** | Eingebettetes HTML, CSS und JavaScript ohne externe Abhängigkeiten |
| **Oberfläche** | Menüleiste, responsive Seiten und eigene, lokal gestaltete Auswahlfelder |
| **Betrieb** | Datenverzeichnis außerhalb des Checkouts, systemd-Vorlage, AMD64- und ARM64-Builds |
| **Qualität** | Go-Tests, Race-Tests, Vet, JavaScript-Syntaxprüfung und Dokumentationslinkprüfung |

## Screenshots

| Desktop | Mobil |
| --- | --- |
| [![Dashboard am Desktop](docs/images/startseite.png)](docs/images/startseite.png) | [![Dashboard auf dem Smartphone](docs/images/startseite-mobil.png)](docs/images/startseite-mobil.png) |

| Administration | Ideenboard | Idee |
| --- | --- | --- |
| [![Admin-Anmeldung](docs/images/admin-login.png)](docs/images/admin-login.png) | [![Ideenboard](docs/images/ideenboard.png)](docs/images/ideenboard.png) | [![Idee mit Prioritäten](docs/images/idee.png)](docs/images/idee.png) |

| Aufgabenboard | Aufgabe |
| --- | --- |
| [![Aufgabenboard](docs/images/aufgabenboard.png)](docs/images/aufgabenboard.png) | [![Aufgabe mit Abnahme](docs/images/aufgabe.png)](docs/images/aufgabe.png) |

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

### Erste Anmeldung

Beim ersten Start wird das Konto **Admin** angelegt. Das zufällige
**Startpasswort** steht einmalig in der Serverkonsole. Danach:

1. **http://127.0.0.1:8080/admin** öffnen
2. mit `Admin` und dem Startpasswort anmelden
3. ein eigenes Passwort festlegen
4. Benutzer anlegen und verwalten

Das Ideenboard liegt unter **http://127.0.0.1:8080/ideas.html**. Dort können
Mitarbeiter und Vorgesetzte zusätzlich ihren Namen für Kommentare und
Bewertungen wählen.

Das Aufgabenboard liegt unter **http://127.0.0.1:8080/tasks.html**. Büro-
Mitarbeiter und Admins erstellen und übernehmen Aufgaben; Mitarbeiter führen
ihre eigenen Aufgaben und setzen die Mitarbeiter-Priorität.

Details: [Benutzer und Anmeldung](docs/benutzer-und-anmeldung.md) ·
[Ideenboard](docs/ideenboard.md) ·
[Aufgabenboard](docs/aufgabenboard.md).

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
| – | `WERKSTATT_HUB_SESSION_TTL` | `12h` | Sitzungsdauer, erlaubt 1s bis 168h |
| – | `WERKSTATT_HUB_SECURE_COOKIES` | `false` | Secure-Flag für Sitzungscookies hinter HTTPS |
| – | `WERKSTATT_HUB_PRIORITY_MIN` | `1` | Kleinste Prioritätsstufe |
| – | `WERKSTATT_HUB_PRIORITY_MAX` | `5` | Größte Prioritätsstufe |
| – | `WERKSTATT_HUB_TIMEZONE` | `Europe/Berlin` | Werkstatt-Zeitzone für Fälligkeiten |
| – | `WERKSTATT_HUB_REMINDER_DAYS` | `3` | Vorlauf für bald fällige Aufgaben (1–30 Tage) |

```sh
go run . -addr 0.0.0.0:8080 -data-dir ~/werkstatt-hub-data
```

Details: [Betrieb und HTTP-API](docs/betrieb-und-api.md).

## Projektstruktur

```text
main.go              Start, Flags, HTTP-Routen, Einbetten der Webdateien
startup.go           Datenverzeichnis und lokale Betriebspfade
static_cache.go      Cache-Regeln für CSS, JavaScript und HTML
internal/auth/       Passwort-Hashing, Tokens und Sitzungskryptografie
internal/database/   SQLite, Migrationen, Benutzer, Sitzungen und Audit-Log
internal/handlers/   JSON-API, Admin-Routen und statische Auslieferung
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
| Administration | [Benutzer und Anmeldung](docs/benutzer-und-anmeldung.md) |
| Ideenboard | [Ideen, Prioritäten, Kommentare und Rechte](docs/ideenboard.md) |
| Aufgabenboard | [Aufgaben, Fälligkeiten, Status und Abnahme](docs/aufgabenboard.md) |
| Installation | [Direktstart](docs/einfacher-start.md) · [Raspberry Pi](docs/raspberry-pi.md) |
| Screenshots | [Aufnahmen und Reproduktion](docs/screenshots.md) |
| Roadmap | [Reihenfolge der Module](docs/roadmap.md) |
| Wiki | [Wiki-Startseite](docs/wiki/Home.md) · [Wiki-Sync](docs/wiki-sync.md) |

## Roadmap

1. **Grundgerüst** – erledigt.
2. **Benutzerverwaltung, Rollen und Admin-Anmeldung** – erledigt.
3. **Gemeinsame Beitragsbasis** mit Signaturen, Audit, Kommentaren und Prioritäten – erledigt.
4. **Ideenboard** – erledigt.
5. **Mitarbeiterarten und Aufgabenboard** – erledigt.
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

[GNU Affero General Public License v3.0](LICENSE) – starkes Copyleft:
Änderungen und Weitergabe müssen unter derselben Lizenz erfolgen. Auch die
Nutzung über ein Netzwerk kann die Quellcode-Pflicht auslösen.

Copyright (C) 2026 karst3nl and contributors.

Hinweise zu eingebetteten Bibliotheken: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
Deren Lizenzen bleiben unverändert.
