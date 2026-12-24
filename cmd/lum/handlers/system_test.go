package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"lum/internal/application/system"
	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

type setting[T any] struct {
	Value  T
	Locked bool
}

type systemSettingsBody struct {
	Instance struct {
		Name setting[string]
	}
	Auth struct {
		Registration   setting[string]
		UserVisibility setting[string] `json:"user_visibility"`
	}
	Documents struct {
		Download setting[string]
	}
	Library struct {
		Layout   setting[string]
		Template setting[string]
	}
	Metadata struct {
		Sources setting[[]string]
	}
}

func TestOnlyTheAdministratorSeesAndChangesTheSystemSettings(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	member := registerAndLogin(t, api, "capitu", nil)

	expectStatus(t, api.Get("/system/settings", member), http.StatusForbidden)
	expectStatus(t, api.Patch("/system/settings", member, map[string]any{"auth": map[string]any{"registration": "closed"}}), http.StatusForbidden)

	got := decode[systemSettingsBody](t, api.Get("/system/settings", admin))
	if got.Auth.Registration.Value != "open" || got.Auth.UserVisibility.Value != "user_choice" || got.Documents.Download.Value != "owner_choice" || got.Library.Layout.Value != "organized" || got.Library.Template.Value != documents.DefaultPathTemplate().String() || len(got.Metadata.Sources.Value) != 1 {
		t.Errorf("settings = %+v, want the configured ones", got)
	}
	if got.Auth.Registration.Locked || got.Library.Template.Locked {
		t.Errorf("settings = %+v, want none locked", got)
	}
}

func TestEverySignedInUserSeesThePublicSettingsAlone(t *testing.T) {
	api := newTestAPIWithDownload(t, auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadForbidden)
	registerAndLogin(t, api, "machado", nil)
	member := registerAndLogin(t, api, "capitu", nil)

	response := api.Get("/system/settings/public", member)
	expectStatus(t, response, http.StatusOK)
	got := decode[map[string]any](t, response)
	want := map[string]any{
		"auth":        map[string]any{"user_visibility": "public"},
		"documents":   map[string]any{"download": "forbidden", "identification": "owner_choice"},
		"reading":     map[string]any{"visibility": "user_choice"},
		"annotations": map[string]any{"visibility": "user_choice"},
		"reader":      map[string]any{"fetch_ahead": float64(10), "fetch_behind": float64(5)},
	}
	delete(got, "$schema")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("public settings = %v, want %v", got, want)
	}
}

func TestChangedSettingsApplyAtOnce(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"owner_note": "Capitu's copy", "visibility": "public"})
	download := "/documents/" + doc.Id + "/file/download"
	expectStatus(t, api.Get(download, bentinho), http.StatusOK)

	changed := decode[systemSettingsBody](t, api.Patch("/system/settings", admin, map[string]any{
		"auth":      map[string]any{"registration": "closed", "user_visibility": "public"},
		"documents": map[string]any{"download": "forbidden"},
		"metadata":  map[string]any{"sources": []string{}},
	}))
	if changed.Auth.Registration.Value != "closed" || changed.Documents.Download.Value != "forbidden" || changed.Metadata.Sources.Value == nil || len(changed.Metadata.Sources.Value) != 0 {
		t.Errorf("settings = %+v, want the changes", changed)
	}

	expectStatus(t, api.Post("/auth/register", map[string]any{"username": "escobar", "password": testPassword}), http.StatusForbidden)
	expectStatus(t, api.Get(download, bentinho), http.StatusForbidden)
	if listed := decode[page[idBody]](t, api.Get("/users", bentinho)); listed.TotalCount != 3 {
		t.Errorf("bentinho sees %d accounts, want all 3 once visibility is public", listed.TotalCount)
	}
	if got := decode[systemSettingsBody](t, api.Get("/system/settings", admin)); got.Auth.Registration.Value != "closed" {
		t.Errorf("registration = %q after the change, want closed", got.Auth.Registration.Value)
	}
}

func TestLockedSettingsCannotBeChanged(t *testing.T) {
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice)
	configured.Locked[system.KeyLibraryTemplate] = true
	api := newTestAPIFor(t, t.TempDir(), configured, func(context.Context, uuid.UUID) error { return nil }, func(context.Context, documents.LibrarySettings) error { return nil })
	admin := registerAndLogin(t, api, "machado", nil)

	if got := decode[systemSettingsBody](t, api.Get("/system/settings", admin)); !got.Library.Template.Locked || got.Library.Layout.Locked {
		t.Errorf("library = %+v, want only the template locked", got.Library)
	}
	response := api.Patch("/system/settings", admin, map[string]any{
		"auth":    map[string]any{"registration": "closed"},
		"library": map[string]any{"template": "{title}"},
	})
	expectStatus(t, response, http.StatusConflict)
	if got := decode[systemSettingsBody](t, api.Get("/system/settings", admin)); got.Auth.Registration.Value != "open" {
		t.Errorf("registration = %q, want nothing changed by a refused request", got.Auth.Registration.Value)
	}
}

func TestInvalidSettingsAreRejected(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)

	for _, body := range []map[string]any{
		{"library": map[string]any{"template": "{author}/{isbn13}"}},
		{"library": map[string]any{"layout": "by_author"}},
		{"metadata": map[string]any{"sources": []string{"goodreads"}}},
	} {
		expectStatus(t, api.Patch("/system/settings", admin, body), http.StatusUnprocessableEntity)
	}
}

func TestANewLayoutOrTemplateRearrangesTheLibrary(t *testing.T) {
	var scheduled []documents.LibrarySettings
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice)
	api := newTestAPIFor(t, t.TempDir(), configured, func(context.Context, uuid.UUID) error { return nil }, func(_ context.Context, library documents.LibrarySettings) error {
		scheduled = append(scheduled, library)
		return nil
	})
	admin := registerAndLogin(t, api, "machado", nil)

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"auth": map[string]any{"registration": "closed"}}), http.StatusOK)
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"library": map[string]any{"layout": "organized"}}), http.StatusOK)
	if len(scheduled) != 0 {
		t.Fatalf("scheduled %d arrangements, want none while files stay where they are", len(scheduled))
	}

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"library": map[string]any{"template": "{author}/{title}"}}), http.StatusOK)
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"library": map[string]any{"layout": "fixed"}}), http.StatusOK)
	if len(scheduled) != 2 || scheduled[0].Template.String() != "{author}/{title}" || scheduled[1].Layout != documents.LibraryFixed {
		t.Errorf("scheduled %+v, want one arrangement per change that moves files", scheduled)
	}
}

func TestTheAdministratorNamesTheInstance(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)

	if got := decode[systemSettingsBody](t, api.Get("/system/settings", admin)); got.Instance.Name.Value != "lum" || got.Instance.Name.Locked {
		t.Errorf("instance name = %+v, want the configured lum, unlocked", got.Instance.Name)
	}
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"instance": map[string]any{"name": "   "}}), http.StatusUnprocessableEntity)
	got := decode[systemSettingsBody](t, api.Patch("/system/settings", admin, map[string]any{"instance": map[string]any{"name": "  Biblioteca de Itaguaí "}}))
	if got.Instance.Name.Value != "Biblioteca de Itaguaí" {
		t.Errorf("instance name = %q, want the new one, trimmed", got.Instance.Name.Value)
	}
}

func TestTheReaderFetchesWithinTheInstanceLimitAndKeepsTheUsersChoice(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	fetch := func(response *httptest.ResponseRecorder) [2]any {
		expectStatus(t, response, http.StatusOK)
		got := decode[map[string]any](t, response)
		return [2]any{got["reader_fetch_ahead"], got["reader_fetch_behind"]}
	}
	limit := func(ahead, behind int) {
		expectStatus(t, api.Patch("/system/settings", admin, map[string]any{
			"reader": map[string]any{"fetch_ahead": ahead, "fetch_behind": behind},
		}), http.StatusOK)
	}

	if got := fetch(api.Get("/users/me/settings", capitu)); got != [2]any{float64(10), float64(5)} {
		t.Errorf("without a choice the reader fetches %v, want the limit, 10 and 5", got)
	}
	if got := fetch(api.Patch("/users/me/settings", capitu, map[string]any{"reader_fetch_ahead": 8, "reader_fetch_behind": 2})); got != [2]any{float64(8), float64(2)} {
		t.Errorf("choosing 8 and 2 fetches %v, want 8 and 2", got)
	}
	limit(3, 1)
	if got := fetch(api.Get("/users/me/settings", capitu)); got != [2]any{float64(3), float64(1)} {
		t.Errorf("under a lowered limit of 3 and 1 the reader fetches %v, want 3 and 1", got)
	}
	expectStatus(t, api.Patch("/users/me/settings", capitu, map[string]any{"reader_fetch_ahead": 4}), http.StatusUnprocessableEntity)
	limit(1000, 20)
	if got := fetch(api.Get("/users/me/settings", capitu)); got != [2]any{float64(8), float64(2)} {
		t.Errorf("once the limit is raised again the reader fetches %v, want the choice kept, 8 and 2", got)
	}
	if public := decode[map[string]any](t, api.Get("/system/settings/public", capitu)); !reflect.DeepEqual(public["reader"], map[string]any{"fetch_ahead": float64(1000), "fetch_behind": float64(20)}) {
		t.Errorf("public reader settings = %v, want the limit, 1000 and 20", public["reader"])
	}
	expectStatus(t, api.Patch("/users/me/settings", capitu, map[string]any{"reader_fetch_ahead": 1001}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch("/users/me/settings", capitu, map[string]any{"reader_fetch_behind": -1}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"reader": map[string]any{"fetch_behind": -1}}), http.StatusUnprocessableEntity)
}
