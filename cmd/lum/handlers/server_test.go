package handlers

import (
	"net/http"
	"testing"

	"lum/internal/domain/auth"
)

type serverBody struct {
	Name         string
	Version      string
	Registration string
	NeedsSetup   bool `json:"needs_setup"`
	Local        bool
}

func TestTheServerTellsAClientHowToEnterIt(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)

	got := decode[serverBody](t, api.Get("/server"))
	if want := (serverBody{Name: "lum", Version: "test", Registration: "closed", NeedsSetup: true}); got != want {
		t.Errorf("before any account, server = %+v, want %+v", got, want)
	}

	admin := registerAndLogin(t, api, "machado", nil)
	if got := decode[serverBody](t, api.Get("/server")); got.NeedsSetup {
		t.Error("needs_setup = true once the administrator exists, want false")
	}

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{
		"instance": map[string]any{"name": "Biblioteca de Itaguaí"},
		"auth":     map[string]any{"registration": "open"},
	}), http.StatusOK)
	got = decode[serverBody](t, api.Get("/server"))
	if got.Name != "Biblioteca de Itaguaí" || got.Registration != "open" {
		t.Errorf("server = %+v, want the name and the registration the administrator chose", got)
	}
}
