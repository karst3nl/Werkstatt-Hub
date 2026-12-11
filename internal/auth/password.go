// Package auth enthält Passwort-Hashing, Passwortprüfung und zufällige Tokens.
// Es kennt weder Datenbank noch HTTP und kann unabhängig getestet werden.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// DefaultIterations ist die Anzahl der PBKDF2-Runden für neue Passwörter.
	DefaultIterations = 600_000
	// SaltBytes ist die Länge des zufälligen Salts.
	SaltBytes = 16
	// KeyBytes ist die Länge des abgeleiteten Schlüssels.
	KeyBytes = 32

	MinPasswordRunes = 12
	MaxPasswordRunes = 128
	MaxPasswordBytes = 512
)

// Hash ist ein gespeicherter Passwort-Hash mit Salt und Rundenanzahl.
type Hash struct {
	Value      string
	Salt       string
	Iterations int
}

// HashPassword erzeugt einen neuen PBKDF2-SHA256-Hash.
func HashPassword(password string) (Hash, error) {
	if err := ValidatePassword(password); err != nil {
		return Hash{}, err
	}
	salt := make([]byte, SaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return Hash{}, fmt.Errorf("Salz konnte nicht erzeugt werden: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, DefaultIterations, KeyBytes)
	if err != nil {
		return Hash{}, fmt.Errorf("Passwort konnte nicht gehasht werden: %w", err)
	}
	return Hash{
		Value:      base64.RawStdEncoding.EncodeToString(key),
		Salt:       base64.RawStdEncoding.EncodeToString(salt),
		Iterations: DefaultIterations,
	}, nil
}

// VerifyPassword prüft ein Passwort gegen einen gespeicherten Hash.
// Ungültige oder fehlende Hashdaten führen zu false, nie zu einem Fehler.
func VerifyPassword(password string, hash Hash) bool {
	if hash.Value == "" || hash.Salt == "" || hash.Iterations <= 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(hash.Salt)
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(hash.Value)
	if err != nil || len(expected) == 0 {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, password, salt, hash.Iterations, len(expected))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// ValidatePassword prüft Länge und Zeichengrenzen eines neuen Passworts.
func ValidatePassword(password string) error {
	runes := utf8.RuneCountInString(password)
	if runes < MinPasswordRunes {
		return fmt.Errorf("Passwort muss mindestens %d Zeichen haben", MinPasswordRunes)
	}
	if runes > MaxPasswordRunes {
		return fmt.Errorf("Passwort darf höchstens %d Zeichen haben", MaxPasswordRunes)
	}
	if len(password) > MaxPasswordBytes {
		return fmt.Errorf("Passwort darf höchstens %d UTF-8-Bytes haben", MaxPasswordBytes)
	}
	if strings.TrimSpace(password) == "" {
		return errors.New("Passwort darf nicht leer sein")
	}
	return nil
}

// GeneratePassword erzeugt ein zufälliges Start- oder Temporärpasswort.
func GeneratePassword() string {
	return rand.Text()
}

// NewToken erzeugt ein zufälliges Sitzungs- oder CSRF-Token.
func NewToken() string {
	return rand.Text()
}

// HashToken speichert Sitzungstokens nie im Klartext in der Datenbank.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
