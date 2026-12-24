package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lum/internal/infra/auth/jwt"
)

func TestTheAPILivesUnderItsPrefix(t *testing.T) {
	tokens, err := jwt.NewJwtService(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewAuthHandler(nil, nil, tokens, configuredWith("", "", ""), "").MapEndpoints(NewAPI(mux, "test", tokens))

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/openapi.json = %d, want 200", response.Code)
	}
	var document struct {
		Servers []struct{ URL string }
		Paths   map[string]map[string]struct{ OperationId string }
	}
	if err := json.Unmarshal(response.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if len(document.Servers) != 1 || document.Servers[0].URL != APIPrefix {
		t.Errorf("servers = %+v, want only %s", document.Servers, APIPrefix)
	}
	if got := document.Paths["/auth/login"]["post"].OperationId; got != "post-auth-login" {
		t.Errorf("POST /auth/login operation id = %q, want post-auth-login, free of the prefix", got)
	}

	response = httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/unknown", nil))
	if response.Code != http.StatusNotFound || response.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("GET /api/v1/unknown = %d %s, want a 404 problem", response.Code, response.Header().Get("Content-Type"))
	}
}
