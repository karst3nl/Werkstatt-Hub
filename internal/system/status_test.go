package system

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareDataDirCreatesDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "werkstatt-hub-data")
	got, err := PrepareDataDir(path)
	if err != nil {
		t.Fatalf("PrepareDataDir: %v", err)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatalf("Verzeichnis fehlt: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("Pfad ist kein Verzeichnis: %s", got)
	}
	if info.Mode().Perm() != 0700 {
		t.Fatalf("Rechte = %o, erwartet 700", info.Mode().Perm())
	}
}

func TestPrepareDataDirRejectsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "datei")
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PrepareDataDir(path); err == nil {
		t.Fatal("Datei wurde als Datenverzeichnis akzeptiert")
	}
}

func TestDefaultDataDirUsesHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Heimatverzeichnis nicht verfügbar")
	}
	want := filepath.Join(home, "werkstatt-hub-data")
	if got := DefaultDataDir(); got != want {
		t.Fatalf("DefaultDataDir = %s, erwartet %s", got, want)
	}
}

func TestPrepareDataDirExpandsHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Heimatverzeichnis nicht verfügbar")
	}
	got, err := PrepareDataDir("~/werkstatt-hub-test-data")
	if err != nil {
		t.Fatalf("PrepareDataDir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(got) })
	if filepath.Dir(got) != home {
		t.Fatalf("Pfad = %s, erwartet unter %s", got, home)
	}
}
