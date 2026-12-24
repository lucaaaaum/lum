package handlers

import (
	"archive/zip"
	"bytes"
	"html"
	"io/fs"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/sharing"
)

// epub builds an EPUB 3 whose package declares a title, an author and an
// ISBN, which the upload catalogs.
func epub(t *testing.T, title, author, isbn string) []byte {
	t.Helper()
	return describedEPUB(t, title, author, isbn, "")
}

func describedEPUB(t *testing.T, title, author, isbn, description string) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	// The EPUB container (OCF) requires the mimetype entry first and stored
	// uncompressed, which is also how its media type is detected.
	mimetype, err := archive.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	mimetype.Write([]byte("application/epub+zip"))
	for name, content := range map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`,
		"content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">urn:isbn:` + isbn + `</dc:identifier>
    <dc:title>` + title + `</dc:title>
    <dc:creator>` + author + `</dc:creator>
    <dc:language>pt-BR</dc:language>
    <dc:description>` + html.EscapeString(description) + `</dc:description>
  </metadata>
</package>`,
	} {
		file, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		file.Write([]byte(content))
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type summaryBody struct {
	Id      string
	Title   string
	Authors []struct{ Id, Name string }
}

type cataloguedDocument struct {
	Id            string
	Manifestation *summaryBody
}

func uploadEPUB(t *testing.T, api humatest.TestAPI, header string, contents []byte) cataloguedDocument {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "book.epub")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(contents)
	form.Close()
	response := api.Post("/documents", header, "Content-Type: "+form.FormDataContentType(), &body)
	expectStatus(t, response, http.StatusCreated)
	return decode[cataloguedDocument](t, response)
}

func TestADocumentTellsWhatItsBookIsAbout(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	id := uploadEPUB(t, api, machado, describedEPUB(t, "Dom Casmurro", "Machado de Assis", "9780000000002", "<p>Bento tells of <i>Capitu</i>.</p><p>He may be wrong.</p>")).Id

	shown := decode[documentBody](t, api.Get("/documents/"+id, machado))
	want := []summaryTextBody{{Text: "Bento tells of Capitu.\n\nHe may be wrong.", About: "edition", Source: "file"}}
	if !slices.Equal(shown.Summaries, want) {
		t.Errorf("summaries = %+v, want %+v", shown.Summaries, want)
	}
	if listed := decode[page[documentBody]](t, api.Get("/documents", machado)); len(listed.Items) != 1 || listed.Items[0].Summaries != nil {
		t.Errorf("the list holds %+v, want one document without its summaries", listed.Items)
	}
}

type idBody struct {
	Id string
}

func TestTheCatalogIsReadThroughTheAPI(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)

	doc := uploadEPUB(t, api, capitu, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	if doc.Manifestation == nil || doc.Manifestation.Title != "Dom Casmurro" || len(doc.Manifestation.Authors) != 1 || doc.Manifestation.Authors[0].Name != "Machado de Assis" {
		t.Fatalf("uploaded document summarizes %+v, want Dom Casmurro by Machado de Assis", doc.Manifestation)
	}
	if got := decode[cataloguedDocument](t, api.Get("/documents/"+doc.Id, capitu)); got.Manifestation == nil || got.Manifestation.Id != doc.Manifestation.Id {
		t.Errorf("GET /documents/{id} summarizes %+v", got.Manifestation)
	}

	manifestation := "/manifestations/" + doc.Manifestation.Id
	expectStatus(t, api.Get(manifestation, capitu), http.StatusOK)
	expectStatus(t, api.Get(manifestation, bentinho), http.StatusNotFound)
	if listed := decode[page[idBody]](t, api.Get("/manifestations?q=978-0-00-000000-2", capitu)); listed.TotalCount != 1 {
		t.Errorf("manifestations by ISBN = %d, want 1", listed.TotalCount)
	}
	if listed := decode[page[idBody]](t, api.Get("/manifestations", bentinho)); listed.TotalCount != 0 {
		t.Errorf("bentinho lists %d manifestations, want 0", listed.TotalCount)
	}

	works := decode[page[idBody]](t, api.Get("/works?q=CASM", capitu))
	if works.TotalCount != 1 {
		t.Fatalf("works matching CASM = %d, want 1", works.TotalCount)
	}
	work := "/works/" + works.Items[0].Id
	expectStatus(t, api.Get(work, capitu), http.StatusOK)
	if expressions := decode[page[idBody]](t, api.Get(work+"/expressions", capitu)); expressions.TotalCount != 1 {
		t.Errorf("expressions of the work = %d, want 1", expressions.TotalCount)
	}
	expectStatus(t, api.Get(work+"/expressions", bentinho), http.StatusNotFound)
	if editions := decode[page[idBody]](t, api.Get("/manifestations?work_id="+works.Items[0].Id, capitu)); editions.TotalCount != 1 {
		t.Errorf("editions of the work = %d, want 1", editions.TotalCount)
	}

	if expressions := decode[page[idBody]](t, api.Get("/expressions?language=PT-br", capitu)); expressions.TotalCount != 1 {
		t.Errorf("expressions in pt-BR written as PT-br = %d, want 1", expressions.TotalCount)
	}

	author := doc.Manifestation.Authors[0].Id
	expectStatus(t, api.Get("/agents/"+author, capitu), http.StatusOK)
	expectStatus(t, api.Get("/agents/"+author+"/names", capitu), http.StatusOK)
	expectStatus(t, api.Get("/agents/"+author+"/relations", capitu), http.StatusOK)
	expectStatus(t, api.Get("/agents/"+author, bentinho), http.StatusNotFound)
	if byAuthor := decode[page[idBody]](t, api.Get("/works?agent_id="+author+"&role=author", capitu)); byAuthor.TotalCount != 1 {
		t.Errorf("works by the author = %d, want 1", byAuthor.TotalCount)
	}
}

func TestCatalogFiltersAreValidated(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	for _, path := range []string{
		"/works?role=translator",
		"/manifestations?work_id=dom-casmurro",
		"/expressions?language=not_a_tag!",
		"/agents?kind=robot",
	} {
		expectStatus(t, api.Get(path, machado), http.StatusUnprocessableEntity)
	}
}

func TestRoleFiltersAcceptTheDomainRoles(t *testing.T) {
	tests := []struct {
		request any
		values  []string
	}{
		{ListWorksRequest{}, catalog.WorkRole("").Values()},
		{ListExpressionsRequest{}, catalog.ExpressionRole("").Values()},
		{ListManifestationsRequest{}, catalog.ManifestationRole("").Values()},
	}
	for _, tt := range tests {
		requestType := reflect.TypeOf(tt.request)
		field, _ := requestType.FieldByName("Role")
		if got, want := field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s.Role enum = %q, want %q", requestType.Name(), got, want)
		}
	}
}

func TestUploadsAreArrangedInTheLibrary(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationClosed, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)

	first := uploadEPUB(t, api, machado, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	uploadEPUB(t, api, machado, epub(t, "Dom Casmurro", "machado de assis", "9780000000002"))

	assertStoredFiles(t, filepath.Join(dir, "data"),
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt-BR) (2).epub",
		"Machado de Assis/Dom Casmurro/Dom Casmurro (pt-BR).epub",
	)
	expectStatus(t, api.Get("/documents/"+first.Id+"/file/download", machado), http.StatusOK)
}

func assertStoredFiles(t *testing.T, root string, want ...string) {
	t.Helper()
	var got []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(root, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	if !slices.Equal(got, want) {
		t.Errorf("stored files = %q, want %q", got, want)
	}
}

func TestExpressionsAndAgentsAreReadThroughTheAPI(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	uploadEPUB(t, api, capitu, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	const missing = "/01a1551e-be8f-7d54-a1d9-deb9472d1f85"

	expressions := decode[page[idBody]](t, api.Get("/expressions", capitu))
	if expressions.TotalCount != 1 {
		t.Fatalf("expressions = %d, want 1", expressions.TotalCount)
	}
	expression := "/expressions/" + expressions.Items[0].Id
	got := decode[struct {
		Language string
		Work     summaryBody
	}](t, api.Get(expression, capitu))
	if got.Language != "pt-BR" || got.Work.Title != "Dom Casmurro" || len(got.Work.Authors) != 1 || got.Work.Authors[0].Name != "Machado de Assis" {
		t.Errorf("expression = %+v, want the pt-BR text of Dom Casmurro by Machado de Assis", got)
	}
	expectStatus(t, api.Get(expression, bentinho), http.StatusNotFound)
	expectStatus(t, api.Get("/expressions"+missing, capitu), http.StatusNotFound)
	expectStatus(t, api.Get("/works"+missing, capitu), http.StatusNotFound)

	agents := decode[page[struct{ Id, Name, Kind string }]](t, api.Get("/agents?q=assis&kind=person", capitu))
	if agents.TotalCount != 1 || agents.Items[0].Name != "Machado de Assis" {
		t.Errorf("agents matching assis = %+v, want Machado de Assis", agents)
	}
	if organizations := decode[page[idBody]](t, api.Get("/agents?kind=organization", capitu)); organizations.TotalCount != 0 {
		t.Errorf("organizations = %d, want none", organizations.TotalCount)
	}
	if seen := decode[page[idBody]](t, api.Get("/agents", bentinho)); seen.TotalCount != 0 {
		t.Errorf("bentinho lists %d agents, want 0", seen.TotalCount)
	}
	expectStatus(t, api.Get("/agents"+missing+"/names", capitu), http.StatusNotFound)
}
