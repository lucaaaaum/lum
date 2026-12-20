package handlers

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

func TestUploadsRejectUnsupportedOrOversizedFiles(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	contentType, body := form(t, "notes.txt", []byte("Capitu had the eyes of a gypsy."))
	expectStatus(t, api.Post("/documents", machado, contentType, body), http.StatusUnsupportedMediaType)

	contentType, body = form(t, "huge.pdf", append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{' '}, 1<<20)...))
	expectStatus(t, api.Post("/documents", machado, contentType, body), http.StatusRequestEntityTooLarge)
}

func form(t *testing.T, name string, contents []byte) (string, *bytes.Reader) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	part.Write(contents)
	writer.Close()
	return "Content-Type: " + writer.FormDataContentType(), bytes.NewReader(body.Bytes())
}

func TestAnEPUBWithoutAPackageStaysUncataloged(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	mimetype, err := writer.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	mimetype.Write([]byte("application/epub+zip"))
	writer.Close()

	if doc := uploadEPUB(t, api, machado, archive.Bytes()); doc.Manifestation != nil {
		t.Errorf("manifestation = %+v, want none for a file whose metadata cannot be read", doc.Manifestation)
	}
}

func TestCatalogedUploadsScheduleTheMetadataLookup(t *testing.T) {
	var scheduled []uuid.UUID
	api := newTestAPIIn(t, t.TempDir(), auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, func(_ context.Context, manifestationId uuid.UUID) error {
		scheduled = append(scheduled, manifestationId)
		return nil
	})
	machado := registerAndLogin(t, api, "machado", nil)

	doc := uploadEPUB(t, api, machado, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	if len(scheduled) != 1 || doc.Manifestation == nil || scheduled[0].String() != doc.Manifestation.Id {
		t.Errorf("scheduled %v, want the lookup of %+v", scheduled, doc.Manifestation)
	}
}

func TestAnUploadThatFailsLeavesNoFileBehind(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice, func(context.Context, uuid.UUID) error {
		return errors.New("the job queue is gone")
	})
	machado := registerAndLogin(t, api, "machado", nil)

	contentType, body := form(t, "book.epub", epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	expectStatus(t, api.Post("/documents", machado, contentType, body), http.StatusInternalServerError)

	err := filepath.WalkDir(filepath.Join(dir, "data"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			t.Errorf("%s was left in storage", path)
		}
		return err
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if listed := decode[page[idBody]](t, api.Get("/documents", machado)); listed.TotalCount != 0 {
		t.Errorf("documents = %d, want none", listed.TotalCount)
	}
}

func TestAnAllowingInstanceLetsEveryoneWhoSeesTheDocumentDownload(t *testing.T) {
	api := newTestAPIWithDownload(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadAllowed)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"description": "Capitu's copy", "visibility": "public", "downloadable": "false"})
	if doc.Downloadable {
		t.Error("downloadable = true, want the upload's choice kept for a later owner_choice")
	}

	expectStatus(t, api.Get("/documents/"+doc.Id+"/file/download", bentinho), http.StatusOK)
	if seen := decode[documentBody](t, api.Get("/documents/"+doc.Id, bentinho)); !seen.CanDownload {
		t.Error("can_download = false, want true on an instance that allows downloads")
	}
}
