package handlers

import (
	"net/http"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
	"lum/internal/domain/sharing"
)

type annotationsSummaryBody struct {
	OwnCount        int `json:"own_count"`
	OthersCount     int `json:"others_count"`
	OtherUsersCount int `json:"other_users_count"`
}

type removedPassageBody struct {
	annotationBody
	Document        *idBody
	RemovedDocument *struct {
		Title   string
		Authors []string
	} `json:"removed_document"`
}

func summaryOf(t *testing.T, api humatest.TestAPI, user, documentId string) annotationsSummaryBody {
	t.Helper()
	response := api.Get(annotationsOf(documentId)+"/summary", user)
	expectStatus(t, response, http.StatusOK)
	return decode[annotationsSummaryBody](t, response)
}

func TestTheSummaryNeverCountsWhatOthersKeepPrivate(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "admin", nil)
	machado := registerAndLogin(t, api, "machado", map[string]any{"profile_visibility": "public"})
	capitu := registerAndLogin(t, api, "capitu", map[string]any{"profile_visibility": "public"})
	escobar := registerAndLogin(t, api, "escobar", map[string]any{"profile_visibility": "public"})
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, machado, map[string]string{"visibility": "public"})
	public := map[string]any{"visibility": "public"}

	if got := summaryOf(t, api, machado, doc.Id); got != (annotationsSummaryBody{}) {
		t.Errorf("summary = %+v, want nothing", got)
	}
	annotate(t, api, doc.Id, machado, highlight("1", 0.1, nil))
	annotate(t, api, doc.Id, machado, bookmark("1", 0.1))
	annotate(t, api, doc.Id, capitu, highlight("1", 0.1, public))
	annotate(t, api, doc.Id, capitu, highlight("1", 0.2, public))
	annotate(t, api, doc.Id, capitu, highlight("1", 0.3, nil))
	annotate(t, api, doc.Id, escobar, highlight("1", 0.4, public))
	annotate(t, api, doc.Id, bentinho, highlight("1", 0.5, public))

	if got, want := summaryOf(t, api, machado, doc.Id), (annotationsSummaryBody{OwnCount: 2, OthersCount: 3, OtherUsersCount: 2}); got != want {
		t.Errorf("summary = %+v, want %+v, without private notes or hidden accounts", got, want)
	}
	private := upload(t, api, machado, map[string]string{"description": "private"})
	expectStatus(t, api.Get(annotationsOf(private.Id)+"/summary", capitu), http.StatusNotFound)
}

func TestRemovingADocumentKeepsEveryonesAnnotations(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := uploadEPUB(t, api, machado, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	path := "/documents/" + doc.Id
	expectStatus(t, api.Patch(path, machado, map[string]any{"visibility": "public"}), http.StatusOK)

	shelf := createShelf(t, api, machado, map[string]any{"name": "Romances"})
	expectStatus(t, api.Put("/shelves/"+shelf.Id+"/documents/"+doc.Id, machado), http.StatusNoContent)
	expectStatus(t, api.Put(readingOf(doc.Id)+"/position", capitu, position("1", 0.1, 0.1)), http.StatusOK)
	mine := createCollection(t, api, machado, "Frases", "#4a90c2")
	hers := createCollection(t, api, capitu, "Erros", "#d0021b")
	annotate(t, api, doc.Id, machado, highlight("1", 0.1, map[string]any{"collection_ids": []string{mine.Id}, "body": "his"}))
	annotate(t, api, doc.Id, machado, bookmark("1", 0.1))
	annotate(t, api, doc.Id, capitu, highlight("1", 0.1, map[string]any{"collection_ids": []string{hers.Id}, "body": "hers"}))

	expectStatus(t, api.Delete(path, capitu), http.StatusForbidden)
	expectStatus(t, api.Delete(path, machado), http.StatusNoContent)

	expectStatus(t, api.Get(path, machado), http.StatusNotFound)
	expectStatus(t, api.Delete(path, machado), http.StatusNotFound)
	assertStoredFiles(t, filepath.Join(dir, "data"))
	for user, kept := range map[string]struct{ collection, body string }{machado: {mine.Id, "his"}, capitu: {hers.Id, "hers"}} {
		if got := decode[collectionBody](t, api.Get(collectionsPath+"/"+kept.collection, user)); got.AnnotationCount != 1 {
			t.Errorf("collection = %+v, want its passage counted", got)
		}
		listed := decode[page[removedPassageBody]](t, api.Get(collectionsPath+"/"+kept.collection+"/annotations", user))
		if len(listed.Items) != 1 {
			t.Fatalf("passages = %+v, want the one kept", listed)
		}
		passage := listed.Items[0]
		if passage.Body != kept.body || passage.Target.Exact == "" || passage.Document != nil {
			t.Errorf("passage = %+v, want %q as it was, on no document", passage, kept.body)
		}
		if passage.RemovedDocument == nil || passage.RemovedDocument.Title != "Dom Casmurro" || !reflect.DeepEqual(passage.RemovedDocument.Authors, []string{"Machado de Assis"}) {
			t.Errorf("removed document = %+v, want its title and author", passage.RemovedDocument)
		}
	}
}

func TestAFileStaysWhileAnotherDocumentHasIt(t *testing.T) {
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadOwnerChoice, nil)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	book := epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002")
	first, second := uploadEPUB(t, api, machado, book), uploadEPUB(t, api, capitu, book)

	expectStatus(t, api.Delete("/documents/"+second.Id, machado), http.StatusNotFound)
	expectStatus(t, api.Delete("/documents/"+first.Id, machado), http.StatusNoContent)
	expectStatus(t, api.Get("/documents/"+second.Id+"/file/download", capitu), http.StatusOK)

	expectStatus(t, api.Delete("/documents/"+second.Id, capitu), http.StatusNoContent)
	assertStoredFiles(t, filepath.Join(dir, "data"))

	again := uploadEPUB(t, api, capitu, book)
	expectStatus(t, api.Get("/documents/"+again.Id+"/file/download", capitu), http.StatusOK)
}
