package handlers

import (
	"net/http"
	"testing"

	"lum/internal/domain/auth"
)

func TestRegistrationRejectsInvalidAccounts(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)

	tests := []struct {
		name     string
		username string
		password string
		want     int
	}{
		{"username with a space", "machado de assis", testPassword, http.StatusUnprocessableEntity},
		{"username taken in another case", "Machado", testPassword, http.StatusConflict},
		{"password too short", "capitu", "short", http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectStatus(t, api.Post("/auth/register", map[string]any{"username": tt.username, "password": tt.password}), tt.want)
		})
	}
}

func TestLoginRefusesWrongCredentials(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)

	tests := []struct {
		name     string
		username string
		password string
	}{
		{"wrong password", "machado", "not the right passphrase"},
		{"unknown username", "capitu", testPassword},
		{"username no account can have", "machado de assis", testPassword},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := api.Post("/auth/login", map[string]any{"username": tt.username, "password": tt.password})
			expectStatus(t, response, http.StatusUnauthorized)
			if got := decode[map[string]any](t, response)["detail"]; got != "Invalid username or password" {
				t.Errorf("detail = %v, want the same answer whatever was wrong", got)
			}
		})
	}
}
