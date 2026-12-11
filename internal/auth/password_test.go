package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("Werkstatt-Start-2026!")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash.Iterations != DefaultIterations {
		t.Fatalf("Iterations = %d", hash.Iterations)
	}
	if !VerifyPassword("Werkstatt-Start-2026!", hash) {
		t.Fatal("richtiges Passwort wurde abgewiesen")
	}
	if VerifyPassword("falsch", hash) {
		t.Fatal("falsches Passwort wurde akzeptiert")
	}
	if VerifyPassword("Werkstatt-Start-2026!", Hash{}) {
		t.Fatal("leerer Hash wurde akzeptiert")
	}
}

func TestHashesUseDifferentSalts(t *testing.T) {
	first, err := HashPassword("Werkstatt-Start-2026!")
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword("Werkstatt-Start-2026!")
	if err != nil {
		t.Fatal(err)
	}
	if first.Salt == second.Salt || first.Value == second.Value {
		t.Fatal("zwei Hashes verwenden dasselbe Salz oder denselben Wert")
	}
	if !VerifyPassword("Werkstatt-Start-2026!", first) || !VerifyPassword("Werkstatt-Start-2026!", second) {
		t.Fatal("Hashes konnten nicht geprüft werden")
	}
}

func TestValidatePassword(t *testing.T) {
	for _, test := range []struct {
		name     string
		password string
		valid    bool
	}{
		{"leer", "", false},
		{"zu kurz", "kurz", false},
		{"elf Zeichen", "12345678901", false},
		{"zwölf Zeichen", "123456789012", true},
		{"mit Leerzeichen", "Werkstatt Hub 2026", true},
		{"nur Leerzeichen", "            ", false},
		{"zu viele Bytes", strings.Repeat("ä", 257), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := ValidatePassword(test.password)
			if test.valid && err != nil {
				t.Fatalf("gültiges Passwort abgewiesen: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("ungültiges Passwort akzeptiert")
			}
		})
	}
}

func TestGeneratedPasswordIsValid(t *testing.T) {
	password := GeneratePassword()
	if err := ValidatePassword(password); err != nil {
		t.Fatalf("generiertes Passwort ist ungültig: %v", err)
	}
	if password == GeneratePassword() {
		t.Fatal("zwei generierte Passwörter sind identisch")
	}
}

func TestHashToken(t *testing.T) {
	token := NewToken()
	if token == "" || token == NewToken() {
		t.Fatal("Token ist leer oder nicht zufällig")
	}
	if HashToken(token) == token || HashToken(token) == "" {
		t.Fatal("Token wurde nicht gehasht")
	}
	if HashToken(token) != HashToken(token) {
		t.Fatal("Hash ist nicht stabil")
	}
}
