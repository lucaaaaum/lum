package handlers

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
)

// bookEPUB builds a readable EPUB of one work, without an ISBN, so every
// book gets an edition of its own.
func bookEPUB(t *testing.T, title, author, language string) []byte {
	t.Helper()
	return readableEPUB(t, map[string]string{"content.opf": fmt.Sprintf(`<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">%s</dc:identifier>
    <dc:title>%s</dc:title>
    <dc:creator>%s</dc:creator>
    <dc:language>%s</dc:language>
  </metadata>
  <manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest>
  <spine><itemref idref="c1"/></spine>
</package>`, title, title, author, language)})
}

type authorBody struct {
	Id   string
	Name string
}

func TestDocumentsAreFilteredByEveryFilterGiven(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)

	dom := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt-BR")).Id
	iracema := uploadEPUB(t, api, machado, bookEPUB(t, "Iracema", "José de Alencar", "pt")).Id
	sketch := uploadEPUB(t, api, machado, bookEPUB(t, "Sketch of the Analytical Engine", "Ada Lovelace", "en")).Id
	pdf := upload(t, api, machado, map[string]string{"owner_note": "Notas"}).Id
	memorias := uploadEPUB(t, api, capitu, bookEPUB(t, "Memórias Póstumas de Brás Cubas", "Machado de Assis", "pt-BR")).Id
	expectStatus(t, api.Patch("/documents/"+memorias, capitu, map[string]any{"visibility": "public"}), http.StatusOK)
	uploadEPUB(t, api, capitu, bookEPUB(t, "Diário", "Capitu", "pt-BR"))

	expectStatus(t, api.Patch(readingOf(dom), machado, map[string]any{"status": "read", "rating": 8}), http.StatusOK)
	expectStatus(t, api.Patch(readingOf(iracema), machado, map[string]any{"status": "reading", "rating": 4}), http.StatusOK)
	expectStatus(t, api.Patch(readingOf(sketch), machado, map[string]any{"rating": 10}), http.StatusOK)
	expectStatus(t, api.Patch(readingOf(memorias), capitu, map[string]any{"status": "read"}), http.StatusOK)

	if languages := decode[[]string](t, api.Get("/documents/languages", machado)); fmt.Sprint(languages) != "[en pt pt-BR]" {
		t.Errorf("languages = %v", languages)
	}
	authors := map[string]string{}
	for query, want := range map[string]string{
		"":                  "[Ada Lovelace José de Alencar Machado de Assis] 3",
		"?limit=1&offset=1": "[José de Alencar] 3",
		"?q=MACHADO":        "[Machado de Assis] 1",
		"?q=capitu":         "[] 0",
	} {
		listed := decode[page[authorBody]](t, api.Get("/documents/authors"+query, machado))
		names := []string{}
		for _, author := range listed.Items {
			authors[author.Name] = author.Id
			names = append(names, author.Name)
		}
		if got := fmt.Sprint(names, " ", listed.TotalCount); got != want {
			t.Errorf("authors%s = %s, want %s, among those of the documents machado sees", query, got, want)
		}
	}

	shelf := createShelf(t, api, machado, map[string]any{"name": "Brasileiros"})
	other := createShelf(t, api, machado, map[string]any{"name": "Estrangeiros"})
	expectStatus(t, api.Put("/shelves/"+shelf.Id+"/documents/"+dom, machado), http.StatusNoContent)
	expectStatus(t, api.Put("/shelves/"+shelf.Id+"/documents/"+memorias, machado), http.StatusNoContent)
	expectStatus(t, api.Put("/shelves/"+other.Id+"/documents/"+sketch, machado), http.StatusNoContent)

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"everything", "", []string{memorias, pdf, sketch, iracema, dom}},
		{"title or file name", "?q=casmurro", []string{pdf, dom}},
		{"title", "?q=br%C3%A1s+cubas", []string{memorias}},
		{"author's name", "?q=ALENCAR", []string{iracema}},
		{"file name", "?q=dom-casmurro.pdf", []string{pdf}},
		{"author", "?author_id=" + authors["Machado de Assis"], []string{memorias, dom}},
		{"either author", "?author_id=" + authors["Ada Lovelace"] + "&author_id=" + authors["José de Alencar"], []string{sketch, iracema}},
		{"language", "?language=pt-BR", []string{memorias, dom}},
		{"either language", "?language=en&language=pt", []string{sketch, iracema}},
		{"status", "?status=read", []string{dom}},
		{"either status", "?status=read&status=reading", []string{iracema, dom}},
		{"no status", "?status=none", []string{memorias, pdf, sketch}},
		{"no status or reading", "?status=none&status=reading", []string{memorias, pdf, sketch, iracema}},
		{"rating", "?min_rating=8", []string{sketch, dom}},
		{"shelf", "?shelf_id=" + shelf.Id, []string{memorias, dom}},
		{"either shelf", "?shelf_id=" + shelf.Id + "&shelf_id=" + other.Id, []string{memorias, sketch, dom}},
		{"format", "?format=pdf", []string{pdf}},
		{"owner", "?owner=others", []string{memorias}},
		{"own", "?owner=me&format=epub", []string{sketch, iracema, dom}},
		{"cataloged", "?cataloged=false", []string{pdf}},
		{"uncataloged excluded", "?cataloged=true&owner=me", []string{sketch, iracema, dom}},
		{"combined", "?author_id=" + authors["Machado de Assis"] + "&language=pt-BR&status=none&shelf_id=" + shelf.Id, []string{memorias}},
		{"nothing passes", "?language=en&status=read", nil},
		{"these documents", "?id=" + dom + "&id=" + sketch + "&id=" + memorias, []string{memorias, sketch, dom}},
		{"these documents on a shelf", "?id=" + dom + "&id=" + sketch + "&shelf_id=" + shelf.Id, []string{dom}},
		{"not by an author", "?not_author_id=" + authors["Machado de Assis"], []string{pdf, sketch, iracema}},
		{"by neither author", "?not_author_id=" + authors["Ada Lovelace"] + "&not_author_id=" + authors["José de Alencar"], []string{memorias, pdf, dom}},
		{"not in a language", "?not_language=pt-BR", []string{pdf, sketch, iracema}},
		{"in neither language", "?not_language=en&not_language=pt", []string{memorias, pdf, dom}},
		{"not with a status", "?not_status=read", []string{memorias, pdf, sketch, iracema}},
		{"not without a status", "?not_status=none", []string{iracema, dom}},
		{"not on a shelf", "?not_shelf_id=" + shelf.Id, []string{pdf, sketch, iracema}},
		{"on neither shelf", "?not_shelf_id=" + shelf.Id + "&not_shelf_id=" + other.Id, []string{pdf, iracema}},
		{"not in a format", "?not_format=pdf", []string{memorias, sketch, iracema, dom}},
		{"included and excluded together", "?author_id=" + authors["Machado de Assis"] + "&not_shelf_id=" + shelf.Id, nil},
		{"one author but not another's language", "?language=pt-BR&not_author_id=" + authors["Machado de Assis"], nil},
		{"own, not read", "?owner=me&not_status=read&not_format=pdf", []string{sketch, iracema}},
		{"neither readable without sight nor free of hazards", "?not_reading=without_sight&not_hazards=none", []string{memorias, pdf, sketch, iracema, dom}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectDocuments(t, api, machado, tt.query, tt.want)
		})
	}

	expectStatus(t, api.Get("/documents?author_id=machado", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents?status=finished", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents?min_rating=11", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents?not_author_id=machado", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents?not_status=finished", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents?not_hazards=some", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents?id="+strings.Repeat(dom+"&id=", 100)+dom, machado), http.StatusUnprocessableEntity)
}

func expectDocuments(t *testing.T, api humatest.TestAPI, user, query string, want []string) {
	t.Helper()
	listed := decode[page[documentBody]](t, api.Get("/documents"+query, user))
	var got []string
	for _, doc := range listed.Items {
		got = append(got, doc.Id)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || listed.TotalCount != len(want) {
		t.Errorf("documents%s = %v (total %d), want %v", query, got, listed.TotalCount, want)
	}
}

func TestAFileIsFoundByItsDigest(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	book := bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt-BR")
	dom := uploadEPUB(t, api, machado, book).Id
	uploadEPUB(t, api, machado, bookEPUB(t, "Iracema", "José de Alencar", "pt"))

	type page struct{ Items []idBody }
	url := fmt.Sprintf("/documents?sha256=%x", sha256.Sum256(book))
	if found := decode[page](t, api.Get(url, machado)).Items; len(found) != 1 || found[0].Id != dom {
		t.Errorf("documents of the file = %v, want only %s", found, dom)
	}
	if found := decode[page](t, api.Get(url, capitu)).Items; len(found) != 0 {
		t.Errorf("another user finds %v, want nothing of a private document", found)
	}
	expectStatus(t, api.Get("/documents?sha256=Dom", machado), http.StatusUnprocessableEntity)
}
