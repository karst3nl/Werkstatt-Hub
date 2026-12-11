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

## Unterstützte Versionen

Sicherheitskorrekturen erscheinen für die jeweils aktuelle Release-Reihe.
Ältere Stände werden nicht dauerhaft unterstützt.

| Version | Unterstützt |
| --- | --- |
| 0.1.x | Ja |
| älter | Nein, bitte aktualisieren |

## Geltungsbereich

Die App ist für den lokalen Betrieb im Werkstattnetz gedacht. Standardmäßig
lauscht der Server nur auf `127.0.0.1`. Ein öffentlich erreichbarer Betrieb
erfordert eine zusätzliche Absicherung durch Netzwerk, Firewall oder Reverse
Proxy und liegt in der Verantwortung des Betreibers.
