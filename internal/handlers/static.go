package handlers

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// StaticSite liefert die eingebetteten Dateien aus web/. Unbekannte Pfade
// erhalten die eigene 404-Seite statt der Standardausgabe des Dateiservers.
func StaticSite(web fs.FS) http.Handler {
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Methode nicht erlaubt", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/" {
			name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
			info, err := fs.Stat(web, name)
			if err != nil {
				serveNotFound(w, r, web)
				return
			}
			if info.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func serveNotFound(w http.ResponseWriter, r *http.Request, web fs.FS) {
	content, err := fs.ReadFile(web, "404.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(content)
}
