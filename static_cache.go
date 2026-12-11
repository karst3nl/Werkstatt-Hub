package main

import (
	"net/http"
	"strings"
)

// staticCache hält versionierte CSS- und JavaScript-Dateien lange im Browser.
// HTML und APIs bleiben ohne Cache, damit Updates sofort sichtbar werden.
func staticCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			switch {
			case strings.HasPrefix(r.URL.Path, "/css/"), strings.HasPrefix(r.URL.Path, "/js/"):
				if r.URL.Query().Get("v") != "" {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}
			default:
				w.Header().Set("Cache-Control", "no-store")
			}
		}
		next.ServeHTTP(w, r)
	})
}
