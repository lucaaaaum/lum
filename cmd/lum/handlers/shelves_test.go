package handlers

import (
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
)

type shelfBody struct {
	Id            string
	Name          string
	Description   string
	Visibility    string
	OwnerId       string `json:"owner_id"`
	Instance      bool
	DocumentCount int  `json:"document_count"`
	CanEdit       bool `json:"can_edit"`
}

func createShelf(t *testing.T, api humatest.TestAPI, user string, body map[string]any) shelfBody {
	t.Helper()
	response := api.Post("/shelves", user, body)
	expectStatus(t, response, http.StatusCreated)
	return decode[shelfBody](t, response)
}

func shelfNames(t *testing.T, api humatest.TestAPI, user, query string) string {
	t.Helper()
	listed := decode[page[shelfBody]](t, api.Get("/shelves"+query, user))
	names := make([]string, len(listed.Items))
	for i, shelf := range listed.Items {
		names[i] = shelf.Name
	}
	if listed.TotalCount != len(names) {
		t.Errorf("total_count = %d for %d shelves", listed.TotalCount, len(names))
	}
	return strings.Join(names, ",")
}

func documentIds(t *testing.T, api humatest.TestAPI, user, query string) string {
	t.Helper()
	listed := decode[page[documentBody]](t, api.Get("/documents"+query, user))
	ids := make([]string, len(listed.Items))
	for i, doc := range listed.Items {
		ids[i] = doc.Id
	}
	return strings.Join(ids, ",")
}

func TestShelvesAreSeenAsTheirVisibilitySays(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", map[string]any{"profile_visibility": "public"})
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	escobar := registerAndLogin(t, api, "escobar", nil)

	secret := createShelf(t, api, capitu, map[string]any{"name": "Cartas"})
	if secret.Visibility != "private" || secret.Instance || !secret.CanEdit || secret.OwnerId == "" {
		t.Errorf("new shelf = %+v", secret)
	}
	open := createShelf(t, api, capitu, map[string]any{"name": "Romances", "description": "Os de que gosto", "visibility": "public"})
	expectStatus(t, api.Patch("/users/me/settings", escobar, map[string]any{"default_shelf_visibility": "public"}), http.StatusOK)
	hidden := createShelf(t, api, escobar, map[string]any{"name": "Negócios"})
	if hidden.Visibility != "public" {
		t.Errorf("visibility = %q, want the user's default, public", hidden.Visibility)
	}

	if got := shelfNames(t, api, bentinho, ""); got != "Romances" {
		t.Errorf("bentinho sees %q, want Romances: escobar's account is private", got)
	}
	if got := shelfNames(t, api, capitu, ""); got != "Cartas,Romances" {
		t.Errorf("capitu sees %q", got)
	}
	shown := decode[shelfBody](t, api.Get("/shelves/"+open.Id, bentinho))
	if shown.CanEdit || shown.Description != "Os de que gosto" {
		t.Errorf("bentinho reads %+v", shown)
	}
	expectStatus(t, api.Get("/shelves/"+secret.Id, bentinho), http.StatusNotFound)
	expectStatus(t, api.Get("/shelves/"+hidden.Id, bentinho), http.StatusNotFound)
	expectStatus(t, api.Patch("/shelves/"+secret.Id, bentinho, map[string]any{"name": "Minhas"}), http.StatusNotFound)
	expectStatus(t, api.Patch("/shelves/"+open.Id, bentinho, map[string]any{"name": "Meus"}), http.StatusForbidden)
	expectStatus(t, api.Delete("/shelves/"+open.Id, bentinho), http.StatusForbidden)

	renamed := api.Patch("/shelves/"+open.Id, capitu, map[string]any{"name": "Romances lidos", "description": "", "visibility": "private"})
	expectStatus(t, renamed, http.StatusOK)
	if got := decode[shelfBody](t, renamed); got.Name != "Romances lidos" || got.Description != "" || got.Visibility != "private" {
		t.Errorf("renamed = %+v", got)
	}
	expectStatus(t, api.Get("/shelves/"+open.Id, bentinho), http.StatusNotFound)

	expectStatus(t, api.Delete("/shelves/"+secret.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Get("/shelves/"+secret.Id, capitu), http.StatusNotFound)
	expectStatus(t, api.Post("/shelves", capitu, map[string]any{"name": ""}), http.StatusUnprocessableEntity)
}

func TestTheAdministratorKeepsTheInstancesShelves(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPrivate)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)

	expectStatus(t, api.Post("/shelves", capitu, map[string]any{"name": "Clube do livro", "instance": true}), http.StatusForbidden)
	club := createShelf(t, api, admin, map[string]any{"name": "Clube do livro", "instance": true, "visibility": "private"})
	if !club.Instance || club.OwnerId != "" || club.Visibility != "public" {
		t.Errorf("instance shelf = %+v", club)
	}
	createShelf(t, api, capitu, map[string]any{"name": "A ler"})
	createShelf(t, api, admin, map[string]any{"name": "Antigos"})

	if got := shelfNames(t, api, capitu, ""); got != "Clube do livro,A ler" {
		t.Errorf("capitu sees %q, want the instance's shelves first", got)
	}
	if got := shelfNames(t, api, capitu, "?instance=true"); got != "Clube do livro" {
		t.Errorf("instance shelves = %q", got)
	}
	if got := shelfNames(t, api, capitu, "?instance=false"); got != "A ler" {
		t.Errorf("users' shelves = %q", got)
	}
	adminId := decode[userBody](t, api.Get("/users/me", admin)).Id
	if got := shelfNames(t, api, admin, "?owner_id="+adminId); got != "Antigos" {
		t.Errorf("the administrator's shelves = %q", got)
	}
	for query, want := range map[string]string{
		"?q=CLUBE":        "Clube do livro",
		"?q=ler":          "A ler",
		"?q=tudo":         "",
		"?editable=true":  "A ler",
		"?editable=false": "Clube do livro",
		"?owner=me":       "A ler",
		"?owner=others":   "",
		"?id=" + club.Id:  "Clube do livro",
	} {
		if got := shelfNames(t, api, capitu, query); got != want {
			t.Errorf("capitu's shelves%s = %q, want %q", query, got, want)
		}
	}
	if got := shelfNames(t, api, admin, "?editable=true"); got != "Clube do livro,Antigos" {
		t.Errorf("shelves the administrator may change = %q", got)
	}
	if got := shelfNames(t, api, admin, "?editable=false"); got != "" {
		t.Errorf("shelves the administrator may not change = %q, want none: capitu's is private", got)
	}

	if shown := decode[shelfBody](t, api.Get("/shelves/"+club.Id, capitu)); shown.CanEdit {
		t.Error("a member may change the instance's shelf")
	}
	expectStatus(t, api.Patch("/shelves/"+club.Id, capitu, map[string]any{"name": "Meu clube"}), http.StatusForbidden)
	updated := api.Patch("/shelves/"+club.Id, admin, map[string]any{"visibility": "private"})
	expectStatus(t, updated, http.StatusOK)
	if got := decode[shelfBody](t, updated); got.Visibility != "public" {
		t.Errorf("visibility = %q, the instance's shelves stay public", got.Visibility)
	}
}

func TestDocumentsGoOnShelvesTheUserMayChange(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)

	mine := upload(t, api, capitu, map[string]string{"description": "Diário"})
	shared := upload(t, api, bentinho, map[string]string{"description": "Dom Casmurro", "visibility": "public"})
	hidden := upload(t, api, bentinho, map[string]string{"description": "Cartas"})
	shelf := createShelf(t, api, capitu, map[string]any{"name": "Favoritos", "visibility": "public"})
	documents := "/shelves/" + shelf.Id + "/documents/"

	expectStatus(t, api.Put(documents+mine.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Put(documents+shared.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Put(documents+shared.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Put(documents+hidden.Id, capitu), http.StatusNotFound)
	expectStatus(t, api.Put(documents+mine.Id, bentinho), http.StatusForbidden)
	expectStatus(t, api.Delete(documents+mine.Id, bentinho), http.StatusForbidden)
	expectStatus(t, api.Put("/shelves/"+shelf.Id+"/documents/0190d4e1-0000-7000-8000-000000000000", capitu), http.StatusNotFound)

	if got := documentIds(t, api, capitu, "?shelf_id="+shelf.Id); got != shared.Id+","+mine.Id {
		t.Errorf("capitu's shelf holds %q", got)
	}
	if got := decode[shelfBody](t, api.Get("/shelves/"+shelf.Id, capitu)); got.DocumentCount != 2 {
		t.Errorf("document_count = %d for its owner", got.DocumentCount)
	}
	if got := documentIds(t, api, bentinho, "?shelf_id="+shelf.Id); got != shared.Id {
		t.Errorf("bentinho sees %q on capitu's shelf, want only what he sees", got)
	}
	if got := decode[shelfBody](t, api.Get("/shelves/"+shelf.Id, bentinho)); got.DocumentCount != 1 {
		t.Errorf("document_count = %d for bentinho", got.DocumentCount)
	}
	if got := shelfNames(t, api, bentinho, "?document_id="+shared.Id); got != "Favoritos" {
		t.Errorf("shelves holding Dom Casmurro = %q", got)
	}

	expectStatus(t, api.Patch("/shelves/"+shelf.Id, capitu, map[string]any{"visibility": "private"}), http.StatusOK)
	if got := documentIds(t, api, bentinho, "?shelf_id="+shelf.Id); got != "" {
		t.Errorf("bentinho sees %q on a private shelf", got)
	}

	expectStatus(t, api.Delete(documents+shared.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Delete(documents+shared.Id, capitu), http.StatusNoContent)
	if got := documentIds(t, api, capitu, "?shelf_id="+shelf.Id); got != mine.Id {
		t.Errorf("after removing, the shelf holds %q", got)
	}

	club := createShelf(t, api, admin, map[string]any{"name": "Clube", "instance": true})
	expectStatus(t, api.Put("/shelves/"+club.Id+"/documents/"+shared.Id, capitu), http.StatusForbidden)
	expectStatus(t, api.Put("/shelves/"+club.Id+"/documents/"+shared.Id, admin), http.StatusNoContent)

	expectStatus(t, api.Delete("/shelves/"+shelf.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Get("/documents/"+mine.Id, capitu), http.StatusOK)
}
