package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

// fakeFinder is an external catalog holding one edition of Dom Casmurro.
type fakeFinder struct {
	err      error
	searched []string
	// onFetch runs while the source is being asked.
	onFetch func()
}

func (f *fakeFinder) Search(_ context.Context, text string, offset, limit int) (*documents.Candidates, error) {
	f.searched = append(f.searched, text)
	if f.err != nil {
		return nil, f.err
	}
	return &documents.Candidates{Total: 41, Items: []documents.Candidate{{
		Id: "OL1W", Kind: documents.CandidateWork, Title: "Dom Casmurro", Authors: []string{"Machado de Assis"}, EditionCount: offset + limit, Url: "https://openlibrary.org/works/OL1W",
	}}}, nil
}

func (f *fakeFinder) Editions(_ context.Context, workId string, _, _ int) (*documents.Candidates, error) {
	if workId != "OL1W" {
		return nil, documents.ErrNotFound
	}
	return &documents.Candidates{Total: 1, Items: []documents.Candidate{{Id: "OL1M", Kind: documents.CandidateEdition, Title: "Dom Casmurro", Publisher: "Garnier"}}}, nil
}

func (f *fakeFinder) Fetch(_ context.Context, id string) (*documents.Metadata, error) {
	if f.onFetch != nil {
		f.onFetch()
	}
	switch {
	case f.err != nil:
		return nil, f.err
	case id == "OL2M":
		return &documents.Metadata{Titles: []string{"Untitled"}}, nil
	case id != "OL1M":
		return nil, documents.ErrNotFound
	}
	return &documents.Metadata{
		Titles:          []string{"Dom Casmurro"},
		Contributors:    []documents.Contributor{{Name: "Machado de Assis", Creator: true}},
		Publisher:       "Garnier",
		Date:            "1899",
		Identifiers:     []documents.Identifier{{Scheme: "open_library", Value: "OL1M"}},
		WorkDescription: "A story about Capitu.",
	}, nil
}

func newIdentifyingAPI(t *testing.T, dir string, policy sharing.IdentificationPolicy, finder *fakeFinder, sources ...documents.MetadataSourceName) humatest.TestAPI {
	t.Helper()
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice)
	configured.Settings.DocumentIdentification = policy
	configured.Settings.MetadataSources = sources
	nothing := func(context.Context, uuid.UUID) error { return nil }
	return newTestAPIWithFinder(t, dir, configured, nothing, func(context.Context, documents.LibrarySettings) error { return nil }, nothing, finder)
}

type candidateBody struct {
	Source, Id, Kind, Title, Publisher string
	Authors                            []string
	EditionCount                       int `json:"edition_count"`
}

var domCasmurro = map[string]any{"source": "openlibrary", "id": "OL1M"}

func TestAPersonIdentifiesAnUncatalogedDocument(t *testing.T) {
	dir := t.TempDir()
	finder := &fakeFinder{}
	api := newIdentifyingAPI(t, dir, sharing.IdentificationOwnerChoice, finder, documents.MetadataSourceOpenLibrary)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)
	if !doc.CanIdentify {
		t.Error("can_identify = false for the owner, want true")
	}
	identification := "/documents/" + doc.Id + "/identification"

	found := decode[page[candidateBody]](t, api.Get(identification+"/candidates?limit=10&offset=20&q="+url.QueryEscape(" dom casmurro "), machado))
	if found.TotalCount != 41 || len(found.Items) != 1 || found.Items[0].Id != "OL1W" || found.Items[0].Source != "openlibrary" || found.Items[0].EditionCount != 30 {
		t.Errorf("found %+v, want the page asked for of what the source has", found)
	}
	if finder.searched[0] != "dom casmurro" {
		t.Errorf("searched %q, want the text trimmed", finder.searched[0])
	}
	editions := decode[page[candidateBody]](t, api.Get(identification+"/works/OL1W/editions", machado))
	if len(editions.Items) != 1 || editions.Items[0].Kind != "edition" || editions.Items[0].Publisher != "Garnier" {
		t.Errorf("editions = %+v, want the work's", editions)
	}

	response := api.Put(identification, machado, domCasmurro)
	expectStatus(t, response, http.StatusOK)
	identified := decode[cataloguedDocument](t, response)
	if identified.Manifestation == nil || identified.Manifestation.Title != "Dom Casmurro" || identified.Manifestation.Authors[0].Name != "Machado de Assis" {
		t.Fatalf("identified as %+v, want what was chosen", identified.Manifestation)
	}
	if summaries := decode[documentBody](t, response).Summaries; len(summaries) != 1 || summaries[0].Source != "openlibrary" {
		t.Errorf("summaries = %+v, want the source's", summaries)
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "Machado de Assis", "Dom Casmurro", "Dom Casmurro (Garnier, 1899).pdf")); err != nil {
		t.Errorf("the file was not moved to its place: %v", err)
	}
}

func TestAPersonCorrectsACatalogedDocument(t *testing.T) {
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationOwnerChoice, &fakeFinder{}, documents.MetadataSourceOpenLibrary)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := uploadEPUB(t, api, machado, describedEPUB(t, "scan_001", "OCR", "9780000000002", "Bento tells of Capitu."))

	response := api.Put("/documents/"+doc.Id+"/identification", machado, domCasmurro)
	expectStatus(t, response, http.StatusOK)
	if got := decode[cataloguedDocument](t, response).Manifestation; got.Title != "Dom Casmurro" || got.Id == doc.Manifestation.Id {
		t.Errorf("manifestation = %+v, want the one chosen", got)
	}
	if summaries := decode[documentBody](t, response).Summaries; len(summaries) != 2 || summaries[0].Source != "file" {
		t.Errorf("summaries = %+v, want the file's blurb kept before the source's", summaries)
	}
}

func TestWhoMayIdentifyFollowsThePolicyAndTheOwner(t *testing.T) {
	tests := []struct {
		policy                sharing.IdentificationPolicy
		opened                bool
		admin, owner, another bool
	}{
		{sharing.IdentificationAdmin, true, true, false, false},
		{sharing.IdentificationOwner, true, false, true, false},
		{sharing.IdentificationOwnerChoice, false, false, true, false},
		{sharing.IdentificationOwnerChoice, true, true, true, true},
		{sharing.IdentificationEveryone, false, true, true, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s, opened %v", tt.policy, tt.opened), func(t *testing.T) {
			api := newIdentifyingAPI(t, t.TempDir(), tt.policy, &fakeFinder{}, documents.MetadataSourceOpenLibrary)
			admin := registerAndLogin(t, api, "machado", nil)
			owner := registerAndLogin(t, api, "capitu", nil)
			another := registerAndLogin(t, api, "bentinho", nil)
			doc := upload(t, api, owner, map[string]string{"visibility": "public"})
			if doc.OthersMayIdentify {
				t.Fatal("others_may_identify = true, want false by default")
			}
			if tt.opened {
				expectStatus(t, api.Patch("/documents/"+doc.Id, owner, map[string]any{"others_may_identify": true}), http.StatusOK)
			}
			for header, may := range map[string]bool{admin: tt.admin, owner: tt.owner, another: tt.another} {
				want := http.StatusForbidden
				if may {
					want = http.StatusOK
				}
				if seen := decode[documentBody](t, api.Get("/documents/"+doc.Id, header)); seen.CanIdentify != may {
					t.Errorf("can_identify = %v, want %v", seen.CanIdentify, may)
				}
				expectStatus(t, api.Get("/documents/"+doc.Id+"/identification/candidates?q=dom", header), want)
				expectStatus(t, api.Get("/documents/"+doc.Id+"/identification/works/OL1W/editions", header), want)
				expectStatus(t, api.Put("/documents/"+doc.Id+"/identification", header, domCasmurro), want)
			}
		})
	}
}

func TestAHiddenDocumentCannotBeIdentified(t *testing.T) {
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationEveryone, &fakeFinder{}, documents.MetadataSourceOpenLibrary)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, capitu, nil)

	expectStatus(t, api.Get("/documents/"+doc.Id+"/identification/candidates?q=dom", admin), http.StatusNotFound)
	expectStatus(t, api.Put("/documents/"+doc.Id+"/identification", admin, domCasmurro), http.StatusNotFound)
}

func TestUploadsFollowTheDefaultOfWhoMayIdentify(t *testing.T) {
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationOwnerChoice, &fakeFinder{}, documents.MetadataSourceOpenLibrary)
	machado := registerAndLogin(t, api, "machado", nil)

	expectStatus(t, api.Patch("/users/me/settings", machado, map[string]any{"default_document_others_may_identify": true}), http.StatusOK)
	if got := decode[map[string]any](t, api.Get("/users/me/settings", machado)); got["default_document_others_may_identify"] != true {
		t.Errorf("settings = %v, want new documents open to others", got)
	}
	if doc := upload(t, api, machado, map[string]string{"owner_note": "default"}); !doc.OthersMayIdentify {
		t.Error("others_may_identify = false, want the owner's default, true")
	}
	if doc := upload(t, api, machado, map[string]string{"owner_note": "chosen", "others_may_identify": "false"}); doc.OthersMayIdentify {
		t.Error("others_may_identify = true, want the upload's choice, false")
	}
}

func TestIdentifyingNeedsASource(t *testing.T) {
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationOwnerChoice, &fakeFinder{})
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	if doc.CanIdentify {
		t.Error("can_identify = true while every source is off, want false")
	}
	expectStatus(t, api.Get("/documents/"+doc.Id+"/identification/candidates?q=dom", machado), http.StatusConflict)
	expectStatus(t, api.Put("/documents/"+doc.Id+"/identification", machado, domCasmurro), http.StatusConflict)
}

func TestWhatCannotBeIdentified(t *testing.T) {
	finder := &fakeFinder{}
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationOwnerChoice, finder, documents.MetadataSourceOpenLibrary)
	machado := registerAndLogin(t, api, "machado", nil)
	identification := "/documents/" + upload(t, api, machado, nil).Id + "/identification"

	expectStatus(t, api.Get(identification+"/candidates?q=%20", machado), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get(identification+"/works/OL9W/editions", machado), http.StatusUnprocessableEntity)
	for _, id := range []string{"OL9M", "OL2M"} {
		expectStatus(t, api.Put(identification, machado, map[string]any{"source": "openlibrary", "id": id}), http.StatusUnprocessableEntity)
	}
	finder.err = errors.New("unavailable")
	expectStatus(t, api.Get(identification+"/candidates?q=dom", machado), http.StatusBadGateway)
	expectStatus(t, api.Put(identification, machado, domCasmurro), http.StatusBadGateway)
}

func TestAPermissionTakenWhileTheSourceAnswersIsRespected(t *testing.T) {
	finder := &fakeFinder{}
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationOwnerChoice, finder, documents.MetadataSourceOpenLibrary)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public", "others_may_identify": "true"})
	finder.onFetch = func() {
		expectStatus(t, api.Patch("/documents/"+doc.Id, capitu, map[string]any{"others_may_identify": false}), http.StatusOK)
	}

	expectStatus(t, api.Put("/documents/"+doc.Id+"/identification", bentinho, domCasmurro), http.StatusForbidden)
}

func TestAMissingOrUnreadableFileIsStillIdentified(t *testing.T) {
	for name, damage := range map[string]func(string) error{
		"missing":    os.Remove,
		"unreadable": func(path string) error { return os.WriteFile(path, []byte("not an archive"), 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			api := newIdentifyingAPI(t, dir, sharing.IdentificationOwnerChoice, &fakeFinder{}, documents.MetadataSourceOpenLibrary)
			machado := registerAndLogin(t, api, "machado", nil)
			doc := uploadEPUB(t, api, machado, epub(t, "scan_001", "OCR", "9780000000002"))
			stored, err := filepath.Glob(filepath.Join(dir, "data", "*", "*", "*.epub"))
			if err != nil || len(stored) != 1 {
				t.Fatalf("stored files = %v, %v; want one", stored, err)
			}
			if err := damage(stored[0]); err != nil {
				t.Fatal(err)
			}

			expectStatus(t, api.Put("/documents/"+doc.Id+"/identification", machado, domCasmurro), http.StatusOK)
		})
	}
}

func TestTheAdministratorSaysWhoMayIdentify(t *testing.T) {
	api := newIdentifyingAPI(t, t.TempDir(), sharing.IdentificationOwnerChoice, &fakeFinder{}, documents.MetadataSourceOpenLibrary)
	machado := registerAndLogin(t, api, "machado", nil)

	expectStatus(t, api.Patch("/system/settings", machado, map[string]any{"documents": map[string]any{"identification": "admin"}}), http.StatusOK)
	type documentsSettings struct {
		Documents struct{ Identification string }
	}
	if got := decode[documentsSettings](t, api.Get("/system/settings/public", machado)).Documents.Identification; got != "admin" {
		t.Errorf("identification = %q, want admin", got)
	}
}
