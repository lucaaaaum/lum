package handlers

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
)

type personalTokenBody struct {
	Id         string
	Label      string
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type createdPersonalToken struct {
	PersonalToken personalTokenBody `json:"personal_token"`
	Secret        string
}

func createPersonalToken(t *testing.T, api humatest.TestAPI, user string, body map[string]any) createdPersonalToken {
	t.Helper()
	response := api.Post("/users/me/personal-tokens", user, body)
	expectStatus(t, response, http.StatusCreated)
	return decode[createdPersonalToken](t, response)
}

func personalTokensOf(t *testing.T, api humatest.TestAPI, user string) []personalTokenBody {
	t.Helper()
	response := api.Get("/users/me/personal-tokens", user)
	expectStatus(t, response, http.StatusOK)
	return decode[page[personalTokenBody]](t, response).Items
}

func TestAPersonalTokensSecretIsShownOnce(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	created := createPersonalToken(t, api, machado, map[string]any{"label": "Claude Code"})
	if !strings.HasPrefix(created.Secret, "lum_") || len(created.Secret) != 47 {
		t.Errorf("secret = %q, want lum_ and 43 characters", created.Secret)
	}
	listed := api.Get("/users/me/personal-tokens", machado).Body.String()
	if strings.Contains(listed, created.Secret) || !strings.Contains(listed, "Claude Code") {
		t.Errorf("listed = %s, want the label and no secret", listed)
	}
}

func TestAPersonalTokenDoesNotOpenTheAPI(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	created := createPersonalToken(t, api, machado, map[string]any{"label": "Claude Code"})

	expectStatus(t, api.Get("/users/me", "Authorization: Bearer "+created.Secret), http.StatusUnauthorized)
}

func TestAPersonalTokenIsNotBornExpired(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	expired := api.Post("/users/me/personal-tokens", machado, map[string]any{"label": "x", "expires_at": "1899-12-31T00:00:00Z"})
	expectStatus(t, expired, http.StatusUnprocessableEntity)
}

func TestUsersDeleteOnlyTheirOwnPersonalTokens(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	created := createPersonalToken(t, api, capitu, map[string]any{"label": "Claude Code"})
	path := "/users/me/personal-tokens/" + created.PersonalToken.Id

	if others := personalTokensOf(t, api, machado); len(others) != 0 {
		t.Errorf("the administrator sees %v, want none of another user's tokens", others)
	}
	expectStatus(t, api.Delete(path, machado), http.StatusNotFound)
	expectStatus(t, api.Delete(path, capitu), http.StatusNoContent)
	if left := personalTokensOf(t, api, capitu); len(left) != 0 {
		t.Errorf("left = %v, want none", left)
	}
}
