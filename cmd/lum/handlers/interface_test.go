package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTheInterfaceRoutesUnknownPathsToItsPage(t *testing.T) {
	files := fstest.MapFS{
		"index.html":                   {Data: []byte("<!doctype html><title>lum</title>")},
		"favicon.svg":                  {Data: []byte("<svg/>")},
		"_app/immutable/entry/app.js":  {Data: []byte("export {}")},
		"_app/version.json":            {Data: []byte(`{"version":"1"}`)},
		"_app/immutable/assets/folder": {Mode: 0o755 | 1<<31},
	}
	tests := []struct {
		path        string
		status      int
		body        string
		contentType string
		cache       string
	}{
		{"/", http.StatusOK, "<title>lum</title>", "text/html", "no-cache"},
		{"/documents/0193", http.StatusOK, "<title>lum</title>", "text/html", "no-cache"},
		{"/favicon.svg", http.StatusOK, "<svg/>", "image/svg+xml", "no-cache"},
		{"/_app/version.json", http.StatusOK, `"version"`, "application/json", "no-cache"},
		{"/_app/immutable/entry/app.js", http.StatusOK, "export {}", "text/javascript", "public, max-age=31536000, immutable"},
		{"/_app/immutable/assets/folder", http.StatusOK, "<title>lum</title>", "text/html", "no-cache"},
		{"/../index.html", http.StatusBadRequest, "invalid URL path", "text/plain", ""},
	}
	handler := Interface(files)
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.URL.Path = tt.path
			handler.ServeHTTP(response, request)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d", response.Code, tt.status)
			}
			if !strings.Contains(response.Body.String(), tt.body) {
				t.Errorf("body = %q, want it to contain %q", response.Body.String(), tt.body)
			}
			if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, tt.contentType) {
				t.Errorf("Content-Type = %q, want %q", got, tt.contentType)
			}
			if got := response.Header().Get("Cache-Control"); got != tt.cache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.cache)
			}
		})
	}
}

func TestAnInterfaceNotBuiltSaysHowToBuildIt(t *testing.T) {
	response := httptest.NewRecorder()
	Interface(fstest.MapFS{}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/documents", nil))
	if response.Code != http.StatusNotFound || !strings.Contains(response.Body.String(), "npm run build") {
		t.Errorf("status = %d, body = %q; want 404 saying how to build the interface", response.Code, response.Body.String())
	}
}
