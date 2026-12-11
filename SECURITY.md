# Sicherheit

## Schwachstellen vertraulich melden

Sicherheitslücken bitte **nicht** als öffentliches Issue melden. Nutze für eine
private Meldung die GitHub Security Advisories:

https://github.com/karst3nl/Werkstatt-Hub/security/advisories/new

Beschreibe betroffene Version, Betriebsart (Raspberry Pi oder Direktstart),
Schritte zum Nachstellen und mögliche Auswirkungen. Bitte keine echten Daten
einfügen.

## Keine vertraulichen Daten in öffentlichen Issues

Öffentliche Issues, Diskussionen, Screenshots und Logs dürfen keine echten
Kunden- oder Fahrzeugdaten, keine Zugangsdaten, Passwörter, Schlüssel und keine
Backup-Dateien enthalten. Für Fehlerberichte ausschließlich fiktive
Beispieldaten verwenden.

## Admin-Anmeldung und Sitzungen

- Admin-Passwörter werden ausschließlich als gesalzene PBKDF2-SHA256-Hashes mit
  600.000 Runden gespeichert.
- Das Startpasswort wird beim ersten Serverstart einmalig in der lokalen Konsole
  ausgegeben. Es gehört nicht in Issues, Screenshots, Chats oder öffentliche
  Logs.
- Sitzungscookies sind `HttpOnly` und `SameSite=Lax`. Schreibende Admin-Anfragen
  benötigen ein CSRF-Token.
- Passwort-, Rollen- und Aktivstatusänderungen beenden bestehende Sitzungen.
- Die optionale Namenssitzung auf dem Ideenboard ist keine Authentifizierung.
  Sie gewährt keine Admin-Rechte; Admin-Aktionen bleiben dem Passwortlogin
  vorbehalten.
- Über normales HTTP sind Anmeldedaten im lokalen Netz nicht
  transportverschlüsselt. Für HTTPS einen Reverse Proxy davorschalten und
  `WERKSTATT_HUB_SECURE_COOKIES=true` setzen.
- Backups enthalten Benutzer- und Passwortdaten und dürfen nicht veröffentlicht
  werden.

## Unterstützte Versionen

Sicherheitskorrekturen erscheinen für die jeweils aktuelle Release-Reihe.
Ältere Stände werden nicht dauerhaft unterstützt.

| Version | Unterstützt |
| --- | --- |
| 0.2.x | Ja |
| älter | Nein, bitte aktualisieren |

## Geltungsbereich

Die App ist für den lokalen Betrieb im Werkstattnetz gedacht. Standardmäßig
lauscht der Server nur auf `127.0.0.1`. Ein öffentlich erreichbarer Betrieb
erfordert eine zusätzliche Absicherung durch Netzwerk, Firewall oder Reverse
Proxy und liegt in der Verantwortung des Betreibers.
