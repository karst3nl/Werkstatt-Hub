// Package system enthält lokale Betriebsentscheidungen, die vor dem Öffnen
// der Datenbank getroffen werden müssen: Datenverzeichnis, Pfade und
// Umgebungsvariablen.
package system

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// AddrEnvironment legt die Standard-Listenadresse fest.
	AddrEnvironment = "WERKSTATT_HUB_ADDR"
	// DataDirEnvironment legt das Standard-Datenverzeichnis fest.
	DataDirEnvironment = "WERKSTATT_HUB_DATA_DIR"
)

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
