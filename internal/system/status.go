// Package system enthält lokale Betriebsentscheidungen, die vor dem Öffnen
// der Datenbank getroffen werden müssen: Datenverzeichnis, Pfade und
// Umgebungsvariablen.
package system

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// AddrEnvironment legt die Standard-Listenadresse fest.
	AddrEnvironment = "WERKSTATT_HUB_ADDR"
	// DataDirEnvironment legt das Standard-Datenverzeichnis fest.
	DataDirEnvironment = "WERKSTATT_HUB_DATA_DIR"
	// SessionTTLEnvironment legt die Sitzungsdauer fest.
	SessionTTLEnvironment = "WERKSTATT_HUB_SESSION_TTL"
	// SecureCookiesEnvironment aktiviert das Secure-Flag für Sitzungscookies.
	SecureCookiesEnvironment = "WERKSTATT_HUB_SECURE_COOKIES"
	// PriorityMinEnvironment legt die kleinste Prioritätsstufe fest.
	PriorityMinEnvironment = "WERKSTATT_HUB_PRIORITY_MIN"
	// PriorityMaxEnvironment legt die größte Prioritätsstufe fest.
	PriorityMaxEnvironment = "WERKSTATT_HUB_PRIORITY_MAX"
	// TimezoneEnvironment legt die Werkstatt-Zeitzone fest.
	TimezoneEnvironment = "WERKSTATT_HUB_TIMEZONE"
	// ReminderDaysEnvironment legt den Vorlauf für bald fällige Aufgaben fest.
	ReminderDaysEnvironment = "WERKSTATT_HUB_REMINDER_DAYS"
)

// Location liest die Werkstatt-Zeitzone. Standard ist Europe/Berlin.
func Location() (*time.Location, error) {
	value := strings.TrimSpace(os.Getenv(TimezoneEnvironment))
	if value == "" {
		value = "Europe/Berlin"
	}
	location, err := time.LoadLocation(value)
	if err != nil {
		return nil, fmt.Errorf("%s ist keine gültige Zeitzone: %w", TimezoneEnvironment, err)
	}
	return location, nil
}

// ReminderDays liest den Vorlauf für bald fällige Aufgaben. Standard sind 3 Tage.
func ReminderDays() (int, error) {
	value := strings.TrimSpace(os.Getenv(ReminderDaysEnvironment))
	if value == "" {
		return 3, nil
	}
	days, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s ist keine Zahl: %w", ReminderDaysEnvironment, err)
	}
	if days < 1 || days > 30 {
		return 0, fmt.Errorf("%s muss zwischen 1 und 30 liegen", ReminderDaysEnvironment)
	}
	return days, nil
}

// PriorityScale beschreibt die gemeinsame Skala beider Prioritäten.
type PriorityScale struct {
	Min int
	Max int
}

// Valid prüft die Grenzen der Skala.
func (p PriorityScale) Valid() bool {
	return p.Min >= 1 && p.Max > p.Min && p.Max <= 100
}

// Contains prüft, ob ein Wert auf der Skala liegt.
func (p PriorityScale) Contains(value int) bool {
	return value >= p.Min && value <= p.Max
}

// StrongDeviation ist die kleinste Differenz, die als starke Abweichung gilt.
func (p PriorityScale) StrongDeviation() int {
	return (p.Max-p.Min)/2 + 1
}

// PriorityScaleFromEnv liest die konfigurierte Skala. Standard ist 1 bis 5.
func PriorityScaleFromEnv() (PriorityScale, error) {
	scale := PriorityScale{Min: 1, Max: 5}
	if value := strings.TrimSpace(os.Getenv(PriorityMinEnvironment)); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return PriorityScale{}, fmt.Errorf("%s ist keine Zahl: %w", PriorityMinEnvironment, err)
		}
		scale.Min = parsed
	}
	if value := strings.TrimSpace(os.Getenv(PriorityMaxEnvironment)); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return PriorityScale{}, fmt.Errorf("%s ist keine Zahl: %w", PriorityMaxEnvironment, err)
		}
		scale.Max = parsed
	}
	if !scale.Valid() {
		return PriorityScale{}, fmt.Errorf("Prioritätsskala muss 1 ≤ Min < Max ≤ 100 erfüllen")
	}
	return scale, nil
}

// SessionTTL liest die Sitzungsdauer aus der Umgebung. Standard sind 12
// Stunden, maximal 168 Stunden.
func SessionTTL() (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(SessionTTLEnvironment))
	if value == "" {
		return 12 * time.Hour, nil
	}
	ttl, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s ist keine gültige Dauer: %w", SessionTTLEnvironment, err)
	}
	if ttl <= 0 || ttl > 168*time.Hour {
		return 0, fmt.Errorf("%s muss zwischen 1s und 168h liegen", SessionTTLEnvironment)
	}
	return ttl, nil
}

// SecureCookies liest das Cookie-Flag aus der Umgebung.
func SecureCookies() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(SecureCookiesEnvironment)))
	switch value {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// DefaultDataDir liegt bewusst außerhalb des Checkouts im Home-Verzeichnis.
// So bleiben Datenbank, WAL-Dateien und spätere Sicherungen aus dem Repository
// heraus und der Start funktioniert unabhängig vom aktuellen Arbeitsordner.
func DefaultDataDir() string {
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return filepath.Join(home, "werkstatt-hub-data")
	}
	return filepath.Join("..", "werkstatt-hub-data")
}

// PrepareDataDir ermittelt das Datenverzeichnis aus Flag, Umgebung oder
// Standardwert, legt es bei Bedarf an und gibt den absoluten Pfad zurück.
func PrepareDataDir(requested string) (string, error) {
	if strings.TrimSpace(requested) == "" {
		requested = os.Getenv(DataDirEnvironment)
	}
	if strings.TrimSpace(requested) == "" {
		requested = DefaultDataDir()
	}
	expanded, err := expandHome(strings.TrimSpace(requested))
	if err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(expanded)
	if err != nil {
		return "", fmt.Errorf("Datenverzeichnis ist ungültig: %w", err)
	}
	absolute = filepath.Clean(absolute)
	if info, statErr := os.Stat(absolute); statErr == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("Datenverzeichnis ist eine Datei: %s", absolute)
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", fmt.Errorf("Datenverzeichnis kann nicht geprüft werden: %w", statErr)
	}
	if err = os.MkdirAll(absolute, 0700); err != nil {
		return "", fmt.Errorf("Datenverzeichnis kann nicht angelegt werden: %w", err)
	}
	return absolute, nil
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Heimatverzeichnis kann nicht ermittelt werden: %w", err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
}
