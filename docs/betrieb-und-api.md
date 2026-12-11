# Betrieb und HTTP-API

## Start

```sh
go run .
# oder nach dem Build:
./bin/werkstatt-hub -addr 0.0.0.0:8080 -data-dir /var/lib/werkstatt-hub
```

Der Server beendet laufende Anfragen bei `SIGINT` und `SIGTERM` geordnet.

## Datenverzeichnis

Reihenfolge der Ermittlung:

1. Flag `-data-dir`
2. Umgebungsvariable `WERKSTATT_HUB_DATA_DIR`
3. Standardwert `~/werkstatt-hub-data` im Home-Verzeichnis

Das Verzeichnis wird mit `0700` angelegt, falls es fehlt. Darin liegt
`werkstatt-hub.sqlite`. SQLite erzeugt bei laufendem Betrieb zusätzlich
`-wal`- und `-shm`-Dateien. Beim Herunterfahren werden sie normalerweise
bereinigt; für eine Sicherung die Anwendung stoppen und den gesamten Ordner
kopieren.

## Migrationen

Beim Start wird die Schemaversion geprüft:

- **Neue Datei:** Alle Migrationen werden angewendet.
- **Aktuelle Datei:** Es passiert nichts.
- **Ältere Datei:** Integritätsprüfung, Sicherung per `VACUUM INTO` und
  anschließend die fehlenden Migrationen.
- **Neuere Datei:** Startfehler. Es wurde eine neuere Programmversion verwendet.
- **Veränderte Migration:** Startfehler wegen abweichender Prüfsumme.

Sicherungen heißen `werkstatt-hub.sqlite.backup-<UTC-Zeitstempel>`.

Nur migrieren, ohne HTTP zu starten:

```sh
./bin/werkstatt-hub -migrate-only -data-dir /var/lib/werkstatt-hub
```

## Endpunkte

### `GET /api/health`

Antwort `200 OK`, wenn die Datenbank erreichbar ist, sonst `503 Service
Unavailable`.

```json
{
  "status": "ok",
  "version": "development",
  "schema": 1,
  "checked_at": "2026-12-11T19:00:00Z"
}
```

### `GET /api/dashboard`

Liefert Modulübersicht, nächsten Schritt und Systemstatus.

```json
{
  "app": "Werkstatt-Hub",
  "version": "development",
  "next_step": "Benutzerverwaltung und Anmeldung",
  "modules": [
    {
      "id": "ideas",
      "name": "Ideenboard",
      "description": "Vorschläge sammeln, besprechen und priorisieren.",
      "stage": "geplant"
    }
  ],
  "system": {
    "version": "development",
    "schema": 1,
    "database": "/pfad/werkstatt-hub.sqlite",
    "started_at": "2026-12-11T19:00:00Z",
    "uptime_seconds": 12,
    "users": 0
  }
}
```

### Statische Seiten

| Pfad | Inhalt |
| --- | --- |
| `/` | Dashboard |
| `/css/app.css` | Gemeinsame Gestaltung |
| `/js/app.js` | Dashboard-Logik |
| `/favicon.svg` | Lokales Icon |

Unbekannte Pfade liefern `404` mit der eigenen Fehlerseite. Alle JSON-Antworten
und HTML-Seiten werden mit `Cache-Control: no-store` ausgeliefert. CSS und
JavaScript ohne Versionsparameter werden revalidiert; mit `?v=...` dürfen sie
langfristig im Browser bleiben.

## systemd

Vorlage: [`deploy/werkstatt-hub.service`](../deploy/werkstatt-hub.service) und
[`deploy/werkstatt-hub.env.example`](../deploy/werkstatt-hub.env.example).

Am einfachsten installiert `scripts/install-werkstatt-hub.sh` den Dienst
inklusive Benutzer, Datenordner und Healthcheck. Manueller Ablauf für einen Pi:

1. Binary nach `/opt/werkstatt-hub/bin/werkstatt-hub` kopieren.
2. Systembenutzer `werkstatt-hub` anlegen.
3. Dienstdatei nach `/etc/systemd/system/` kopieren.
4. Optional Umgebungsdatei nach `/etc/werkstatt-hub/werkstatt-hub.env`.
5. `systemctl daemon-reload`, `systemctl enable --now werkstatt-hub`.

Der Dienst schreibt nach `/var/lib/werkstatt-hub`. Die Adresse ist
standardmäßig `0.0.0.0:8080`; im lokalen Netz ist die App dann über
`http://<IP>:8080` erreichbar.

## Sicherheit

- Standardmäßig lauscht der Server nur auf `127.0.0.1`.
- Für das Werkstattnetz `0.0.0.0:8080` nur in einem vertrauenswürdigen LAN
  verwenden.
- Kein Portforwarding, keine öffentliche Erreichbarkeit.
- Backups enthalten alle Werkstattdaten und gehören nicht ins Repository.
