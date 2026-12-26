package handlers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

// readableEPUB builds an EPUB with one chapter, a stylesheet and a script the
// reader must never receive.
func readableEPUB(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	mimetype, err := archive.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	mimetype.Write([]byte("application/epub+zip"))
	contents := map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`,
		"content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="id">urn:isbn:9780000000002</dc:identifier>
    <dc:title>Dom Casmurro</dc:title>
    <dc:creator>Machado de Assis</dc:creator>
    <dc:language>pt-BR</dc:language>
  </metadata>
  <manifest>
    <item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>
    <item id="style" href="book.css" media-type="text/css"/>
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>`,
		"c1.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><head><link rel="stylesheet" href="book.css"/><script>steal()</script></head>
<body><p>Uma noite destas.</p></body></html>`,
		"book.css": `p { text-indent: 1em !important }`,
	}
	for name, content := range files {
		contents[name] = content
	}
	for name, content := range contents {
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

type publicationBody struct {
	Layout       string
	ReadingOrder []struct {
		Id         string
		Characters int
		Resources  []string
	} `json:"reading_order"`
	Resources []struct {
		Id      string
		Loading string
	}
}

func TestEveryoneWhoSeesADocumentReadsItEvenWhenDownloadsAreForbidden(t *testing.T) {
	api := newTestAPIWithDownload(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadForbidden)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)

	doc := uploadEPUB(t, api, machado, readableEPUB(t, nil))
	path := "/documents/" + doc.Id
	expectStatus(t, api.Patch(path, machado, map[string]any{"visibility": "public"}), http.StatusOK)
	if got := decode[struct{ Readable bool }](t, api.Get(path, capitu)); !got.Readable {
		t.Error("readable = false for an EPUB")
	}

	for _, reader := range []string{machado, capitu} {
		response := api.Get(path+"/publication", reader)
		expectStatus(t, response, http.StatusOK)
		publication := decode[publicationBody](t, response)
		if publication.Layout != "reflowable" || len(publication.ReadingOrder) != 1 || publication.ReadingOrder[0].Id != "c1" || publication.ReadingOrder[0].Characters != 17 {
			t.Errorf("publication = %+v", publication)
		}
		if len(publication.Resources) != 1 || publication.Resources[0].Id != "style" || publication.Resources[0].Loading != "eager" {
			t.Errorf("resources = %+v", publication.Resources)
		}
	}
	expectStatus(t, api.Get(path+"/file/download", capitu), http.StatusForbidden)

	expectStatus(t, api.Patch(path, machado, map[string]any{"visibility": "private"}), http.StatusOK)
	for _, part := range []string{"/publication", "/publication/units/c1", "/publication/resources/style"} {
		for _, reader := range []string{bentinho, capitu} {
			expectStatus(t, api.Get(path+part, reader), http.StatusNotFound)
		}
	}
}

func TestUnitsAndResourcesComeRewrittenForTheReader(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := uploadEPUB(t, api, machado, readableEPUB(t, nil))
	path := "/documents/" + doc.Id + "/publication"

	unit := api.Get(path+"/units/c1", machado)
	expectStatus(t, unit, http.StatusOK)
	body := unit.Body.String()
	if strings.Contains(body, "script") || !strings.Contains(body, `<link rel="stylesheet" data-lum-href="style"/>`) {
		t.Errorf("unit = %s", body)
	}
	header := unit.Header()
	if got := header.Get("Content-Type"); got != "application/xhtml+xml" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := header.Get("Content-Security-Policy"); !strings.HasPrefix(got, "sandbox") {
		t.Errorf("Content-Security-Policy = %q", got)
	}
	if got := header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	expectStatus(t, api.Get(path+"/units/c1", machado, "If-None-Match: "+header.Get("ETag")), http.StatusNotModified)

	style := api.Get(path+"/resources/style", machado)
	expectStatus(t, style, http.StatusOK)
	if got, want := style.Body.String(), "@layer publisher {\np { text-indent: 1em  }\n}\n"; got != want {
		t.Errorf("stylesheet = %q, want %q", got, want)
	}

	expectStatus(t, api.Get(path+"/units/style", machado), http.StatusNotFound)
	expectStatus(t, api.Get(path+"/units/c9", machado), http.StatusNotFound)
	expectStatus(t, api.Get(path+"/resources/c9", machado), http.StatusNotFound)
}

// pdfOf writes a PDF of the objects given, numbered from 1, the first being
// the catalog.
func pdfOf(objects ...string) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")
	offsets := make([]int, len(objects))
	for i, object := range objects {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return buf.Bytes()
}

func uploadFile(t *testing.T, api humatest.TestAPI, header, name string, contents []byte) idBody {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	part.Write(contents)
	form.Close()
	response := api.Post("/documents", header, "Content-Type: "+form.FormDataContentType(), &body)
	expectStatus(t, response, http.StatusCreated)
	return decode[idBody](t, response)
}

func TestAPDFIsReadPageByPage(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := uploadFile(t, api, machado, "memorias.pdf", pdfOf(
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 612 792] >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
		`<< /Type /Page /Parent 2 0 R /Rotate 90 >>`,
	))
	path := "/documents/" + doc.Id
	if got := decode[struct{ Readable bool }](t, api.Get(path, machado)); !got.Readable {
		t.Error("readable = false for a PDF")
	}

	response := api.Get(path+"/publication", machado)
	expectStatus(t, response, http.StatusOK)
	publication := decode[struct {
		Layout       string
		ReadingOrder []struct {
			Id            string
			MediaType     string `json:"media_type"`
			Width, Height float64
		} `json:"reading_order"`
	}](t, response)
	if publication.Layout != "fixed" || len(publication.ReadingOrder) != 2 {
		t.Fatalf("publication = %+v", publication)
	}
	if page := publication.ReadingOrder[1]; page.Id != "2" || page.MediaType != "application/pdf" || page.Width != 1056 || page.Height != 816 {
		t.Errorf("second page = %+v", page)
	}

	unit := api.Get(path+"/publication/units/1", machado)
	expectStatus(t, unit, http.StatusOK)
	if got := unit.Header().Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q", got)
	}
	if !bytes.HasPrefix(unit.Body.Bytes(), []byte("%PDF-")) {
		t.Errorf("unit = %.40q, want a PDF", unit.Body.Bytes())
	}
	expectStatus(t, api.Get(path+"/publication/units/3", machado), http.StatusNotFound)
}

func TestAFileItsFormatCannotReadIsUnprocessable(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	pdf := upload(t, api, machado, map[string]string{"owner_note": "Dom Casmurro"})
	expectStatus(t, api.Get("/documents/"+pdf.Id+"/publication", machado), http.StatusUnprocessableEntity)

	broken := uploadEPUB(t, api, machado, readableEPUB(t, map[string]string{"c1.xhtml": "<html><body><p>Uma noite"}))
	expectStatus(t, api.Get("/documents/"+broken.Id+"/publication", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get("/documents/"+broken.Id+"/publication/units/c1", machado), http.StatusUnprocessableEntity)
}

func TestAPublicationWhoseFileIsMissingFails(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := uploadEPUB(t, api, machado, readableEPUB(t, nil))
	if err := os.RemoveAll(filepath.Join(dir, "data")); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, api.Get("/documents/"+doc.Id+"/publication", machado), http.StatusInternalServerError)
}

func TestAPublicationIsReadFromItsFileOnce(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	path := "/documents/" + uploadEPUB(t, api, machado, readableEPUB(t, nil)).Id + "/publication"
	first := api.Get(path, machado)
	expectStatus(t, first, http.StatusOK)
	if err := os.RemoveAll(filepath.Join(dir, "data")); err != nil {
		t.Fatal(err)
	}
	again := api.Get(path, machado)
	expectStatus(t, again, http.StatusOK)
	if again.Body.String() != first.Body.String() {
		t.Errorf("got %s, want %s", again.Body, first.Body)
	}
}

func TestCoverFollowsTheDocumentsVisibility(t *testing.T) {
	api := newTestAPIWithDownload(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadForbidden)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)

	withCover := readableEPUB(t, map[string]string{
		"content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Dom Casmurro</dc:title></metadata>
  <manifest>
    <item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>
    <item id="art" href="cover.png" media-type="image/png" properties="cover-image"/>
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>`,
		"cover.png": "png bytes",
	})
	doc := uploadEPUB(t, api, machado, withCover)
	path := "/documents/" + doc.Id + "/cover"

	cover := api.Get(path, machado)
	expectStatus(t, cover, http.StatusOK)
	if got := cover.Body.String(); got != "png bytes" {
		t.Errorf("cover = %q", got)
	}
	if got := cover.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q", got)
	}
	expectStatus(t, api.Get(path, machado, "If-None-Match: "+cover.Header().Get("ETag")), http.StatusNotModified)
	expectStatus(t, api.Get(path, capitu), http.StatusNotFound)

	expectStatus(t, api.Patch("/documents/"+doc.Id, machado, map[string]any{"visibility": "public"}), http.StatusOK)
	expectStatus(t, api.Get(path, capitu), http.StatusOK)

	without := uploadEPUB(t, api, machado, readableEPUB(t, nil))
	expectStatus(t, api.Get("/documents/"+without.Id+"/cover", machado), http.StatusNotFound)
	pdf := upload(t, api, machado, map[string]string{"owner_note": "Dom Casmurro"})
	expectStatus(t, api.Get("/documents/"+pdf.Id+"/cover", machado), http.StatusNotFound)
}
