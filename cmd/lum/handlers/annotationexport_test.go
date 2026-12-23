package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
)

var exportedAt = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func chapteredEPUB(t *testing.T) []byte {
	t.Helper()
	return readableEPUB(t, map[string]string{
		"content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">urn:isbn:9780000000002</dc:identifier>
    <dc:title>Dom Casmurro</dc:title>
    <dc:creator>Machado de Assis</dc:creator>
    <dc:language>pt-BR</dc:language>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>
    <item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="c1"/><itemref idref="c2"/></spine>
</package>`,
		"nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol>
<li><a href="c1.xhtml">I. Do título</a></li><li><a href="c2.xhtml">II. Do livro</a></li></ol></nav></body></html>`,
		"c1.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Uma noite destas.</p></body></html>`,
		"c2.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Agora que expliquei o título.</p></body></html>`,
	})
}

func exported(t *testing.T, api humatest.TestAPI, user, query string) (string, http.Header) {
	t.Helper()
	response := api.Get("/users/me/annotations/export"+query, user)
	expectStatus(t, response, http.StatusOK)
	return response.Body.String(), response.Result().Header
}

func TestTheUserExportsTheirAnnotationsAsMarkdown(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	casmurro := uploadEPUB(t, api, machado, chapteredEPUB(t)).Id
	expectStatus(t, api.Patch("/documents/"+casmurro, machado, map[string]any{"visibility": "public"}), http.StatusOK)
	notes := upload(t, api, machado, nil).Id
	phrases := createCollection(t, api, machado, "Frases [boas]", "#FFC800")

	annotate(t, api, casmurro, machado, highlight("c1", 0.1, map[string]any{"body": "Os *olhos* dela.", "collection_ids": []string{phrases.Id}}))
	named := bookmark("c2", 0.75)
	named["body"] = "Voltar aqui"
	annotate(t, api, casmurro, machado, named)
	annotate(t, api, notes, machado, highlight("1", 0.5, nil))
	annotate(t, api, casmurro, capitu, highlight("c1", 0.2, map[string]any{"body": "de Capitu", "visibility": "public"}))

	all, header := exported(t, api, machado, "")
	if got := header.Get("Content-Type"); !strings.HasPrefix(got, "text/markdown") {
		t.Errorf("Content-Type = %q, want Markdown", got)
	}
	if got := header.Get("Content-Disposition"); got != `attachment; filename="lum.md"` {
		t.Errorf("Content-Disposition = %q", got)
	}
	for _, want := range []string{
		"# Dom Casmurro\n\nMachado de Assis\n",
		"\n## I. Do título\n\n> olhos de cigana oblíqua e dissimulada\n\nOs *olhos* dela.\n\n*Frases \\[boas\\] · 10% · ",
		"\n## II. Do livro\n\n**Voltar aqui**\n\n*75% · ",
		"\n> olhos de cigana oblíqua e dissimulada\n\n*50% · ",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("export lacks %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "de Capitu") {
		t.Errorf("export holds another user's annotation:\n%s", all)
	}

	one, header := exported(t, api, machado, "?format=markdown&document_id="+casmurro)
	if got := header.Get("Content-Disposition"); got != `attachment; filename="Dom Casmurro.md"` {
		t.Errorf("Content-Disposition = %q, want the book's title", got)
	}
	if strings.Count(one, "\n# ") != 0 || !strings.HasPrefix(one, "# Dom Casmurro\n") || strings.Contains(one, "50%") {
		t.Errorf("export = %q, want Dom Casmurro alone", one)
	}

	hidden := uploadEPUB(t, api, capitu, bookEPUB(t, "Ilíada", "Homero", "pt")).Id
	expectStatus(t, api.Get("/users/me/annotations/export?document_id="+hidden, machado), http.StatusNotFound)
	expectStatus(t, api.Get("/users/me/annotations/export?format=pdf", machado), http.StatusUnprocessableEntity)
}

type exportedCollection struct {
	Context   string `json:"@context"`
	Type      string
	Total     int
	Generated string
	Generator struct{ Type, Name, Homepage string }
	First     struct {
		Type  string
		Items []exportedAnnotation
	}
}

type exportedAnnotation struct {
	Id         string
	Type       string
	Motivation string
	Creator    struct{ Type, Name, Nickname string }
	Body       []struct{ Type, Purpose, Format, Value string }
	Stylesheet *struct{ Type, Value string }
	Target     struct {
		Type       string
		StyleClass string
		Source     struct{ Id, Type, Format, Label string }
		Selector   []struct{ Type, ConformsTo, Value, Exact, Prefix, Suffix string }
	}
}

func TestTheUserExportsTheirAnnotationsAsWebAnnotations(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	casmurro := uploadEPUB(t, api, machado, chapteredEPUB(t)).Id
	notes := uploadFile(t, api, machado, "memorias.pdf", pdfOf(
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 612 792] >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
	)).Id
	removed := uploadEPUB(t, api, machado, bookEPUB(t, "Iracema", "José de Alencar", "pt")).Id
	phrases := createCollection(t, api, machado, "Frases", "#ffc800")

	marked := annotate(t, api, casmurro, machado, highlight("c1", 0.1, map[string]any{"body": "Os *olhos* dela.", "collection_ids": []string{phrases.Id}}))
	named := bookmark("c2", 0.75)
	named["body"] = "Voltar aqui"
	named["target"].(map[string]any)["cfi"] = "/4/2/1:0"
	annotate(t, api, casmurro, machado, named)
	annotate(t, api, notes, machado, highlight("1", 0.5, nil))
	annotate(t, api, removed, machado, highlight("c1", 0.3, nil))
	expectStatus(t, api.Delete("/documents/"+removed, machado), http.StatusNoContent)

	body, header := exported(t, api, machado, "?format=json-ld")
	if got := header.Get("Content-Type"); got != `application/ld+json; profile="http://www.w3.org/ns/anno.jsonld"` {
		t.Errorf("Content-Type = %q", got)
	}
	if got := header.Get("Content-Disposition"); got != `attachment; filename="lum.jsonld"` {
		t.Errorf("Content-Disposition = %q", got)
	}
	var collection exportedCollection
	if err := json.Unmarshal([]byte(body), &collection); err != nil {
		t.Fatal(err)
	}
	if collection.Context != "http://www.w3.org/ns/anno.jsonld" || collection.Type != "AnnotationCollection" || collection.Total != 4 || collection.First.Type != "AnnotationPage" || len(collection.First.Items) != 4 {
		t.Fatalf("collection = %+v", collection)
	}
	if collection.Generated != "2026-12-23T12:00:00Z" || collection.Generator.Name != "lum test" || collection.Generator.Type != "Software" {
		t.Errorf("generator = %+v at %q", collection.Generator, collection.Generated)
	}

	byBook := map[string][]exportedAnnotation{}
	for _, item := range collection.First.Items {
		byBook[item.Target.Source.Label] = append(byBook[item.Target.Source.Label], item)
	}
	highlighted, bookmarked := byBook["Dom Casmurro · Machado de Assis"][0], byBook["Dom Casmurro · Machado de Assis"][1]
	if highlighted.Id != "urn:uuid:"+marked.Id || highlighted.Type != "Annotation" || highlighted.Motivation != "highlighting" || highlighted.Creator.Nickname != "machado" {
		t.Errorf("annotation = %+v", highlighted)
	}
	if source := highlighted.Target.Source; source.Id != "urn:uuid:"+casmurro || source.Format != "application/epub+zip" || source.Type != "Text" {
		t.Errorf("source = %+v", source)
	}
	if s := highlighted.Target.Selector; len(s) != 2 || s[0].Value != "epubcfi(/6/2!/4/2,/1:13,/1:41)" || s[0].ConformsTo != "http://www.idpf.org/epub/linking/cfi/epub-cfi.html" || s[1].Type != "TextQuoteSelector" || s[1].Exact != "olhos de cigana oblíqua e dissimulada" || s[1].Prefix != "tinha " {
		t.Errorf("selectors = %+v", s)
	}
	if b := highlighted.Body; len(b) != 2 || b[0].Purpose != "commenting" || b[0].Format != "text/markdown" || b[0].Value != "Os *olhos* dela." || b[1].Purpose != "tagging" || b[1].Value != "Frases" {
		t.Errorf("bodies = %+v", b)
	}
	if highlighted.Target.StyleClass != "lum-ffc800" || highlighted.Stylesheet == nil || highlighted.Stylesheet.Value != ".lum-ffc800 { background-color: #ffc800; }" {
		t.Errorf("style = %q, %+v", highlighted.Target.StyleClass, highlighted.Stylesheet)
	}
	if bookmarked.Motivation != "bookmarking" || len(bookmarked.Body) != 1 || bookmarked.Body[0].Purpose != "describing" || bookmarked.Target.Selector[0].Value != "epubcfi(/6/4!/4/2/1:0)" {
		t.Errorf("bookmark = %+v", bookmarked)
	}
	var page exportedAnnotation
	for label, items := range byBook {
		if strings.HasPrefix(label, "—") || strings.Contains(label, ".pdf") || items[0].Target.Source.Format == "application/pdf" {
			page = items[0]
		}
	}
	if s := page.Target.Selector; len(s) != 2 || s[0].ConformsTo != "http://tools.ietf.org/rfc/rfc3778" || s[0].Value != "page=1" {
		t.Errorf("PDF selectors = %+v", s)
	}
	if left := byBook["Iracema · José de Alencar"]; len(left) != 1 || left[0].Target.Source.Format != "" || len(left[0].Target.Selector) != 1 {
		t.Errorf("removed book's annotations = %+v, want them with their quote alone", left)
	}

	empty := registerAndLogin(t, api, "capitu", nil)
	var none exportedCollection
	body, _ = exported(t, api, empty, "?format=json-ld")
	if err := json.Unmarshal([]byte(body), &none); err != nil || none.Total != 0 || none.First.Items != nil {
		t.Errorf("empty export = %s", body)
	}
}

func TestAnExportGoesOnWithoutTheOutlineOfAnUnreadableBook(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	broken := uploadEPUB(t, api, machado, bookEPUB(t, "Dom Casmurro", "Machado de Assis", "pt")).Id
	annotate(t, api, broken, machado, highlight("missing", 0.1, nil))
	body, _ := exported(t, api, machado, "?format=json-ld")
	var collection exportedCollection
	if err := json.Unmarshal([]byte(body), &collection); err != nil || len(collection.First.Items) != 1 || len(collection.First.Items[0].Target.Selector) != 1 {
		t.Errorf("export = %s, want the passage by its quote alone", body)
	}
}
