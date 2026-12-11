package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/karst3nl/werkstatt-hub/internal/database"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := database.OpenWithMigration(path)
	if err != nil {
		t.Fatal(err)
	}
	store := database.NewStore(db)
	t.Cleanup(func() { _ = store.Close() })
	return New(store, "test", path, time.Now(), Options{SessionTTL: time.Hour})
}

func TestHealth(t *testing.T) {
	handler := newTestHandler(t)
	recorder := httptest.NewRecorder()
	handler.health(recorder, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200", recorder.Code)
	}
	var response healthResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Status != "ok" || response.Version != "test" || response.Schema != database.CurrentSchema {
		t.Fatalf("unerwartete Antwort: %+v", response)
	}
}

func TestDashboard(t *testing.T) {
	handler := newTestHandler(t)
	recorder := httptest.NewRecorder()
	handler.dashboard(recorder, httptest.NewRequest(http.MethodGet, "/api/dashboard", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200", recorder.Code)
	}
	var response dashboardResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.App != "Werkstatt-Hub" {
		t.Fatalf("App = %q", response.App)
	}
	if len(response.Modules) < 5 {
		t.Fatalf("Module = %d, erwartet mindestens 5", len(response.Modules))
	}
	if response.System.Schema != database.CurrentSchema {
		t.Fatalf("Schema = %d", response.System.Schema)
	}
}

func TestStaticSite(t *testing.T) {
	web := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<h1>Start</h1>")},
		"404.html":   &fstest.MapFile{Data: []byte("<h1>Nicht gefunden</h1>")},
		"css/app.css": &fstest.MapFile{
			Data: []byte("body{}"),
		},
	}
	site := StaticSite(web)

	for _, test := range []struct {
		path   string
		status int
		body   string
	}{
		{"/", http.StatusOK, "<h1>Start</h1>"},
		{"/css/app.css", http.StatusOK, "body{}"},
		{"/fehlt", http.StatusNotFound, "<h1>Nicht gefunden</h1>"},
	} {
		recorder := httptest.NewRecorder()
		site.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
		if recorder.Code != test.status {
			t.Errorf("%s: Status = %d, erwartet %d", test.path, recorder.Code, test.status)
		}
		if test.body != "" && recorder.Body.String() != test.body {
			t.Errorf("%s: Body = %q", test.path, recorder.Body.String())
		}
	}
}

func TestStaticSiteRejectsPost(t *testing.T) {
	site := StaticSite(fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("x")}})
	recorder := httptest.NewRecorder()
	site.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Status = %d, erwartet 405", recorder.Code)
	}
}
