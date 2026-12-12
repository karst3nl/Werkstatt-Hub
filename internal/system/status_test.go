package system

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestSessionTTL(t *testing.T) {
	t.Setenv(SessionTTLEnvironment, "")
	if ttl, err := SessionTTL(); err != nil || ttl != 12*time.Hour {
		t.Fatalf("Standard = %v, %v", ttl, err)
	}
	t.Setenv(SessionTTLEnvironment, "2h")
	if ttl, err := SessionTTL(); err != nil || ttl != 2*time.Hour {
		t.Fatalf("2h = %v, %v", ttl, err)
	}
	for _, value := range []string{"0s", "-1h", "169h", "kaputt"} {
		t.Setenv(SessionTTLEnvironment, value)
		if _, err := SessionTTL(); err == nil {
			t.Fatalf("%q wurde akzeptiert", value)
		}
	}
}

func TestSecureCookies(t *testing.T) {
	t.Setenv(SecureCookiesEnvironment, "")
	if SecureCookies() {
		t.Fatal("Standard muss false sein")
	}
	for _, value := range []string{"1", "true", "TRUE", "yes"} {
		t.Setenv(SecureCookiesEnvironment, value)
		if !SecureCookies() {
			t.Fatalf("%q wurde nicht als true erkannt", value)
		}
	}
	t.Setenv(SecureCookiesEnvironment, "false")
	if SecureCookies() {
		t.Fatal("false wurde als true erkannt")
	}
}

func TestPriorityScaleFromEnv(t *testing.T) {
	t.Setenv(PriorityMinEnvironment, "")
	t.Setenv(PriorityMaxEnvironment, "")
	scale, err := PriorityScaleFromEnv()
	if err != nil || scale != (PriorityScale{Min: 1, Max: 5}) {
		t.Fatalf("Standard = %+v, %v", scale, err)
	}
	t.Setenv(PriorityMinEnvironment, "2")
	t.Setenv(PriorityMaxEnvironment, "10")
	scale, err = PriorityScaleFromEnv()
	if err != nil || scale != (PriorityScale{Min: 2, Max: 10}) {
		t.Fatalf("2..10 = %+v, %v", scale, err)
	}
	if scale.StrongDeviation() != 5 {
		t.Fatalf("Starke Abweichung = %d, erwartet 5", scale.StrongDeviation())
	}
	for _, values := range [][2]string{{"0", "5"}, {"5", "5"}, {"1", "101"}, {"x", "5"}} {
		t.Setenv(PriorityMinEnvironment, values[0])
		t.Setenv(PriorityMaxEnvironment, values[1])
		if _, err = PriorityScaleFromEnv(); err == nil {
			t.Fatalf("Skala %v wurde akzeptiert", values)
		}
	}
}

func TestLocationAndReminderDays(t *testing.T) {
	t.Setenv(TimezoneEnvironment, "")
	t.Setenv(ReminderDaysEnvironment, "")
	location, err := Location()
	if err != nil || location.String() != "Europe/Berlin" {
		t.Fatalf("Standard-Zeitzone = %v, %v", location, err)
	}
	if days, err := ReminderDays(); err != nil || days != 3 {
		t.Fatalf("Standard-Erinnerungstage = %d, %v", days, err)
	}
	t.Setenv(TimezoneEnvironment, "Europe/Vienna")
	t.Setenv(ReminderDaysEnvironment, "7")
	location, err = Location()
	if err != nil || location.String() != "Europe/Vienna" {
		t.Fatalf("Zeitzone = %v, %v", location, err)
	}
	if days, err := ReminderDays(); err != nil || days != 7 {
		t.Fatalf("Erinnerungstage = %d, %v", days, err)
	}
	for _, value := range []string{"0", "31", "x"} {
		t.Setenv(ReminderDaysEnvironment, value)
		if _, err := ReminderDays(); err == nil {
			t.Fatalf("%q wurde akzeptiert", value)
		}
	}
	t.Setenv(TimezoneEnvironment, "Nirgendwo/Unbekannt")
	if _, err := Location(); err == nil {
		t.Fatal("ungültige Zeitzone wurde akzeptiert")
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
