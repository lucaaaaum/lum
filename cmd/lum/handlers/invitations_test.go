package handlers

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
)

type invitationBody struct {
	Id       string
	Label    *string
	UseCount int  `json:"use_count"`
	MaxUses  *int `json:"max_uses"`
	Status   string
	Creator  struct{ Username string }
}

type createdInvitation struct {
	Invitation invitationBody
	Token      string
}

func createInvitation(t *testing.T, api humatest.TestAPI, token string, body map[string]any) createdInvitation {
	t.Helper()
	response := api.Post("/users/me/invitations", token, body)
	expectStatus(t, response, http.StatusCreated)
	return decode[createdInvitation](t, response)
}

func setRegistration(t *testing.T, api humatest.TestAPI, admin string, registration auth.Registration) {
	t.Helper()
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"auth": map[string]any{"registration": registration}}), http.StatusOK)
}

func registerWith(api humatest.TestAPI, username, invitation string) int {
	return api.Post("/auth/register", map[string]any{"username": username, "password": testPassword, "invitation": invitation}).Code
}

func TestTheAdministratorsLinkAdmitsUnderAdminInvitations(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationAdminInvitations, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	expectStatus(t, api.Post("/users", admin, map[string]any{"username": "carolina", "password": testPassword}), http.StatusCreated)
	carolina := login(t, api, "carolina")

	expectStatus(t, api.Post("/users/me/invitations", carolina, map[string]any{}), http.StatusForbidden)
	link := createInvitation(t, api, admin, map[string]any{"label": "Para Capitu"})
	if link.Token == "" || link.Invitation.Status != "valid" || link.Invitation.Creator.Username != "machado" || *link.Invitation.Label != "Para Capitu" {
		t.Errorf("created = %+v, want a valid link of machado's with its token", link)
	}

	expectStatus(t, api.Post("/auth/invitations/check", map[string]any{"invitation": link.Token}), http.StatusNoContent)
	expectStatus(t, api.Post("/auth/invitations/check", map[string]any{"invitation": "guess"}), http.StatusNotFound)
	if code := registerWith(api, "bentinho", ""); code != http.StatusForbidden {
		t.Errorf("registering without a link = %d, want 403", code)
	}
	if code := registerWith(api, "bentinho", "guess"); code != http.StatusForbidden {
		t.Errorf("registering with a wrong link = %d, want 403", code)
	}
	if code := registerWith(api, "capitu", link.Token); code != http.StatusCreated {
		t.Fatalf("registering with the link = %d, want 201", code)
	}
	capitu := login(t, api, "capitu")
	if me := decode[userBody](t, api.Get("/users/me", capitu)); me.Role != "member" {
		t.Errorf("role = %q, want member", me.Role)
	}

	mine := decode[page[invitationBody]](t, api.Get("/users/me/invitations", admin))
	if mine.TotalCount != 1 || mine.Items[0].UseCount != 1 {
		t.Errorf("machado's links = %+v, want one used once", mine)
	}
	if body := api.Get("/users/me/invitations", admin).Body.String(); strings.Contains(body, link.Token) || strings.Contains(body, "token") {
		t.Errorf("listing shows the token: %s", body)
	}
}

func TestATakenUsernameGivesTheUseBack(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationInvitations, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	link := createInvitation(t, api, admin, map[string]any{"max_uses": 1})

	if code := registerWith(api, "Machado", link.Token); code != http.StatusConflict {
		t.Fatalf("registering a taken username = %d, want 409", code)
	}
	if code := registerWith(api, "capitu", link.Token); code != http.StatusCreated {
		t.Fatalf("registering with the link's one use = %d, want 201", code)
	}
	if code := registerWith(api, "bentinho", link.Token); code != http.StatusForbidden {
		t.Errorf("registering once the link is used up = %d, want 403", code)
	}
	mine := decode[page[invitationBody]](t, api.Get("/users/me/invitations", admin))
	if got := mine.Items[0]; got.Status != "used_up" || got.UseCount != 1 || *got.MaxUses != 1 {
		t.Errorf("link = %+v, want used up after one use", got)
	}
}

func TestAMembersLinkFollowsThePolicyWithoutBeingDeleted(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationInvitations, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	expectStatus(t, api.Post("/users", admin, map[string]any{"username": "carolina", "password": testPassword}), http.StatusCreated)
	carolina := login(t, api, "carolina")
	membersLink := createInvitation(t, api, carolina, map[string]any{})
	adminsLink := createInvitation(t, api, admin, map[string]any{})

	valid := decode[page[invitationBody]](t, api.Get("/invitations", admin))
	if valid.TotalCount != 2 {
		t.Errorf("valid links = %d, want both", valid.TotalCount)
	}
	expectStatus(t, api.Get("/invitations", carolina), http.StatusForbidden)

	setRegistration(t, api, admin, auth.RegistrationAdminInvitations)
	valid = decode[page[invitationBody]](t, api.Get("/invitations", admin))
	if valid.TotalCount != 1 || valid.Items[0].Id != adminsLink.Invitation.Id {
		t.Errorf("valid links = %+v, want only the administrator's", valid)
	}
	if got := decode[page[invitationBody]](t, api.Get("/users/me/invitations", carolina)).Items[0].Status; got != "suspended" {
		t.Errorf("carolina's link = %q, want suspended", got)
	}
	expectStatus(t, api.Post("/auth/invitations/check", map[string]any{"invitation": membersLink.Token}), http.StatusNotFound)

	setRegistration(t, api, admin, auth.RegistrationClosed)
	if valid := decode[page[invitationBody]](t, api.Get("/invitations", admin)); valid.TotalCount != 0 {
		t.Errorf("valid links under closed = %d, want none", valid.TotalCount)
	}
	expectStatus(t, api.Post("/users/me/invitations", admin, map[string]any{}), http.StatusForbidden)

	setRegistration(t, api, admin, auth.RegistrationInvitations)
	if code := registerWith(api, "capitu", membersLink.Token); code != http.StatusCreated {
		t.Errorf("registering once the policy accepts members' links again = %d, want 201", code)
	}
}

func TestRevokingIsForTheCreatorAndTheAdministrator(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	carolina := registerAndLogin(t, api, "carolina", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	first := createInvitation(t, api, carolina, map[string]any{})
	second := createInvitation(t, api, carolina, map[string]any{})

	expectStatus(t, api.Delete("/invitations/"+first.Invitation.Id, capitu), http.StatusNotFound)
	expectStatus(t, api.Delete("/invitations/"+first.Invitation.Id, carolina), http.StatusNoContent)
	expectStatus(t, api.Delete("/invitations/"+second.Invitation.Id, admin), http.StatusNoContent)

	mine := decode[page[invitationBody]](t, api.Get("/users/me/invitations", carolina))
	if mine.TotalCount != 2 || mine.Items[0].Status != "revoked" || mine.Items[1].Status != "revoked" {
		t.Errorf("carolina's links = %+v, want both listed as revoked", mine)
	}
	if code := registerWith(api, "bentinho", first.Token); code != http.StatusForbidden {
		t.Errorf("registering with a revoked link on an open instance = %d, want 403", code)
	}
}

func TestALinkCannotBeBornExpired(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	expectStatus(t, api.Post("/users/me/invitations", admin, map[string]any{"expires_at": time.Now().Add(-time.Minute)}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post("/users/me/invitations", admin, map[string]any{"max_uses": 0}), http.StatusUnprocessableEntity)
	link := createInvitation(t, api, admin, map[string]any{"expires_at": time.Now().Add(time.Hour)})
	if link.Invitation.Status != "valid" {
		t.Errorf("status = %q, want valid", link.Invitation.Status)
	}
}

func TestTooManyWrongLinksFromOneClientWait(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationInvitations, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	link := createInvitation(t, api, admin, map[string]any{})

	for range invitationAttemptLimit - 1 {
		expectStatus(t, api.Post("/auth/invitations/check", map[string]any{"invitation": "guess"}), http.StatusNotFound)
	}
	if code := registerWith(api, "bentinho", "guess"); code != http.StatusForbidden {
		t.Fatalf("the last wrong link before the limit = %d, want 403", code)
	}
	limited := api.Post("/auth/invitations/check", map[string]any{"invitation": link.Token})
	expectStatus(t, limited, http.StatusTooManyRequests)
	if limited.Header().Get("Retry-After") == "" {
		t.Error("429 without Retry-After")
	}
	if code := registerWith(api, "capitu", link.Token); code != http.StatusTooManyRequests {
		t.Errorf("registering with a link once limited = %d, want 429", code)
	}
	expectStatus(t, api.Post("/auth/login", map[string]any{"username": "machado", "password": testPassword}), http.StatusOK)
}
