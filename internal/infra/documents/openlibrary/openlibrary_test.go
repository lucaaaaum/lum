package openlibrary

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"lum/internal/domain/documents"
)

func serve(t *testing.T, responses map[string]string) (*Source, *[]*http.Request) {
	t.Helper()
	var requests []*http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
		body, ok := responses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return New(server.URL, server.Client(), "lum/test"), &requests
}

var aut = []documents.Role{{Value: "aut", Scheme: documents.RelatorScheme}}

func TestLookupByISBN(t *testing.T) {
	source, requests := serve(t, map[string]string{
		"/isbn/9780000000002.json": `{
			"key": "/books/OL1M",
			"title": "Dom Casmurro",
			"subtitle": "Romance",
			"publishers": ["Garnier", "Other"],
			"publish_date": "March 1, 2019",
			"languages": [{"key": "/languages/por"}],
			"isbn_13": ["9780000000002"],
			"works": [{"key": "/works/OL1W"}],
			"description": {"type": "/type/text", "value": "This edition."}
		}`,
		"/works/OL1W.json": `{
			"description": "A story about Capitu.",
			"first_publish_date": "1899",
			"authors": [{"author": {"key": "/authors/OL1A"}}]
		}`,
		"/authors/OL1A.json": `{"name": "Machado de Assis"}`,
	})

	got, err := source.Lookup(t.Context(), documents.MetadataQuery{ISBN: "9780000000002", Title: "ignored"})
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}

	want := &documents.Metadata{
		Titles:       []string{"Dom Casmurro"},
		Subtitle:     "Romance",
		Contributors: []documents.Contributor{{Name: "Machado de Assis", Roles: aut, Creator: true}},
		Languages:    []string{"por"},
		Publisher:    "Garnier",
		Date:         "2019-03-01",
		Identifiers: []documents.Identifier{
			{Scheme: "isbn", Value: "9780000000002"},
			{Scheme: "open_library", Value: "OL1M"},
		},
		Description:     "This edition.",
		OriginDate:      "1899",
		WorkDescription: "A story about Capitu.",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if ua := (*requests)[0].Header.Get("User-Agent"); ua != "lum/test" {
		t.Errorf("User-Agent = %q", ua)
	}
}

func TestLookupByTitleReturnsOnlyWorkData(t *testing.T) {
	source, requests := serve(t, map[string]string{
		"/search.json":     `{"docs": [{"key": "/works/OL1W", "author_name": ["Machado de Assis"], "first_publish_year": 1899}]}`,
		"/works/OL1W.json": `{"description": "A story about Capitu."}`,
	})

	got, err := source.Lookup(t.Context(), documents.MetadataQuery{Title: "Dom Casmurro", Author: "Machado de Assis"})
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}

	want := &documents.Metadata{
		Contributors:    []documents.Contributor{{Name: "Machado de Assis", Roles: aut, Creator: true}},
		OriginDate:      "1899",
		WorkDescription: "A story about Capitu.",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	query := (*requests)[0].URL.Query()
	if query.Get("title") != "Dom Casmurro" || query.Get("author") != "Machado de Assis" {
		t.Errorf("search query = %v", query)
	}
}

func TestLookupReportsWhatOpenLibraryDoesNotKnow(t *testing.T) {
	source, _ := serve(t, map[string]string{"/search.json": `{"docs": []}`})
	for _, query := range []documents.MetadataQuery{
		{ISBN: "9780000000002"},
		{Title: "Nothing"},
		{},
	} {
		if _, err := source.Lookup(t.Context(), query); !errors.Is(err, documents.ErrNotFound) {
			t.Errorf("Lookup(%+v) error = %v, want ErrNotFound", query, err)
		}
	}
}

func TestLookupFailsOnServerErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "busy", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	_, err := New(server.URL, server.Client(), "lum/test").Lookup(t.Context(), documents.MetadataQuery{ISBN: "9780000000002"})
	if err == nil || errors.Is(err, documents.ErrNotFound) {
		t.Errorf("error = %v, want a retryable error", err)
	}
}

func TestEDTFDate(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"1899", "1899"},
		{"2019-03-01", "2019-03-01"},
		{"March 1, 2019", "2019-03-01"},
		{"Mar 1, 2019", "2019-03-01"},
		{"1 March 2019", "2019-03-01"},
		{"March 2019", "2019-03"},
		{"c1899", "1899"},
		{"[1899?]", "1899"},
		{"", ""},
		{"someday", ""},
	}
	for _, tt := range tests {
		if got := edtfDate(tt.in); got != tt.want {
			t.Errorf("edtfDate(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
