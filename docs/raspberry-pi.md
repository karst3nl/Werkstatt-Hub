# Raspberry Pi und systemd

Werkstatt-Hub läuft als einzelner Go-Prozess auf einem Raspberry Pi mit
64-Bit-Linux.

## Voraussetzungen

- Raspberry Pi mit 64-Bit-Linux (ARM64)
- Beschreibbarer Datenordner, idealerweise auf einer SSD
- Netzwerkzugang im Werkstattnetz
- Kein Internetzugang im laufenden Betrieb erforderlich

## Schnellinstallation

Ein Befehl lädt das ARM64-Release, legt den Dienstbenutzer an, installiert den
systemd-Dienst und startet ihn:

```sh
curl --fail --location \
  https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/install-werkstatt-hub.sh \
  --output install-werkstatt-hub.sh
sudo bash install-werkstatt-hub.sh
```

Der Installer prüft die Architektur, installiert nach
`/opt/werkstatt-hub/bin`, legt die Daten unter `/var/lib/werkstatt-hub` an und
startet den Dienst. Am Ende wird die Adresse im Werkstattnetz angezeigt.

Update auf eine neue Version:

```sh
sudo bash install-werkstatt-hub.sh
```

Dienst und Programm entfernen, Daten behalten:

```sh
sudo bash install-werkstatt-hub.sh --uninstall
```

## Manuelle Installation

Falls der Installer nicht verwendet werden soll, lässt sich der Dienst auch
manuell über die Vorlagen unter `deploy/` einrichten.

### Binary bauen

Auf einem Entwicklungsrechner mit Go 1.26 oder neuer:

```sh
make build-arm64
```

Das Ergebnis liegt unter `bin/werkstatt-hub-linux-arm64`. Alternativ das
passende Release-Binary von GitHub laden.

### Dienst einrichten

```sh
sudo useradd --system --home /var/lib/werkstatt-hub --shell /usr/sbin/nologin werkstatt-hub
sudo mkdir -p /opt/werkstatt-hub/bin
sudo install -m 0755 werkstatt-hub-linux-arm64 /opt/werkstatt-hub/bin/werkstatt-hub
sudo install -d -m 0700 -o werkstatt-hub -g werkstatt-hub /var/lib/werkstatt-hub
sudo install -d -m 0755 /etc/werkstatt-hub
sudo install -m 0644 deploy/werkstatt-hub.env.example /etc/werkstatt-hub/werkstatt-hub.env
sudo install -m 0644 deploy/werkstatt-hub.service /etc/systemd/system/werkstatt-hub.service
```

Bei Bedarf die Adresse und Go-Limits in
`/etc/werkstatt-hub/werkstatt-hub.env` anpassen.

## Dienst starten

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now werkstatt-hub
sudo systemctl status werkstatt-hub
```

Die App ist danach unter `http://<IP-des-Pi>:8080` erreichbar. Beim ersten Start
steht das zufällige Admin-Startpasswort im Dienstprotokoll:

```sh
sudo journalctl -u werkstatt-hub | grep Startpasswort
```

Danach `http://<IP-des-Pi>:8080/admin` öffnen und das Passwort ändern.

## Logs und Health

```sh
sudo journalctl -u werkstatt-hub -f
curl -fsS http://127.0.0.1:8080/api/health
```

## Daten und Sicherung

Der Dienst verwendet `-data-dir /var/lib/werkstatt-hub`. Dort liegen die
SQLite-Datei und bei laufendem Betrieb die WAL-Dateien.

Für eine Sicherung:

```sh
sudo systemctl stop werkstatt-hub
sudo tar -C /var/lib -czf /pfad/werkstatt-hub-backup.tar.gz werkstatt-hub
sudo systemctl start werkstatt-hub
```

Backups enthalten alle Werkstattdaten und gehören nicht in das Repository oder
in öffentliche Fehlerberichte.

## Update

```sh
sudo systemctl stop werkstatt-hub
sudo install -m 0755 werkstatt-hub-linux-arm64 /opt/werkstatt-hub/bin/werkstatt-hub
sudo systemctl start werkstatt-hub
```

Beim Start prüft die App das Schema. Vor einem Upgrade einer bestehenden
Datenbank wird automatisch eine Sicherung angelegt. Bei einem Fehler startet
die App nicht mit einem halb migrierten Stand.

## Grenzen dieses Stands

- Kein geführter SSD-Installer
- Kein automatischer GitHub-Updater
- Keine Backup-Rotation und kein NAS-Ziel
- Noch kein Login; das Dashboard ist im Werkstattnetz offen lesbar

Diese Punkte folgen gemäß [Roadmap](roadmap.md).
