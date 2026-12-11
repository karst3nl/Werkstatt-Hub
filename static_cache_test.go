package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaticCache(t *testing.T) {
	handler := staticCache(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, test := range []struct {
		name   string
		target string
		want   string
	}{
		{"versioniertes CSS", "/css/app.css?v=1", "public, max-age=31536000, immutable"},
		{"unversioniertes CSS", "/css/app.css", "no-cache"},
		{"HTML", "/", "no-store"},
		{"API", "/api/dashboard", "no-store"},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.target, nil))
			if got := recorder.Header().Get("Cache-Control"); got != test.want {
				t.Fatalf("Cache-Control = %q, erwartet %q", got, test.want)
			}
		})
	}
}
