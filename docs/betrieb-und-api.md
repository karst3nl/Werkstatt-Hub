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

## Sitzungen und Cookies

| Umgebung | Standard | Bedeutung |
| --- | --- | --- |
| `WERKSTATT_HUB_SESSION_TTL` | `12h` | Sitzungsdauer, erlaubt 1s bis 168h |
| `WERKSTATT_HUB_SECURE_COOKIES` | `false` | `Secure`-Flag für HTTPS |
| `WERKSTATT_HUB_PRIORITY_MIN` | `1` | Kleinste Prioritätsstufe |
| `WERKSTATT_HUB_PRIORITY_MAX` | `5` | Größte Prioritätsstufe |
| `WERKSTATT_HUB_TIMEZONE` | `Europe/Berlin` | Werkstatt-Zeitzone für Fälligkeiten |
| `WERKSTATT_HUB_REMINDER_DAYS` | `3` | Vorlauf für bald fällige Aufgaben (1–30) |

Das Admin-Sitzungscookie heißt `werkstatt_hub_admin`. Für die optionale
Namenssitzung auf dem Ideenboard gibt es zusätzlich `werkstatt_hub_name`.
Beide sind `HttpOnly` und `SameSite=Lax`. Schreibende Anfragen benötigen das
CSRF-Token der jeweiligen Sitzung im Header `X-CSRF-Token`.

Beim ersten Start wird das Konto `Admin` angelegt. Das zufällige Startpasswort
steht einmalig in der Serverkonsole und wird nach der ersten Anmeldung
zwangsweise geändert. Details: [Benutzer und Anmeldung](benutzer-und-anmeldung.md).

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
  "schema": 5,
  "checked_at": "2026-12-11T19:00:00Z"
}
```

### `GET /api/dashboard`

Liefert Modulübersicht, nächsten Schritt und Systemstatus.

```json
{
  "app": "Werkstatt-Hub",
  "version": "development",
  "next_step": "Werkzeugbestand und Verbrauchsmaterial",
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
    "schema": 5,
    "database": "/pfad/werkstatt-hub.sqlite",
    "started_at": "2026-12-11T19:00:00Z",
    "uptime_seconds": 12,
    "users": 1
  }
}
```

Zusätzlich enthält die Antwort `stats` mit Benutzer-, Ideen- und Aufgabenzahl
sowie `recent_ideas` mit den drei zuletzt geänderten Ideen und
`upcoming_tasks` mit den nächsten offenen Aufgaben für das Dashboard.

## Namenssitzung und Ideen

| Methode | Pfad | Zweck |
| --- | --- | --- |
| `GET` | `/api/users` | Aktive Benutzer für Ersteller- und Namensauswahl |
| `GET` | `/api/session/actor` | Aktuelle Admin- oder Namenssitzung |
| `POST` | `/api/session/name` | Namen ohne Passwort wählen |
| `DELETE` | `/api/session/name` | Namenssitzung beenden |
| `GET` | `/api/ideas` | Ideenliste mit Filtern und Sortierung |
| `POST` | `/api/ideas` | Idee mit ausgewähltem Ersteller anlegen |
| `GET` | `/api/ideas/{id}` | Detail, Kommentare und eigene Rechte |
| `PUT` | `/api/ideas/{id}` | Idee bearbeiten |
| `PUT` | `/api/ideas/{id}/employee-priority` | Mitarbeiter-Priorität setzen |
| `PUT` | `/api/ideas/{id}/supervisor-priority` | Vorgesetzten-Priorität setzen |
| `POST` | `/api/ideas/{id}/comments` | Kommentar anlegen |

`POST /api/ideas` benötigt keine Sitzung; der Ersteller wird im Body als
`author_id` gewählt. Optional kann `employee_priority` direkt mitgegeben werden.
Alle anderen schreibenden Ideen-Anfragen benötigen eine Admin- oder
Namenssitzung und das passende CSRF-Token.

Unterstützte Filter: `category`, `status`, `employee_priority`,
`supervisor_priority` (jeweils auch `none`), `deviation=1` und `sort`
(`updated`, `created`, `employee_priority`, `supervisor_priority`).

Fehlercodes der Ideen-API sind `invalid`, `invalid_id`, `not_found`,
`unauthorized`, `forbidden`, `csrf` und `version_conflict`.

## Aufgaben

| Methode | Pfad | Zweck |
| --- | --- | --- |
| `GET` | `/api/tasks` | Aufgabenliste, optional `?mine=1` |
| `POST` | `/api/tasks` | Aufgabe mit gewähltem Ersteller anlegen |
| `GET` | `/api/tasks/{id}` | Detail, Kommentare und eigene Rechte |
| `PUT` | `/api/tasks/{id}` | Titel, Beschreibung, Fälligkeit und Zuweisung ändern |
| `PUT` | `/api/tasks/{id}/status` | Kanban-Status setzen oder abnehmen |
| `PUT` | `/api/tasks/{id}/employee-priority` | Mitarbeiter-Priorität setzen |
| `PUT` | `/api/tasks/{id}/supervisor-priority` | Vorgesetzten-Priorität setzen |
| `POST` | `/api/tasks/{id}/comments` | Kommentar anlegen |

`POST /api/tasks` benötigt eine aktive Vorgesetzten- oder Admin-Sitzung. Im
Body stehen `title`, `description`, `assignee_id`, `creator_id`, `due_date`
(`YYYY-MM-DD`) und optional `supervisor_priority`. Der gewählte Ersteller muss
ein aktiver Vorgesetzter oder Admin sein; zugewiesen wird an einen aktiven
Mitarbeiter. Alle schreibenden Anfragen benötigen das CSRF-Token der Sitzung
und bei Änderungen die aktuelle `version`.

Statuswerte sind `offen`, `in_arbeit`, `zur_kontrolle` und `erledigt`.
`erledigt` ist nur aus `zur_kontrolle` durch eine Vorgesetzten- oder
Admin-Sitzung möglich und speichert Abnahme-Name und -Zeitpunkt. Jede
Statusänderung wird auditiert.

Fehlercodes der Aufgaben-API sind `invalid`, `invalid_id`, `not_found`,
`unauthorized`, `forbidden`, `csrf`, `version_conflict`, `task_completed` und
`invalid_status`.

## Admin-API

Geschützte Routen benötigen das Sitzungscookie `werkstatt_hub_admin`.
Schreibende Anfragen benötigen zusätzlich `X-CSRF-Token`.

| Methode | Pfad | Zweck |
| --- | --- | --- |
| `GET` | `/api/admin/session` | Sitzung, Benutzer und CSRF-Token |
| `POST` | `/api/admin/login` | Anmeldung |
| `POST` | `/api/admin/logout` | Sitzung beenden |
| `POST` | `/api/admin/password` | Eigenes Passwort ändern |
| `GET` | `/api/admin/users` | Benutzerliste |
| `POST` | `/api/admin/users` | Benutzer anlegen |
| `PUT` | `/api/admin/users/{id}` | Benutzer ändern |
| `DELETE` | `/api/admin/users/{id}` | Benutzer löschen |

Anmeldung:

```sh
curl -c cookies.txt -H 'Content-Type: application/json' \
  -d '{"name":"Admin","password":"START-PASSWORT"}' \
  http://127.0.0.1:8080/api/admin/login
```

Die Antwort enthält `csrf_token`. Danach zum Beispiel:

```sh
curl -b cookies.txt \
  http://127.0.0.1:8080/api/admin/users
```

Vor dem ersten Passwortwechsel antworten geschützte Routen mit `403` und
`code: "password_change_required"`. Weitere Fehlercodes sind
`invalid_credentials`, `unauthorized`, `csrf`, `invalid`, `conflict`,
`password_required`, `last_admin` und `self_protection`.

### Statische Seiten

| Pfad | Inhalt |
| --- | --- |
| `/` | Dashboard |
| `/admin` | Weiterleitung zur Administration |
| `/admin.html` | Anmeldung und Benutzerverwaltung |
| `/ideas.html` | Ideenboard |
| `/idea.html?id=…` | Ideendetail |
| `/css/app.css` | Gemeinsame Gestaltung |
| `/css/admin.css` | Administrative Gestaltung |
| `/css/ideas.css` | Ideenboard-Gestaltung |
| `/css/select-menu.css` | Eigene App-Auswahlfelder |
| `/js/app.js` | Dashboard-Logik |
| `/js/admin.js` | Admin-Logik |
| `/js/ideas.js`, `/js/idea.js` | Ideenboard-Logik |
| `/js/name-session.js` | Optionale Namenssitzung |
| `/js/priorities.js` | Prioritätsanzeige |
| `/js/select-menu.js` | Eigene App-Auswahlfelder |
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
`http://<IP>:8080` erreichbar. Das Startpasswort des ersten Starts steht im
Journal:

```sh
sudo journalctl -u werkstatt-hub | grep Startpasswort
```

## Sicherheit

- Standardmäßig lauscht der Server nur auf `127.0.0.1`.
- Für das Werkstattnetz `0.0.0.0:8080` nur in einem vertrauenswürdigen LAN
  verwenden.
- Kein Portforwarding, keine öffentliche Erreichbarkeit.
- Admin-Passwörter werden nur als PBKDF2-SHA256-Hash gespeichert.
- Das Startpasswort erscheint einmalig in der Konsole; danach ändern und nicht
  in Issues oder Logs veröffentlichen.
- Die Namenssitzung ist keine Authentifizierung und gewährt keine Admin-Rechte.
  Schreibende Ideen-Anfragen benötigen trotzdem ein CSRF-Token.
- Über normales HTTP sind Anmeldedaten im LAN nicht transportverschlüsselt. Für
  HTTPS einen Reverse Proxy davorschalten und
  `WERKSTATT_HUB_SECURE_COOKIES=true` setzen.
- Backups enthalten alle Werkstattdaten und gehören nicht ins Repository.
