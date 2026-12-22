package openlibrary

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"lum/internal/domain/catalog"
)

var machadoRecord = `{
	"key": "/authors/OL1A",
	"name": "Joaquim Maria Machado de Assis",
	"alternate_names": ["Machado de Assis"],
	"remote_ids": {"wikidata": "Q311145", "viaf": "29544183", "isni": "0000 0001 2138 1376", "goodreads": "x"}
}`

var machadoIdentifiers = []catalog.AgentIdentifier{
	{Scheme: catalog.AgentIdentifierOpenLibrary, Value: "OL1A"},
	{Scheme: catalog.AgentIdentifierWikidata, Value: "Q311145"},
	{Scheme: catalog.AgentIdentifierVIAF, Value: "29544183"},
	{Scheme: catalog.AgentIdentifierISNI, Value: "0000000121381376"},
}

func TestProfileThroughAnEdition(t *testing.T) {
	source, requests := serve(t, map[string]string{
		"/isbn/9780000000002.json": `{"works": [{"key": "/works/OL1W"}]}`,
		"/works/OL1W.json":         `{"authors": [{"author": {"key": "/authors/OL9A"}}, {"author": {"key": "/authors/OL1A"}}]}`,
		"/authors/OL9A.json":       `{"key": "/authors/OL9A", "name": "Ilustrador"}`,
		"/authors/OL1A.json":       machadoRecord,
	})

	got, err := source.Profile(t.Context(), catalog.AgentQuery{Name: "Machado de Assis", ISBNs: []string{"9780000000001", "9780000000002"}})
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if !reflect.DeepEqual(got, &catalog.AgentProfile{Identifiers: machadoIdentifiers}) {
		t.Errorf("Profile = %+v, want the identifiers of the edition's author named so", got)
	}
	for _, r := range *requests {
		if r.URL.Path == "/search/authors.json" {
			t.Error("searched the name although an edition named the author")
		}
	}
}

func TestProfileOfAKnownAuthor(t *testing.T) {
	source, _ := serve(t, map[string]string{"/authors/OL1A.json": machadoRecord})
	got, err := source.Profile(t.Context(), catalog.AgentQuery{
		Name:        "Machado",
		Identifiers: []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierOpenLibrary, Value: "OL1A"}},
	})
	if err != nil || len(got.Identifiers) != 4 {
		t.Errorf("Profile = %+v, %v; want the record named", got, err)
	}
}

func TestProfileBySearch(t *testing.T) {
	source, _ := serve(t, map[string]string{
		"/search/authors.json": `{"docs": [
			{"key": "OL5A", "birth_date": "1950"},
			{"key": "OL1A", "birth_date": "21 June 1839", "death_date": "1908"}
		]}`,
		"/authors/OL1A.json": machadoRecord,
	})
	got, err := source.Profile(t.Context(), catalog.AgentQuery{Name: "Machado de Assis", BeginYear: pointerTo(1839), EndYear: pointerTo(1908)})
	if err != nil || got.Identifiers[0].Value != "OL1A" {
		t.Errorf("Profile = %+v, %v; want the author whose years match", got, err)
	}
}

func TestProfileNotFound(t *testing.T) {
	source, _ := serve(t, map[string]string{
		"/isbn/9780000000002.json": `{"authors": [{"key": "/authors/OL9A"}]}`,
		"/authors/OL9A.json":       `{"key": "/authors/OL9A", "name": "Outra Pessoa"}`,
		"/search/authors.json":     `{"docs": [{"key": "/authors/OL5A", "birth_date": "1950"}]}`,
	})
	tests := []struct {
		name  string
		query catalog.AgentQuery
	}{
		{"no year to tell homonyms apart", catalog.AgentQuery{Name: "Machado de Assis", ISBNs: []string{"9780000000002"}}},
		{"years that do not match", catalog.AgentQuery{Name: "Machado de Assis", BeginYear: pointerTo(1839)}},
		{"an unknown record", catalog.AgentQuery{Name: "Machado de Assis", Identifiers: []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierOpenLibrary, Value: "OL404A"}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := source.Profile(t.Context(), test.query); !errors.Is(err, catalog.ErrAgentNotFound) {
				t.Errorf("Profile = %v, want ErrAgentNotFound", err)
			}
		})
	}
}

func TestProfileFailures(t *testing.T) {
	failing := func(path string) *Source {
		source, _ := serveFunc(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == path {
				http.Error(w, "busy", http.StatusServiceUnavailable)
				return
			}
			switch r.URL.Path {
			case "/isbn/9780000000002.json":
				w.Write([]byte(`{"authors": [{"key": "/authors/OL1A"}]}`))
			case "/authors/OL1A.json":
				w.Write([]byte(machadoRecord))
			case "/search/authors.json":
				w.Write([]byte(`{"docs": [{"key": "/authors/OL1A", "birth_date": "1839"}]}`))
			default:
				http.NotFound(w, r)
			}
		})
		return source
	}
	for _, path := range []string{"/isbn/9780000000002.json", "/authors/OL1A.json", "/search/authors.json"} {
		query := catalog.AgentQuery{Name: "Machado de Assis", BeginYear: pointerTo(1839)}
		if path != "/search/authors.json" {
			query.ISBNs = []string{"9780000000002"}
		}
		if _, err := failing(path).Profile(t.Context(), query); err == nil || errors.Is(err, catalog.ErrAgentNotFound) {
			t.Errorf("Profile while %s fails = %v, want an error River retries", path, err)
		}
	}
}

func serveFunc(t *testing.T, handler http.HandlerFunc) (*Source, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return New(server.URL, server.Client(), "lum/test"), server
}

func pointerTo(y int) *int { return &y }
