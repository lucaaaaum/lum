package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	_ "lum/ent/runtime"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
	"lum/internal/infra/auth/jwt"
	"lum/internal/infra/database"
	epubformat "lum/internal/infra/documents/epub"
	"lum/internal/infra/documents/filesystem"
	"lum/internal/infra/documents/images"
	pdfformat "lum/internal/infra/documents/pdf"
	"lum/internal/infra/hashing/argon"
)

const (
	testSecret   = "0123456789abcdef0123456789abcdef"
	testPassword = "a long enough passphrase"
)

func newTestAPI(t *testing.T, registration auth.Registration, userVisibility auth.UserVisibility) humatest.TestAPI {
	t.Helper()
	return newTestAPIWithDownload(t, registration, userVisibility, sharing.DownloadOwnerChoice)
}

func newTestAPIWithDownload(t *testing.T, registration auth.Registration, userVisibility auth.UserVisibility, download sharing.DownloadPolicy) humatest.TestAPI {
	t.Helper()
	return newTestAPIIn(t, t.TempDir(), registration, userVisibility, download, nil)
}

// newTestAPIIn keeps the database and the stored files under dir, in lum.db
// and data/.
func newTestAPIIn(t *testing.T, dir string, registration auth.Registration, userVisibility auth.UserVisibility, download sharing.DownloadPolicy, enqueueLookup func(context.Context, uuid.UUID) error) humatest.TestAPI {
	t.Helper()
	if enqueueLookup == nil {
		enqueueLookup = func(context.Context, uuid.UUID) error { return nil }
	}
	return newTestAPIFor(t, dir, configuredWith(registration, userVisibility, download), enqueueLookup, func(context.Context, documents.LibrarySettings) error { return nil })
}

func configuredWith(registration auth.Registration, userVisibility auth.UserVisibility, download sharing.DownloadPolicy) system.Configured {
	return system.Configured{
		Settings: system.Settings{
			InstanceName:           "lum",
			Registration:           registration,
			UserVisibility:         userVisibility,
			DocumentDownload:       download,
			DocumentIdentification: sharing.IdentificationOwnerChoice,
			ReadingVisibility:      sharing.ReadingVisibilityUserChoice,
			AnnotationVisibility:   sharing.AnnotationVisibilityUserChoice,
			Library:                documents.LibrarySettings{Layout: documents.LibraryOrganized, Template: documents.DefaultPathTemplate()},
			MetadataSources:        []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary},
			AgentSources:           []catalog.AgentSourceName{catalog.AgentSourceWikimedia},
			ReaderFetch:            documents.DefaultReaderFetch(),
		},
		Locked: map[system.Key]bool{},
	}
}

func newTestAPIFor(t *testing.T, dir string, configured system.Configured, enqueueLookup func(context.Context, uuid.UUID) error, enqueueArrangement func(context.Context, documents.LibrarySettings) error) humatest.TestAPI {
	t.Helper()
	return newTestAPIWithProfiles(t, dir, configured, enqueueLookup, enqueueArrangement, func(context.Context, uuid.UUID) error { return nil })
}

func newTestAPIWithProfiles(t *testing.T, dir string, configured system.Configured, enqueueLookup func(context.Context, uuid.UUID) error, enqueueArrangement func(context.Context, documents.LibrarySettings) error, enqueueProfileLookup func(context.Context, uuid.UUID) error) humatest.TestAPI {
	t.Helper()
	return newTestAPIWithFinder(t, dir, configured, enqueueLookup, enqueueArrangement, enqueueProfileLookup, &fakeFinder{})
}

func newTestAPIWithFinder(t *testing.T, dir string, configured system.Configured, enqueueLookup func(context.Context, uuid.UUID) error, enqueueArrangement func(context.Context, documents.LibrarySettings) error, enqueueProfileLookup func(context.Context, uuid.UUID) error, finder documents.PublicationFinder) humatest.TestAPI {
	t.Helper()
	return newTestAPIWithLocalSecret(t, dir, configured, enqueueLookup, enqueueArrangement, enqueueProfileLookup, finder, "")
}

func newLocalTestAPI(t *testing.T, secret string) humatest.TestAPI {
	t.Helper()
	enqueue := func(context.Context, uuid.UUID) error { return nil }
	return newTestAPIWithLocalSecret(t, t.TempDir(), configuredWith(auth.RegistrationClosed, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice), enqueue, func(context.Context, documents.LibrarySettings) error { return nil }, enqueue, &fakeFinder{}, secret)
}

func newTestAPIWithLocalSecret(t *testing.T, dir string, configured system.Configured, enqueueLookup func(context.Context, uuid.UUID) error, enqueueArrangement func(context.Context, documents.LibrarySettings) error, enqueueProfileLookup func(context.Context, uuid.UUID) error, finder documents.PublicationFinder, localSecret string) humatest.TestAPI {
	t.Helper()
	path := filepath.Join(dir, "lum.db")
	if err := database.Migrate(path); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	storage, err := filesystem.NewFilesystemStorageService(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.Close() })
	tokens, err := jwt.NewJwtService(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	api := NewAPI(http.NewServeMux(), "test", tokens)
	manager := uow.NewManager(db)
	hashes := argon.NewArgonHashService()
	NewUsersHandler(manager, hashes, configured).MapEndpoints(api)
	NewAuthHandler(manager, hashes, tokens, configured, localSecret).MapEndpoints(api)
	NewInvitationsHandler(manager, configured).MapEndpoints(api)
	NewPersonalTokensHandler(manager).MapEndpoints(api)
	NewDocumentsHandler(manager, storage, map[string]documents.PublicationFormat{"application/epub+zip": epubformat.NewFormat(), "application/pdf": pdfformat.NewFormat()}, images.NewScaler(), map[documents.MetadataSourceName]documents.PublicationFinder{documents.MetadataSourceOpenLibrary: finder}, 1<<20, configured, enqueueLookup, func(context.Context, uuid.UUID) error { return nil }).MapEndpoints(api)
	NewCatalogHandler(manager, configured, enqueueProfileLookup).MapEndpoints(api)
	NewReaderProfilesHandler(manager, configured).MapEndpoints(api)
	NewShelvesHandler(manager, configured).MapEndpoints(api)
	NewReadingsHandler(manager, configured).MapEndpoints(api)
	NewAnnotationsHandler(manager, configured).MapEndpoints(api)
	NewAnnotationCollectionsHandler(manager).MapEndpoints(api)
	NewAnnotationExportHandler(manager, storage, map[string]documents.PublicationFormat{"application/epub+zip": epubformat.NewFormat(), "application/pdf": pdfformat.NewFormat()}, "test", func() time.Time { return exportedAt }).MapEndpoints(api)
	NewSystemHandler(manager, configured, enqueueArrangement).MapEndpoints(api)
	NewServerHandler(manager, "test", configured, localSecret != "").MapEndpoints(api)
	return humatest.Wrap(t, api)
}

func expectStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, want, response.Body.String())
	}
}

func decode[T any](t *testing.T, response *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decoding %s: %v", response.Body.String(), err)
	}
	return value
}

// registerAndLogin returns the Authorization header of a new account.
func registerAndLogin(t *testing.T, api humatest.TestAPI, username string, extra map[string]any) string {
	t.Helper()
	body := map[string]any{"username": username, "password": testPassword}
	for k, v := range extra {
		body[k] = v
	}
	expectStatus(t, api.Post("/auth/register", body), http.StatusCreated)
	return login(t, api, username)
}

func login(t *testing.T, api humatest.TestAPI, username string) string {
	t.Helper()
	response := api.Post("/auth/login", map[string]any{"username": username, "password": testPassword})
	expectStatus(t, response, http.StatusOK)
	return "Authorization: Bearer " + decode[struct{ Token string }](t, response).Token
}

type userBody struct {
	Id       string
	Username string
	Role     string
}

type documentBody struct {
	Id                string
	OwnerNote         string `json:"owner_note"`
	Summaries         []summaryTextBody
	OwnerId           string `json:"owner_id"`
	Visibility        string
	Downloadable      bool
	CanDownload       bool `json:"can_download"`
	OthersMayIdentify bool `json:"others_may_identify"`
	CanIdentify       bool `json:"can_identify"`
}

type summaryTextBody struct {
	Text, About, Source string
}

type page[T any] struct {
	TotalCount int `json:"total_count"`
	Items      []T
}

func TestOperationsRequireABearerToken(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)

	tests := []struct {
		name      string
		args      []any
		challenge string
	}{
		{"no token", nil, `Bearer realm="lum"`},
		{"another scheme", []any{"Authorization: Basic bWFjaGFkbzpzZWNyZXQ="}, `Bearer realm="lum"`},
		{"forged token", []any{"Authorization: Bearer not.a.token"}, `Bearer realm="lum", error="invalid_token"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := api.Get("/documents", tt.args...)
			expectStatus(t, response, http.StatusUnauthorized)
			if got := response.Header().Get("WWW-Authenticate"); got != tt.challenge {
				t.Errorf("WWW-Authenticate = %q, want %q", got, tt.challenge)
			}
		})
	}
}

func TestTheSchemeNameIsCaseInsensitive(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	header := registerAndLogin(t, api, "machado", nil)
	lowercase := strings.Replace(header, "Bearer", "bearer", 1)

	expectStatus(t, api.Get("/users/me", lowercase), http.StatusOK)
}

func TestTheFirstAccountIsTheAdministrator(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	header := registerAndLogin(t, api, "machado", nil)

	me := decode[userBody](t, api.Get("/users/me", header))
	if me.Role != "admin" {
		t.Errorf("role = %q, want admin", me.Role)
	}
}

func TestClosedRegistrationLeavesAccountsToTheAdministrator(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)

	expectStatus(t, api.Post("/auth/register", map[string]any{"username": "capitu", "password": testPassword}), http.StatusForbidden)

	created := api.Post("/users", admin, map[string]any{"username": "capitu", "password": testPassword})
	expectStatus(t, created, http.StatusCreated)
	if role := decode[userBody](t, created).Role; role != "member" {
		t.Errorf("role = %q, want member", role)
	}
	member := login(t, api, "capitu")
	expectStatus(t, api.Post("/users", member, map[string]any{"username": "bentinho", "password": testPassword}), http.StatusForbidden)
}

func TestOpenRegistrationCreatesMembers(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	member := registerAndLogin(t, api, "capitu", nil)

	if role := decode[userBody](t, api.Get("/users/me", member)).Role; role != "member" {
		t.Errorf("role = %q, want member", role)
	}
}

func TestLoginNormalizesTheUsername(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "Machado", nil)

	login(t, api, "MACHADO")
}

func TestATokenOfADeletedAccountIsRefused(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	tokens, err := jwt.NewJwtService(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.GenerateToken("01a1551e-be8f-7d54-a1d9-deb9472d1f84")
	if err != nil {
		t.Fatal(err)
	}

	response := api.Get("/users/me", "Authorization: Bearer "+token)
	expectStatus(t, response, http.StatusUnauthorized)
	if got := response.Header().Get("WWW-Authenticate"); !strings.Contains(got, `error="invalid_token"`) {
		t.Errorf("WWW-Authenticate = %q, want an invalid_token challenge", got)
	}
}

func TestUsersSeeAccountsAsThePolicySays(t *testing.T) {
	tests := []struct {
		policy auth.UserVisibility
		// seen are the usernames capitu lists.
		seen []string
	}{
		{auth.UserVisibilityPublic, []string{"machado", "capitu", "bentinho", "escobar"}},
		{auth.UserVisibilityPrivate, []string{"capitu"}},
		{auth.UserVisibilityUserChoice, []string{"capitu", "escobar"}},
	}
	for _, tt := range tests {
		t.Run(string(tt.policy), func(t *testing.T) {
			api := newTestAPI(t, auth.RegistrationOpen, tt.policy)
			admin := registerAndLogin(t, api, "machado", nil)
			capitu := registerAndLogin(t, api, "capitu", nil)
			registerAndLogin(t, api, "bentinho", map[string]any{"profile_visibility": "private"})
			registerAndLogin(t, api, "escobar", map[string]any{"profile_visibility": "public"})

			listed := decode[page[userBody]](t, api.Get("/users", capitu))
			var usernames []string
			for _, u := range listed.Items {
				usernames = append(usernames, u.Username)
			}
			if strings.Join(usernames, ",") != strings.Join(tt.seen, ",") || listed.TotalCount != len(tt.seen) {
				t.Errorf("capitu sees %v (total %d), want %v", usernames, listed.TotalCount, tt.seen)
			}

			if all := decode[page[userBody]](t, api.Get("/users", admin)); all.TotalCount != 4 {
				t.Errorf("the administrator sees %d accounts, want 4", all.TotalCount)
			}
		})
	}
}

func TestAHiddenAccountIsNotFound(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	id := decode[userBody](t, api.Get("/users/me", bentinho)).Id

	expectStatus(t, api.Get("/users/"+id, capitu), http.StatusNotFound)
	expectStatus(t, api.Get("/users/"+id, bentinho), http.StatusOK)
}

// upload sends a minimal PDF, which is accepted but never cataloged.
func upload(t *testing.T, api humatest.TestAPI, header string, fields map[string]string) documentBody {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := form.CreateFormFile("file", "dom-casmurro.pdf")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte("%PDF-1.4\n" + fields["owner_note"] + "\n%%EOF\n"))
	form.Close()

	response := api.Post("/documents", header, "Content-Type: "+form.FormDataContentType(), &body)
	expectStatus(t, response, http.StatusCreated)
	return decode[documentBody](t, response)
}

func TestAPrivateDocumentIsSeenByItsOwnerAlone(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)

	doc := upload(t, api, capitu, map[string]string{"owner_note": "Capitu's copy"})
	if doc.Visibility != "private" {
		t.Errorf("visibility = %q, want private by default", doc.Visibility)
	}
	if me := decode[userBody](t, api.Get("/users/me", capitu)); doc.OwnerId != me.Id {
		t.Errorf("owner = %q, want the uploader %q", doc.OwnerId, me.Id)
	}

	expectStatus(t, api.Get("/documents/"+doc.Id, capitu), http.StatusOK)
	for _, other := range []string{bentinho, admin} {
		expectStatus(t, api.Get("/documents/"+doc.Id, other), http.StatusNotFound)
		expectStatus(t, api.Patch("/documents/"+doc.Id, other, map[string]any{"visibility": "public"}), http.StatusNotFound)
		if listed := decode[page[documentBody]](t, api.Get("/documents", other)); listed.TotalCount != 0 {
			t.Errorf("another user lists %d documents, want 0", listed.TotalCount)
		}
	}
}

func TestAPublicDocumentIsSeenByEveryUserButChangedByItsOwner(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"owner_note": "Capitu's copy"})

	updated := api.Patch("/documents/"+doc.Id, capitu, map[string]any{"visibility": "public", "owner_note": ""})
	expectStatus(t, updated, http.StatusOK)
	if got := decode[documentBody](t, updated); got.Visibility != "public" || got.OwnerNote != "" {
		t.Errorf("updated to %+v, want public with no description", got)
	}

	expectStatus(t, api.Get("/documents/"+doc.Id, bentinho), http.StatusOK)
	if listed := decode[page[documentBody]](t, api.Get("/documents", bentinho)); listed.TotalCount != 1 {
		t.Errorf("bentinho lists %d documents, want 1", listed.TotalCount)
	}
	expectStatus(t, api.Patch("/documents/"+doc.Id, bentinho, map[string]any{"visibility": "private"}), http.StatusForbidden)
}

func TestUploadsFollowTheDefaultVisibilitySetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	settings := api.Patch("/users/me/settings", machado, map[string]any{"default_document_visibility": "public"})
	expectStatus(t, settings, http.StatusOK)
	if got := decode[map[string]any](t, api.Get("/users/me/settings", machado)); got["default_document_visibility"] != "public" || got["profile_visibility"] != "private" {
		t.Errorf("settings = %v, want public documents and a private profile", got)
	}

	if doc := upload(t, api, machado, map[string]string{"owner_note": "default"}); doc.Visibility != "public" {
		t.Errorf("visibility = %q, want the default, public", doc.Visibility)
	}
	if doc := upload(t, api, machado, map[string]string{"owner_note": "chosen", "visibility": "private"}); doc.Visibility != "private" {
		t.Errorf("visibility = %q, want the chosen one, private", doc.Visibility)
	}
}

func TestTheInterfaceLanguageIsSavedAsACanonicalTag(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	language := func(response *httptest.ResponseRecorder) any {
		t.Helper()
		expectStatus(t, response, http.StatusOK)
		return decode[map[string]any](t, response)["interface_language"]
	}

	if got := language(api.Get("/users/me/settings", machado)); got != nil {
		t.Errorf("interface_language before a choice = %v, want none", got)
	}
	if got := language(api.Patch("/users/me/settings", machado, map[string]any{"interface_language": "PT_br"})); got != "pt-BR" {
		t.Errorf("interface_language after choosing PT_br = %v, want pt-BR", got)
	}
	expectStatus(t, api.Patch("/users/me/settings", machado, map[string]any{"interface_language": "not a language"}), http.StatusUnprocessableEntity)
	if got := language(api.Get("/users/me/settings", machado)); got != "pt-BR" {
		t.Errorf("interface_language after a refused change = %v, want pt-BR kept", got)
	}
	if got := language(api.Patch("/users/me/settings", machado, map[string]any{"interface_language": ""})); got != nil {
		t.Errorf("interface_language after leaving it to the devices = %v, want none", got)
	}
}

func TestOnlyEnteringAndDescribingTheServerNeedNoToken(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	openAPI := api.OpenAPI()

	for path, item := range openAPI.Paths {
		for _, o := range []*huma.Operation{item.Get, item.Post, item.Patch} {
			if o == nil {
				continue
			}
			public := path == "/auth/register" || path == "/auth/login" || path == "/auth/local" || path == "/auth/invitations/check" || path == "/server"
			if requiresToken(o) == public {
				t.Errorf("%s %s requires a token: %v", o.Method, path, requiresToken(o))
			}
		}
	}
}

// The upload helper stores "%PDF-1.4\n<description>\n%%EOF\n".
func TestTheOwnerDownloadsTheFile(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationClosed, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, map[string]string{"owner_note": "Dom Casmurro"})

	response := api.Get("/documents/"+doc.Id+"/file/download", machado)
	expectStatus(t, response, http.StatusOK)
	if got, want := response.Body.String(), "%PDF-1.4\nDom Casmurro\n%%EOF\n"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	header := response.Header()
	if got := header.Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q, want application/pdf", got)
	}
	if got, want := header.Get("Content-Disposition"), `attachment; filename="dom-casmurro.pdf"`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}

	etag := header.Get("ETag")
	expectStatus(t, api.Get("/documents/"+doc.Id+"/file/download", machado, "If-None-Match: "+etag), http.StatusNotModified)

	partial := api.Get("/documents/"+doc.Id+"/file/download", machado, "Range: bytes=0-7")
	expectStatus(t, partial, http.StatusPartialContent)
	if got := partial.Body.String(); got != "%PDF-1.4" {
		t.Errorf("range body = %q, want %%PDF-1.4", got)
	}
}

func TestOwnersChooseWhetherOthersDownload(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"owner_note": "Capitu's copy", "visibility": "public"})
	if !doc.Downloadable {
		t.Fatal("downloadable = false, want true by default")
	}
	download := "/documents/" + doc.Id + "/file/download"
	expectStatus(t, api.Get(download, bentinho), http.StatusOK)

	expectStatus(t, api.Patch("/documents/"+doc.Id, capitu, map[string]any{"downloadable": false}), http.StatusOK)
	expectStatus(t, api.Get(download, bentinho), http.StatusForbidden)
	expectStatus(t, api.Get(download, capitu), http.StatusOK)
	if seen := decode[documentBody](t, api.Get("/documents/"+doc.Id, bentinho)); seen.CanDownload {
		t.Error("can_download = true for another user, want false")
	}
	if seen := decode[documentBody](t, api.Get("/documents/"+doc.Id, capitu)); !seen.CanDownload {
		t.Error("can_download = false for the owner, want true")
	}

	expectStatus(t, api.Patch("/users/me/settings", capitu, map[string]any{"default_document_downloadable": false}), http.StatusOK)
	if later := upload(t, api, capitu, map[string]string{"owner_note": "later"}); later.Downloadable {
		t.Error("downloadable = true, want the owner's default, false")
	}
	if chosen := upload(t, api, capitu, map[string]string{"owner_note": "chosen", "downloadable": "true"}); !chosen.Downloadable {
		t.Error("downloadable = false, want the upload's choice, true")
	}
}

func TestAForbiddingInstanceBlocksEveryoneButTheOwner(t *testing.T) {
	api := newTestAPIWithDownload(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadForbidden)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, capitu, map[string]string{"owner_note": "Capitu's copy", "visibility": "public"})
	download := "/documents/" + doc.Id + "/file/download"

	expectStatus(t, api.Get(download, admin), http.StatusForbidden)
	expectStatus(t, api.Get(download, capitu), http.StatusOK)
}

func TestAHiddenDocumentCannotBeDownloaded(t *testing.T) {
	api := newTestAPIWithDownload(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadAllowed)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"owner_note": "Capitu's copy"})

	expectStatus(t, api.Get("/documents/"+doc.Id+"/file/download", bentinho), http.StatusNotFound)
}

func TestAttachmentCarriesTheNameInUTF8(t *testing.T) {
	tests := []struct{ name, want string }{
		{"Dom Casmurro - Machado de Assis.epub", `attachment; filename="Dom Casmurro - Machado de Assis.epub"`},
		{"Memórias Póstumas.epub", `attachment; filename="Memorias Postumas.epub"; filename*=UTF-8''Mem%C3%B3rias%20P%C3%B3stumas.epub`},
		{"Война и мир.epub", `attachment; filename="_____ _ ___.epub"; filename*=UTF-8''%D0%92%D0%BE%D0%B9%D0%BD%D0%B0%20%D0%B8%20%D0%BC%D0%B8%D1%80.epub`},
	}
	for _, tt := range tests {
		if got := attachment(tt.name); got != tt.want {
			t.Errorf("attachment(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
