# Benutzer und Anmeldung

Werkstatt-Hub hat eine passwortgeschützte Administration. Mitarbeiter und
Vorgesetzte benötigen für das Ideenboard kein Passwort: Dort wählen sie ihren
Namen für Kommentare, Bewertungen und Bearbeitungen. Die Administration bleibt
dem Passwort-Login vorbehalten.

![Admin-Anmeldung](images/admin-login.png)

## Erster Start

Beim ersten Start legt der Server das Konto **Admin** an und erzeugt ein
zufälliges **Startpasswort**. Es erscheint einmalig in der Serverkonsole:

```text
============================================================
Admin-Ersteinrichtung
Benutzer:     Admin
Startpasswort: XXXXXXXXXXXXXXXXXXXXXXXXXX
Bitte nach der ersten Anmeldung ändern.
============================================================
```

Das Startpasswort wird nicht erneut ausgegeben und nicht in der Datenbank
gespeichert. Wer es verliert, kann sich nur über ein anderes Admin-Konto oder
eine Sicherung helfen. Es gibt in dieser Version noch kein separates
Reset-Werkzeug für den letzten Admin.

## Adminseite öffnen

```text
http://127.0.0.1:8080/admin
```

Im Werkstattnetz entsprechend:

```text
http://<IP-des-Rechners>:8080/admin
```

## Anmelden

1. Benutzername `Admin` ist vorausgefüllt.
2. Startpasswort eingeben.
3. **Anmelden** wählen.
4. Beim ersten Login muss sofort ein eigenes Passwort gesetzt werden.

Das neue Passwort muss:

- 12 bis 128 Zeichen lang sein
- höchstens 512 UTF-8-Bytes haben
- sich vom bisherigen Passwort unterscheiden

Nach dem Wechsel wird die Sitzung erneuert. Alle anderen Sitzungen dieses
Benutzers werden beendet.

## Namenssitzung für Mitarbeiter und Vorgesetzte

Auf dem Ideenboard gibt es oben die Auswahl **Name wählen**. Damit wählen
Mitarbeiter und Vorgesetzte ihren eigenen Namen ohne Passwort.

- Die Namenssitzung gilt für Kommentare, Bewertungen und Bearbeitungen.
- Sie ist keine Admin-Anmeldung und gewährt keine Admin-Rechte.
- Admins werden in der Namensauswahl nicht angeboten; sie nutzen ihren
  Passwortzugang.
- **Abmelden** beendet die Namenssitzung. Sie läuft außerdem mit der normalen
  Sitzungsdauer ab.
- Die Auswahl erzeugt keine Sitzung für die Administration.

Details: [Ideenboard](ideenboard.md).

## Benutzerverwaltung

Nach dem Passwortwechsel zeigt die Adminseite die Benutzerliste und ein Formular
für neue Benutzer.

| Rolle | Anzeige | Passwort |
| --- | --- | --- |
| Mitarbeiter | Mitarbeiter | nein, spätere Namenssitzung |
| Vorgesetzter | Vorgesetzter | nein, spätere Namenssitzung |
| Admin | Admin | ja, Passwort und Pflichtwechsel |

### Benutzer anlegen

1. Name eingeben.
2. Rolle wählen.
3. Bei **Admin** ein temporäres Passwort eingeben oder **Generieren** wählen.
4. **Benutzer anlegen**.

Das temporäre Passwort wird einmalig angezeigt. Der neue Admin muss es bei der
ersten Anmeldung ändern.

### Benutzer bearbeiten

Über **Bearbeiten** lassen sich Name, Rolle und Aktivstatus ändern. Bei Admins
kann zusätzlich ein neues temporäres Passwort gesetzt werden. Ein neues Passwort
beendet alle Sitzungen dieses Benutzers.

Wird ein Admin zu Mitarbeiter oder Vorgesetzter heruntergestuft, wird sein
Passwort entfernt. Die Person nutzt danach die spätere Namenssitzung.

### Benutzer deaktivieren

Ein deaktivierter Benutzer kann sich nicht mehr anmelden. Eine bestehende
Sitzung wird beendet. Die Daten bleiben erhalten und können später wieder
aktiviert werden.

### Benutzer löschen

**Löschen** markiert den Benutzer als gelöscht. Er verschwindet aus der
aktuellen Liste und kann sich nicht mehr anmelden. Historische Verweise,
Signaturen und Audit-Einträge bleiben erhalten. Ein später neu angelegter
Benutzer mit demselben Namen erhält eine neue ID.

### Schutzregeln

- Das eigene Konto kann nicht gelöscht, deaktiviert oder heruntergestuft werden.
- Der letzte aktive Admin kann nicht gelöscht, deaktiviert oder heruntergestuft
  werden.
- Namen sind unabhängig von Groß- und Kleinschreibung eindeutig.
- Gelöschte Benutzer können nicht reaktiviert werden; stattdessen wird ein neuer
  Benutzer angelegt.

## Sitzungen und Cookies

- Cookie-Name: `werkstatt_hub_admin`
- `HttpOnly`, `SameSite=Lax`
- Standard-Sitzungsdauer: 12 Stunden
- Einstellbar über `WERKSTATT_HUB_SESSION_TTL` (1s bis 168h)
- `Secure`-Flag über `WERKSTATT_HUB_SECURE_COOKIES=true` für HTTPS
- Jede Änderung an Rolle, Aktivstatus oder Passwort beendet bestehende Sitzungen
- Abmelden löscht die Sitzung serverseitig

Beispiel:

```sh
WERKSTATT_HUB_SESSION_TTL=8h ./werkstatt-hub
```

## CSRF-Schutz

Alle schreibenden Admin-Anfragen benötigen zusätzlich zum Sitzungscookie ein
CSRF-Token im Header `X-CSRF-Token`. Das Token wird mit der Sitzung erzeugt und
über `GET /api/admin/session` oder die Login-Antwort ausgegeben.

## Passwörter und Sicherheit

- Passwörter werden als gesalzene **PBKDF2-SHA256-Hashes** mit 600.000 Runden
  gespeichert.
- Klartextpasswörter und Hashes erscheinen nicht im Audit-Log, in der
  Benutzerliste oder in URLs.
- Das Startpasswort steht einmalig in der Serverkonsole. Diese Ausgabe nicht
  weitergeben und nach der ersten Anmeldung ändern.
- Die App ist für das vertrauenswürdige lokale Werkstattnetz gedacht. Über
  normales HTTP sind Anmeldedaten im LAN nicht transportverschlüsselt. Für
  HTTPS einen Reverse Proxy davorschalten und `WERKSTATT_HUB_SECURE_COOKIES=true`
  setzen.
- Backups enthalten die Benutzer- und Passwortdaten und gehören nicht in Git oder
  öffentliche Fehlerberichte.

## HTTP-Endpunkte

| Methode | Pfad | Zweck |
| --- | --- | --- |
| `GET` | `/api/admin/session` | Aktuelle Sitzung und CSRF-Token |
| `POST` | `/api/admin/login` | Anmeldung mit Name und Passwort |
| `POST` | `/api/admin/logout` | Sitzung beenden |
| `POST` | `/api/admin/password` | Eigenes Passwort ändern |
| `GET` | `/api/admin/users` | Benutzerliste |
| `POST` | `/api/admin/users` | Benutzer anlegen |
| `PUT` | `/api/admin/users/{id}` | Benutzer ändern |
| `DELETE` | `/api/admin/users/{id}` | Benutzer löschen |

Details zu Fehlercodes und Antworten: [Betrieb und HTTP-API](betrieb-und-api.md).

## Grenzen dieser Version

- Kein automatischer Passwort-Reset per E-Mail oder CLI
- Keine Zwei-Faktor-Anmeldung
- Namenssitzung derzeit nur für das Ideenboard; weitere Module folgen
- Kein HTTPS in der Anwendung selbst
