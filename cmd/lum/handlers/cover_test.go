package handlers

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

func epubWithCover(t *testing.T, cover string) []byte {
	t.Helper()
	return readableEPUB(t, map[string]string{
		"content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Dom Casmurro</dc:title></metadata>
  <manifest>
    <item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>
    <item id="art" href="cover.png" media-type="image/png" properties="cover-image"/>
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>`,
		"cover.png": cover,
	})
}

func largeCover(t *testing.T) string {
	t.Helper()
	var cover bytes.Buffer
	if err := png.Encode(&cover, image.NewGray(image.Rect(0, 0, 1000, 1500))); err != nil {
		t.Fatal(err)
	}
	return cover.String()
}

func storedCovers(t *testing.T, dir string) []string {
	t.Helper()
	covers, err := filepath.Glob(filepath.Join(dir, "data", "covers", "*", "*.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	return covers
}

func TestASmallCoverIsMadeOnceAndGoesWithItsFile(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := uploadEPUB(t, api, machado, epubWithCover(t, largeCover(t)))
	path := "/documents/" + doc.Id + "/cover"

	expectStatus(t, api.Get(path+"?width=320", capitu), http.StatusNotFound)
	expectStatus(t, api.Get(path+"?width=321", machado), http.StatusUnprocessableEntity)
	if covers := storedCovers(t, dir); len(covers) != 0 {
		t.Fatalf("stored %v before anyone who sees the document asked", covers)
	}

	for _, width := range []string{"320", "640"} {
		small := api.Get(path+"?width="+width, machado)
		expectStatus(t, small, http.StatusOK)
		if got := small.Header().Get("Content-Type"); got != "image/jpeg" {
			t.Errorf("Content-Type = %q", got)
		}
		drawn, err := jpeg.DecodeConfig(bytes.NewReader(small.Body.Bytes()))
		if err != nil || drawn.Height != drawn.Width*3/2 {
			t.Errorf("cover asked %s wide = %+v, %v", width, drawn, err)
		}
	}
	covers := storedCovers(t, dir)
	if len(covers) != 2 {
		t.Fatalf("stored %v, want one copy of each width", covers)
	}

	if err := os.WriteFile(covers[0], []byte("kept"), 0o640); err != nil {
		t.Fatal(err)
	}
	if again := api.Get(path+"?width=320", machado); again.Body.String() != "kept" {
		t.Error("the stored copy was not the one sent")
	}

	expectStatus(t, api.Delete("/documents/"+doc.Id, machado), http.StatusNoContent)
	if left := storedCovers(t, dir); len(left) != 0 {
		t.Errorf("%v stayed after the file was deleted", left)
	}
}

func TestACoverWithNoSmallerCopyGoesAsItIs(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := uploadEPUB(t, api, machado, epubWithCover(t, "png bytes"))

	cover := api.Get("/documents/"+doc.Id+"/cover?width=320", machado)
	expectStatus(t, cover, http.StatusOK)
	if cover.Body.String() != "png bytes" || cover.Header().Get("Content-Type") != "image/png" {
		t.Errorf("cover = %q as %q", cover.Body.String(), cover.Header().Get("Content-Type"))
	}
	if covers := storedCovers(t, dir); len(covers) != 0 {
		t.Errorf("stored %v", covers)
	}
}

func TestASmallCoverThatCannotBeKeptIsStillSent(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := uploadEPUB(t, api, machado, epubWithCover(t, largeCover(t)))
	// A file where the directory of the covers would go.
	if err := os.WriteFile(filepath.Join(dir, "data", "covers"), nil, fs.FileMode(0o640)); err != nil {
		t.Fatal(err)
	}

	cover := api.Get("/documents/"+doc.Id+"/cover?width=320", machado)
	expectStatus(t, cover, http.StatusOK)
	if got := cover.Header().Get("Content-Type"); !strings.HasPrefix(got, "image/jpeg") {
		t.Errorf("Content-Type = %q, want the small copy", got)
	}
}
