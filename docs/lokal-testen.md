# Lokaler Test ohne GitHub

Diese Anleitung startet Werkstatt-Hub direkt aus dem lokalen Projektordner.
Es wird **kein GitHub-Release, kein Download-Skript und kein systemd** benötigt.
Die Anwendung wird lokal gebaut und mit einem löschbaren Test-Datenordner
gestartet.

## Voraussetzungen

- Linux (CachyOS, Arch oder vergleichbar)
- Go 1.26 oder neuer
- Der Projektordner liegt lokal auf dem Rechner

Go einmalig installieren:

```sh
sudo pacman -S --needed go
go version
```

Die Ausgabe sollte `go1.26` oder neuer zeigen.

## In den Projektordner wechseln

```sh
cd /home/karsten/coding/werkstatt-hub
```

Passe den Pfad an, falls dein Ordner anders heißt.

## Server starten

```sh
./scripts/test-local.sh
```

Das Skript macht automatisch:

1. Es baut die Anwendung nach `bin/werkstatt-hub`.
2. Es legt den Test-Datenordner `${TMPDIR:-/tmp}/werkstatt-hub-test` an.
3. Es startet den Server auf **http://127.0.0.1:8080**.

Danach im Browser öffnen:

**http://127.0.0.1:8080**

Beenden mit `Strg+C` im Terminal.

## Was du testen kannst

- Dashboard mit Modulübersicht
- Systemstatus und Health-Anzeige
- Health-API: <http://127.0.0.1:8080/api/health>
- Dashboard-API: <http://127.0.0.1:8080/api/dashboard>
- Fehlerseite für unbekannte Pfade
- Admin-Anmeldung unter <http://127.0.0.1:8080/admin>
- Benutzerverwaltung nach dem Passwortwechsel

Das Dashboard ist ohne Anmeldung erreichbar. Für die Administration gilt:

1. Beim ersten Start steht das zufällige **Admin-Startpasswort** im Terminal.
2. `/admin` öffnen.
3. Mit `Admin` und dem Startpasswort anmelden.
4. Ein eigenes Passwort festlegen.
5. Benutzer anlegen und verwalten.

Details: [Benutzer und Anmeldung](benutzer-und-anmeldung.md).

## Testdaten löschen

Nach dem Beenden des Servers:

```sh
./scripts/test-local.sh --reset
```

Damit wird der Test-Datenordner gelöscht. Beim nächsten Start wird eine frische
Datenbank angelegt.

## Anderer Port

Falls Port 8080 bereits belegt ist:

```sh
./scripts/test-local.sh -- --addr 127.0.0.1:8081
```

Dann im Browser `http://127.0.0.1:8081` öffnen.

## Anderer Datenordner

```sh
./scripts/test-local.sh --data-dir /tmp/mein-werkstatt-test
```

Der Ordner wird angelegt, falls er noch nicht existiert.

## Ganz ohne Netzwerk bauen

Wenn die Go-Abhängigkeiten bereits im lokalen Modul-Cache liegen:

```sh
./scripts/test-local.sh --offline
```

`--offline` setzt `GOPROXY=off`. Das Skript baut dann ausschließlich aus dem
lokalen Projekt und dem lokalen Go-Modul-Cache. Es wird kein GitHub und kein
Go-Proxy kontaktiert.

Falls die Meldung `module lookup disabled by GOPROXY=off` erscheint, fehlen die
Abhängigkeiten noch im Cache. Dann einmal ohne `--offline` starten; dabei werden
die Go-Module einmalig geladen. Danach funktioniert der Offline-Start.

## Ohne Skript starten

Alternativ direkt mit Go:

```sh
go run .
```

Das nutzt den Standard-Datenordner `~/werkstatt-hub-data` und denselben Port
`127.0.0.1:8080`.

## Häufige Probleme

| Problem | Lösung |
| --- | --- |
| `go: command not found` | `sudo pacman -S --needed go` |
| Port 8080 belegt | `./scripts/test-local.sh -- --addr 127.0.0.1:8081` |
| `module lookup disabled by GOPROXY=off` | Einmal ohne `--offline` starten |
| Browser zeigt alte Daten | Server beenden, `./scripts/test-local.sh --reset`, neu starten |
| Datenbank versehentlich im Projekt? | Der Test nutzt `${TMPDIR:-/tmp}/werkstatt-hub-test`, nicht das Repository |

## Was das Skript nicht macht

- Es lädt nichts von GitHub.
- Es installiert keinen systemd-Dienst.
- Es ändert keine Systemdateien.
- Es verwendet keinen festen Produktions-Datenordner.
