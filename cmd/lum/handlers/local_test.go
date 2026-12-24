package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"lum/internal/domain/auth"
)

const testLocalSecret = "local-secret-0123456789abcdef0123"

func TestLocalModeOpensOneAccountWithoutAPassword(t *testing.T) {
	api := newLocalTestAPI(t, testLocalSecret)

	if server := decode[serverBody](t, api.Get("/server")); !server.Local {
		t.Error("server.local = false, want true")
	}
	expectStatus(t, api.Post("/auth/local", map[string]any{"secret": "a guess"}), http.StatusUnauthorized)

	first := openLocally(t, api)
	second := openLocally(t, api)
	type account struct{ Id, Role string }
	me := decode[account](t, api.Get("/users/me", first))
	if me.Role != "admin" {
		t.Errorf("role = %q, want admin", me.Role)
	}
	if again := decode[account](t, api.Get("/users/me", second)); again != me {
		t.Errorf("the second start opened %+v, want %+v", again, me)
	}
	expectStatus(t, api.Get("/users/me/settings", first), http.StatusOK)
	expectStatus(t, api.Post("/auth/login", map[string]any{"username": "reader", "password": ""}), http.StatusUnauthorized)
}

func openLocally(t *testing.T, api interface {
	Post(string, ...any) *httptest.ResponseRecorder
}) string {
	t.Helper()
	response := api.Post("/auth/local", map[string]any{"secret": testLocalSecret})
	expectStatus(t, response, http.StatusOK)
	return "Authorization: Bearer " + decode[struct{ Token string }](t, response).Token
}

func TestAServerIsNotOpenedLocally(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	expectStatus(t, api.Post("/auth/local", map[string]any{"secret": testLocalSecret}), http.StatusForbidden)
}

func TestOnlyThisComputerIsAnswered(t *testing.T) {
	handler := OnlyFromThisComputer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for host, want := range map[string]int{
		"127.0.0.1:4321":     http.StatusNoContent,
		"localhost:4321":     http.StatusNoContent,
		"[::1]:4321":         http.StatusNoContent,
		"127.0.0.1":          http.StatusNoContent,
		"rebound.example:80": http.StatusMisdirectedRequest,
		"rebound.example":    http.StatusMisdirectedRequest,
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Host = host
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != want {
			t.Errorf("Host %q = %d, want %d", host, response.Code, want)
		}
	}
}
