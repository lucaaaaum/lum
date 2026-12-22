package wikimedia

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"lum/internal/domain/catalog"
)

// answer is what the fake projects say to a request: its body, and the
// Content-Type it comes with (JSON when empty).
type answer struct {
	body        string
	contentType string
	status      int
}

// serve answers each request by the host part of its path and its query's
// action, so one server plays every project.
func serve(t *testing.T, answers func(r *http.Request) (answer, bool)) (*Source, *[]*http.Request, *httptest.Server) {
	t.Helper()
	var requests []*http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r)
		found, ok := answers(r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		if found.contentType == "" {
			found.contentType = "application/json"
		}
		w.Header().Set("Content-Type", found.contentType)
		if found.status != 0 {
			w.WriteHeader(found.status)
		}
		w.Write([]byte(found.body))
	}))
	t.Cleanup(server.Close)
	endpoints := Endpoints{
		Wikidata:  server.URL + "/wikidata",
		Commons:   server.URL + "/commons",
		Wikipedia: server.URL + "/{lang}.wikipedia",
		Wikiquote: server.URL + "/{lang}.wikiquote",
	}
	return New(endpoints, server.Client(), "lum/test"), &requests, server
}

func year(y int) *int { return &y }

const machado = `{"entities": {"Q311145": {
	"id": "Q311145",
	"claims": {
		"P31": [{"rank": "normal", "mainsnak": {"datavalue": {"value": {"id": "Q5"}}}}],
		"P106": [{"rank": "normal", "mainsnak": {"datavalue": {"value": {"id": "Q6625963"}}}}],
		"P569": [{"rank": "normal", "mainsnak": {"datavalue": {"value": {"time": "+1839-06-21T00:00:00Z"}}}}],
		"P570": [{"rank": "normal", "mainsnak": {"datavalue": {"value": {"time": "+1908-09-29T00:00:00Z"}}}}],
		"P18": [{"rank": "normal", "mainsnak": {"datavalue": {"value": "Machado de Assis.jpg"}}}],
		"P214": [{"rank": "normal", "mainsnak": {"datavalue": {"value": "29544183"}}}],
		"P213": [{"rank": "normal", "mainsnak": {"datavalue": {"value": "0000 0001 2138 1376"}}}]
	},
	"sitelinks": {
		"ptwiki": {"title": "Machado de Assis", "url": "https://pt.wikipedia.org/wiki/Machado_de_Assis"},
		"enwiki": {"title": "Machado de Assis", "url": "https://en.wikipedia.org/wiki/Machado_de_Assis"},
		"ptwikiquote": {"title": "Machado de Assis", "url": "https://pt.wikiquote.org/wiki/Machado_de_Assis"}
	}
}}}`

const quotes = `{"parse": {"wikitext": "{{Wikipedia}}\n'''Machado de Assis''' foi um escritor.\n== Citações ==\n* {{Citação|x}}\n* Não tive filhos, não transmiti a nenhuma criatura o legado da nossa miséria.<ref>Memórias</ref>\n** ''[[Memórias Póstumas de Brás Cubas]]''\n== Sobre ==\n* Outra coisa dita por alguém."}}`

func machadoAnswers(server **httptest.Server) func(r *http.Request) (answer, bool) {
	return func(r *http.Request) (answer, bool) {
		q := r.URL.Query()
		switch {
		case r.URL.Path == "/wikidata/w/api.php" && q.Get("action") == "wbsearchentities":
			return answer{body: `{"search": [{"id": "Q1"}, {"id": "Q311145"}]}`}, true
		case r.URL.Path == "/wikidata/w/api.php" && q.Get("action") == "wbgetentities":
			return answer{body: strings.Replace(machado, `"entities": {`, `"entities": {"Q1": {"id": "Q1", "claims": {"P31": [{"rank": "normal", "mainsnak": {"datavalue": {"value": {"id": "Q5"}}}}]}},`, 1)}, true
		case r.URL.Path == "/commons/w/api.php":
			return answer{body: `{"query": {"pages": [{"imageinfo": [{
				"thumburl": "` + (*server).URL + `/upload/thumb.jpg",
				"thumbwidth": 480, "thumbheight": 600,
				"descriptionurl": "https://commons.wikimedia.org/wiki/File:Machado_de_Assis.jpg",
				"extmetadata": {
					"Artist": {"value": "<a href=\"x\">Marc Ferrez</a> &amp; ateliê"},
					"LicenseShortName": {"value": "Public domain"},
					"LicenseUrl": {"value": ""}
				}
			}]}]}}`}, true
		case r.URL.Path == "/upload/thumb.jpg":
			return answer{body: "jpeg bytes", contentType: "image/jpeg"}, true
		case r.URL.Path == "/pt.wikipedia/w/api.php":
			return answer{body: `{"query": {"pages": [{"extract": " Joaquim Maria Machado de Assis foi um escritor brasileiro. "}]}}`}, true
		case r.URL.Path == "/en.wikipedia/w/api.php":
			return answer{body: `{"query": {"pages": [{"missing": true}]}}`}, true
		case r.URL.Path == "/pt.wikiquote/w/api.php":
			return answer{body: quotes}, true
		}
		return answer{}, false
	}
}

func TestProfile(t *testing.T) {
	var server *httptest.Server
	source, requests, server := serve(t, machadoAnswers(&server))

	got, err := source.Profile(t.Context(), catalog.AgentQuery{
		Name:      "Machado de Assis",
		SortName:  "Assis, Machado de",
		BeginYear: year(1839),
		EndYear:   year(1908),
		Languages: []string{"pt-BR", "en"},
	})
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}

	want := &catalog.AgentProfile{
		Identifiers: []catalog.AgentIdentifier{
			{Scheme: catalog.AgentIdentifierWikidata, Value: "Q311145"},
			{Scheme: catalog.AgentIdentifierVIAF, Value: "29544183"},
			{Scheme: catalog.AgentIdentifierISNI, Value: "0000000121381376"},
		},
		Portrait: &catalog.Portrait{
			MediaType: "image/jpeg",
			Content:   []byte("jpeg bytes"),
			Width:     480,
			Height:    600,
			Credit: catalog.License{
				Creator:    "Marc Ferrez & ateliê",
				Name:       "Public domain",
				Source:     "https://commons.wikimedia.org/wiki/File:Machado_de_Assis.jpg",
				SourceName: "Wikimedia Commons",
			},
		},
		Texts: []catalog.ProfileText{
			{
				Kind:     catalog.ProfileTextBiography,
				Language: "pt",
				Text:     "Joaquim Maria Machado de Assis foi um escritor brasileiro.",
				Credit:   catalog.License{Creator: "Wikipedia", Name: textLicense, URL: textLicenseURL, Source: "https://pt.wikipedia.org/wiki/Machado_de_Assis", SourceName: "Wikipedia"},
			},
			{
				Kind:     catalog.ProfileTextQuote,
				Language: "pt",
				Text:     "Não tive filhos, não transmiti a nenhuma criatura o legado da nossa miséria.",
				Credit:   catalog.License{Creator: "Wikiquote", Name: textLicense, URL: textLicenseURL, Source: "https://pt.wikiquote.org/wiki/Machado_de_Assis", SourceName: "Wikiquote"},
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Profile:\n got %+v\nwant %+v", got, want)
	}
	for _, r := range *requests {
		if r.Header.Get("User-Agent") != "lum/test" {
			t.Errorf("%s sent User-Agent %q", r.URL, r.Header.Get("User-Agent"))
		}
	}
	search := (*requests)[0].URL.Query()
	if search.Get("search") != "Machado de Assis" || search.Get("language") != "pt" {
		t.Errorf("first search = %v, want the name in Portuguese", search)
	}
}

func TestProfileOfAKnownItemSkipsTheSearch(t *testing.T) {
	var server *httptest.Server
	source, requests, server := serve(t, machadoAnswers(&server))

	got, err := source.Profile(t.Context(), catalog.AgentQuery{
		Name:        "Machado",
		Identifiers: []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierWikidata, Value: "Q311145"}},
		Languages:   []string{"pt"},
	})
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if got.Identifiers[0].Value != "Q311145" {
		t.Errorf("Identifiers = %v, want the item named", got.Identifiers)
	}
	for _, r := range *requests {
		if r.URL.Query().Get("action") == "wbsearchentities" {
			t.Error("searched for an agent whose item the query names")
		}
	}

	unknown, _, _ := serve(t, func(r *http.Request) (answer, bool) {
		if r.URL.Query().Get("action") == "wbgetentities" {
			return answer{body: `{"entities": {"Q1": {"id": "-1", "missing": ""}}}`}, true
		}
		return answer{body: `{"search": []}`}, true
	})
	if _, err := unknown.Profile(t.Context(), catalog.AgentQuery{Name: "Ninguém", Identifiers: []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierWikidata, Value: "Q1"}}}); !errors.Is(err, catalog.ErrAgentNotFound) {
		t.Errorf("Profile of a missing item = %v, want a search, which found nothing", err)
	}
}

func TestProfileWithoutYearsNeedsAWriter(t *testing.T) {
	var server *httptest.Server
	source, _, server := serve(t, machadoAnswers(&server))

	got, err := source.Profile(t.Context(), catalog.AgentQuery{Name: "Machado de Assis", Languages: []string{"pt"}})
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if got.Identifiers[0].Value != "Q311145" {
		t.Errorf("Identifiers = %v, want the novelist rather than the first human found", got.Identifiers)
	}
}

func TestProfileNotFound(t *testing.T) {
	var server *httptest.Server
	tests := []struct {
		name  string
		query catalog.AgentQuery
	}{
		{"years that do not match", catalog.AgentQuery{Name: "Machado de Assis", BeginYear: year(1950)}},
		{"a death the source does not know", catalog.AgentQuery{Name: "Machado de Assis", BeginYear: year(1839), EndYear: year(1700)}},
	}
	source, _, server := serve(t, machadoAnswers(&server))
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := source.Profile(t.Context(), test.query); !errors.Is(err, catalog.ErrAgentNotFound) {
				t.Errorf("Profile = %v, want ErrAgentNotFound", err)
			}
		})
	}

	empty, _, _ := serve(t, func(r *http.Request) (answer, bool) {
		return answer{body: `{"search": []}`}, true
	})
	if _, err := empty.Profile(t.Context(), catalog.AgentQuery{Name: "Ninguém"}); !errors.Is(err, catalog.ErrAgentNotFound) {
		t.Errorf("Profile of an unknown name = %v, want ErrAgentNotFound", err)
	}
}

func TestProfileWithoutPortraitOrTexts(t *testing.T) {
	source, _, _ := serve(t, func(r *http.Request) (answer, bool) {
		switch r.URL.Query().Get("action") {
		case "wbsearchentities":
			return answer{body: `{"search": [{"id": "Q7"}]}`}, true
		case "wbgetentities":
			return answer{body: `{"entities": {"Q7": {"id": "Q7", "claims": {
				"P31": [{"rank": "normal", "mainsnak": {"datavalue": {"value": {"id": "Q5"}}}}],
				"P569": [{"rank": "deprecated", "mainsnak": {"datavalue": {"value": {"time": "+1900-01-01T00:00:00Z"}}}},
				         {"rank": "normal", "mainsnak": {"datavalue": {"value": {"time": "-0350-00-00T00:00:00Z"}}}}],
				"P18": [{"rank": "normal", "mainsnak": {"datavalue": {"value": "Missing.jpg"}}}]
			}}}}`}, true
		case "query":
			return answer{body: `{"query": {"pages": [{"missing": true}]}}`}, true
		}
		return answer{}, false
	})

	got, err := source.Profile(t.Context(), catalog.AgentQuery{Name: "Aristóteles", BeginYear: year(-350)})
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if len(got.Identifiers) != 1 || got.Identifiers[0].Value != "Q7" || got.Portrait != nil || len(got.Texts) != 0 {
		t.Errorf("Profile = %+v, want the item alone", got)
	}
}

func TestPortraitIsKeptOnlyWhenRaster(t *testing.T) {
	tests := []struct {
		name  string
		image answer
	}{
		{"an SVG", answer{body: "<svg/>", contentType: "image/svg+xml"}},
		{"a missing file", answer{body: "", status: http.StatusNotFound}},
		{"a file too large", answer{body: string(bytes.Repeat([]byte("x"), maxPortraitBytes+1)), contentType: "image/png"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var server *httptest.Server
			source, _, server := serve(t, func(r *http.Request) (answer, bool) {
				if r.URL.Path == "/upload/thumb" {
					return test.image, true
				}
				return answer{body: `{"query": {"pages": [{"imageinfo": [{"thumburl": "` + server.URL + `/upload/thumb"}]}]}}`}, true
			})
			portrait, err := source.portrait(t.Context(), "Portrait.svg")
			if err != nil || portrait != nil {
				t.Errorf("portrait = %v, %v; want none", portrait, err)
			}
		})
	}

	source, _, _ := serve(t, func(r *http.Request) (answer, bool) {
		return answer{body: `{"query": {"pages": [{"imageinfo": [{"thumburl": "file:///etc/passwd"}]}]}}`}, true
	})
	if portrait, err := source.portrait(t.Context(), "Elsewhere.jpg"); err != nil || portrait != nil {
		t.Errorf("portrait from a file address = %v, %v; want none", portrait, err)
	}
}

func TestErrorsReachTheCaller(t *testing.T) {
	source, _, _ := serve(t, func(r *http.Request) (answer, bool) {
		return answer{body: "busy", status: http.StatusTooManyRequests}, true
	})
	if _, err := source.Profile(t.Context(), catalog.AgentQuery{Name: "Machado de Assis"}); err == nil || errors.Is(err, catalog.ErrAgentNotFound) {
		t.Errorf("Profile while rate-limited = %v, want an error River retries", err)
	}

	broken, _, _ := serve(t, func(r *http.Request) (answer, bool) {
		return answer{body: "{"}, true
	})
	if _, err := broken.Profile(t.Context(), catalog.AgentQuery{Name: "Machado de Assis"}); err == nil {
		t.Error("Profile of a broken answer succeeded")
	}
}

func TestWikiLanguages(t *testing.T) {
	tests := []struct {
		tags []string
		want []string
	}{
		{[]string{"pt-BR", "pt", "en-US"}, []string{"pt", "en"}},
		{nil, []string{"en"}},
	}
	for _, test := range tests {
		if got := wikiLanguages(test.tags); !reflect.DeepEqual(got, test.want) {
			t.Errorf("wikiLanguages(%v) = %v, want %v", test.tags, got, test.want)
		}
	}
}

func TestFirstQuote(t *testing.T) {
	tests := []struct {
		name     string
		wikitext string
		want     string
	}{
		{"links and emphasis", "* A [[vida|existência]] é '''breve''' e a [[arte]] [https://x.org longa]. [https://y.org]", "A existência é breve e a arte longa."},
		{"nested templates", "* {{a|{{b}}}}Só o que fica é o que se escreveu.", "Só o que fica é o que se escreveu."},
		{"only skipped sections", "== Quotes about ==\n* Something said about someone.", ""},
		{"too short", "* Sim.", ""},
		{"sources only", "** ''A book'', 1900", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := firstQuote(test.wikitext); got != test.want {
				t.Errorf("firstQuote = %q, want %q", got, test.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		text  string
		limit int
		want  string
	}{
		{"Curto.", 10, "Curto."},
		{"Uma frase. Outra frase longa", 15, "Uma frase."},
		{"semponto semponto", 8, "semponto…"},
	}
	for _, test := range tests {
		if got := truncate(test.text, test.limit); got != test.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", test.text, test.limit, got, test.want)
		}
	}
}

func TestDefaultEndpoints(t *testing.T) {
	endpoints := DefaultEndpoints()
	if wiki(endpoints.Wikipedia, "pt") != "https://pt.wikipedia.org" || wiki(endpoints.Wikiquote, "en") != "https://en.wikiquote.org" {
		t.Errorf("DefaultEndpoints = %+v", endpoints)
	}
}
