package openlibrary

import (
	"errors"
	"reflect"
	"testing"

	"lum/internal/domain/documents"
)

var records = map[string]string{
	"/search.json": `{"num_found": 62, "docs": [
		{"key": "/works/OL1W", "title": "Dom Casmurro", "author_name": ["Machado de Assis"], "first_publish_year": 1899, "edition_count": 116},
		{"key": "/works/OL2W", "title": "Untold"}
	]}`,
	"/works/OL1W.json":   `{"title": "Dom Casmurro", "description": "A story about Capitu.", "first_publish_date": "1899", "authors": [{"author": {"key": "/authors/OL1A"}}]}`,
	"/authors/OL1A.json": `{"name": "Machado de Assis"}`,
	"/books/OL1M.json":   `{"key": "/books/OL1M", "title": "Dom Casmurro", "publishers": ["Garnier"], "publish_date": "1900", "languages": [{"key": "/languages/por"}], "isbn_10": ["0000000000"], "works": [{"key": "/works/OL1W"}]}`,
	"/works/OL1W/editions.json": `{"size": 116, "entries": [
		{"key": "/books/OL1M", "title": "Dom Casmurro", "publishers": ["Garnier"], "publish_date": "1900", "languages": [{"key": "/languages/por"}], "isbn_13": ["9780000000002"]}
	]}`,
	"/isbn/9780000000002.json": `{"key": "/books/OL1M", "title": "Dom Casmurro", "works": [{"key": "/works/OL1W"}]}`,
}

func TestSearchFindsWorksByTheirWords(t *testing.T) {
	source, requests := serve(t, records)
	found, err := source.Search(t.Context(), "dom casmurro machado", 20, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := documents.Candidate{
		Id: "OL1W", Kind: documents.CandidateWork, Title: "Dom Casmurro", Authors: []string{"Machado de Assis"},
		Date: "1899", EditionCount: 116, Url: source.baseURL + "/works/OL1W",
	}
	if found.Total != 62 || len(found.Items) != 2 || !reflect.DeepEqual(found.Items[0], want) {
		t.Errorf("found %+v, want %+v among 62", found, want)
	}
	if query := (*requests)[0].URL.Query(); query.Get("q") != "dom casmurro machado" || query.Get("offset") != "20" || query.Get("limit") != "10" {
		t.Errorf("asked %v", query)
	}
}

func TestSearchTakesATitleTooShortForTheGeneralSearch(t *testing.T) {
	source, requests := serve(t, records)
	if _, err := source.Search(t.Context(), "It", 0, 10); err != nil {
		t.Fatal(err)
	}
	if query := (*requests)[0].URL.Query(); query.Get("title") != "It" || query.Has("q") {
		t.Errorf("asked %v, want the title", query)
	}
}

func TestSearchByWhatNamesOneRecord(t *testing.T) {
	tests := []struct {
		text string
		id   string
		kind documents.CandidateKind
	}{
		{"978-0-00-000000-2", "OL1M", documents.CandidateEdition},
		{"OL1M", "OL1M", documents.CandidateEdition},
		{"https://openlibrary.org/books/OL1M/Dom_Casmurro?edition=x", "OL1M", documents.CandidateEdition},
		{"openlibrary.org/works/OL1W", "OL1W", documents.CandidateWork},
	}
	for _, tt := range tests {
		source, _ := serve(t, records)
		found, err := source.Search(t.Context(), tt.text, 0, 10)
		if err != nil {
			t.Fatalf("Search(%q): %v", tt.text, err)
		}
		if found.Total != 1 || len(found.Items) != 1 || found.Items[0].Id != tt.id || found.Items[0].Kind != tt.kind || !reflect.DeepEqual(found.Items[0].Authors, []string{"Machado de Assis"}) {
			t.Errorf("Search(%q) = %+v, want %s alone", tt.text, found, tt.id)
		}
		if next, err := source.Search(t.Context(), tt.text, 10, 10); err != nil || next.Total != 1 || len(next.Items) != 0 {
			t.Errorf("the page after it = %+v, %v; want it empty", next, err)
		}
	}
}

func TestSearchFindsNothing(t *testing.T) {
	source, _ := serve(t, nil)
	for _, text := range []string{"9780000000002", "OL404M", "OL404W"} {
		if found, err := source.Search(t.Context(), text, 0, 10); err != nil || found.Total != 0 {
			t.Errorf("Search(%q) = %+v, %v; want nothing", text, found, err)
		}
	}
}

func TestEditionsOfAWork(t *testing.T) {
	source, _ := serve(t, records)
	found, err := source.Editions(t.Context(), "OL1W", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := documents.Candidate{
		Id: "OL1M", Kind: documents.CandidateEdition, Title: "Dom Casmurro", Date: "1900", Publisher: "Garnier",
		Languages: []string{"pt"}, ISBN: "9780000000002", Url: source.baseURL + "/books/OL1M",
	}
	if found.Total != 116 || len(found.Items) != 1 || !reflect.DeepEqual(found.Items[0], want) {
		t.Errorf("editions = %+v, want %+v among 116", found, want)
	}
}

func TestFetch(t *testing.T) {
	source, _ := serve(t, records)
	edition, err := source.Fetch(t.Context(), "OL1M")
	if err != nil || edition.Publisher != "Garnier" || edition.WorkDescription != "A story about Capitu." || edition.Contributors[0].Name != "Machado de Assis" {
		t.Errorf("Fetch(edition) = %+v, %v", edition, err)
	}
	work, err := source.Fetch(t.Context(), "OL1W")
	if err != nil || work.GetTitle() != "Dom Casmurro" || work.OriginDate != "1899" || len(work.Identifiers) != 0 || work.Contributors[0].Name != "Machado de Assis" {
		t.Errorf("Fetch(work) = %+v, %v", work, err)
	}
}

func TestAnIdThatIsNoneIsNeverAsked(t *testing.T) {
	source, requests := serve(t, records)
	for _, id := range []string{"", "../authors/OL1A", "OL1A", "openlibrary.org/books/OL1M", "OL1M?x"} {
		if _, err := source.Fetch(t.Context(), id); !errors.Is(err, documents.ErrNotFound) {
			t.Errorf("Fetch(%q) = %v, want ErrNotFound", id, err)
		}
		if _, err := source.Editions(t.Context(), id, 0, 10); !errors.Is(err, documents.ErrNotFound) {
			t.Errorf("Editions(%q) = %v, want ErrNotFound", id, err)
		}
	}
	if len(*requests) != 0 {
		t.Errorf("asked %d times, want none", len(*requests))
	}
}
