package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	appdocuments "lum/internal/application/documents"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
	"lum/internal/infra/database"
	epubformat "lum/internal/infra/documents/epub"
	"lum/internal/infra/documents/filesystem"
	"lum/internal/infra/documents/images"
	pdfformat "lum/internal/infra/documents/pdf"
)

// newMCPServer serves the MCP server of the same lum as the API it returns.
func newMCPServer(t *testing.T) (humatest.TestAPI, string) {
	t.Helper()
	dir := t.TempDir()
	api := newTestAPIIn(t, dir, auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadOwnerChoice, nil)
	db, err := database.Open(filepath.Join(dir, "lum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	storage, err := filesystem.NewFilesystemStorageService(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.Close() })
	manager := uow.NewManager(db)
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadOwnerChoice)
	formats := map[string]documents.PublicationFormat{"application/epub+zip": epubformat.NewFormat(), "application/pdf": pdfformat.NewFormat()}
	enqueue := func(context.Context, uuid.UUID) error { return nil }
	mux := http.NewServeMux()
	NewMCPHandler(manager, "test",
		NewDocumentsHandler(manager, storage, formats, images.NewScaler(), nil, 1<<20, configured, enqueue, enqueue),
		NewShelvesHandler(manager, configured),
		NewReadingsHandler(manager, configured),
		NewAnnotationsHandler(manager, configured),
	).Map(mux)
	server := httptest.NewServer(Compressed(mux))
	t.Cleanup(server.Close)
	return api, server.URL
}

type withToken string

func (token withToken) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(token))
	return http.DefaultTransport.RoundTrip(r)
}

// assistant connects an MCP client with a personal token of the user's.
func assistant(t *testing.T, api humatest.TestAPI, url, user string) *mcp.ClientSession {
	t.Helper()
	secret := createPersonalToken(t, api, user, map[string]any{"label": "Claude Code"}).Secret
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint:             url + MCPPath,
		HTTPClient:           &http.Client{Transport: withToken(secret)},
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func call[T any](t *testing.T, session *mcp.ClientSession, tool string, arguments map[string]any) T {
	t.Helper()
	text, failed := answerOf(t, session, tool, arguments)
	if failed {
		t.Fatalf("%s failed: %s", tool, text)
	}
	var value T
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("decoding %s: %v", text, err)
	}
	return value
}

func answerOf(t *testing.T, session *mcp.ClientSession, tool string, arguments map[string]any) (string, bool) {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: arguments})
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	return result.Content[0].(*mcp.TextContent).Text, result.IsError
}

func expectRefusal(t *testing.T, session *mcp.ClientSession, tool string, arguments map[string]any, want string) {
	t.Helper()
	text, failed := answerOf(t, session, tool, arguments)
	if !failed || !strings.Contains(text, want) {
		t.Errorf("%s %v answered %q (failed: %v), want a refusal saying %q", tool, arguments, text, failed, want)
	}
}

func TestTheMCPServerAdmitsOnlyPersonalTokens(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	deleted := createPersonalToken(t, api, machado, map[string]any{"label": "old"})
	expectStatus(t, api.Delete("/users/me/personal-tokens/"+deleted.PersonalToken.Id, machado), http.StatusNoContent)
	expiring := createPersonalToken(t, api, machado, map[string]any{"label": "short", "expires_at": time.Now().Add(50 * time.Millisecond)})
	time.Sleep(60 * time.Millisecond)

	tests := []struct {
		name, authorization, challenge string
	}{
		{"none", "", `Bearer realm="lum"`},
		{"the interface's", strings.TrimPrefix(machado, "Authorization: "), `Bearer realm="lum", error="invalid_token"`},
		{"a deleted one", "Bearer " + deleted.Secret, `Bearer realm="lum", error="invalid_token"`},
		{"an expired one", "Bearer " + expiring.Secret, `Bearer realm="lum", error="invalid_token"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request, _ := http.NewRequest(http.MethodPost, url+MCPPath, strings.NewReader(`{}`))
			request.Header.Set("Authorization", tt.authorization)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if got := response.Header.Get("WWW-Authenticate"); response.StatusCode != http.StatusUnauthorized || got != tt.challenge {
				t.Errorf("answered %d with %q, want 401 with %q", response.StatusCode, got, tt.challenge)
			}
		})
	}
}

func TestNoAuthorizationServerIsAnnounced(t *testing.T) {
	_, url := newMCPServer(t)
	response, err := http.Get(url + "/.well-known/oauth-protected-resource/mcp")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", response.StatusCode)
	}
}

func TestTheToolsSayWhatTheyChange(t *testing.T) {
	api, url := newMCPServer(t)
	session := assistant(t, api, url, registerAndLogin(t, api, "machado", nil))

	listed, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var reading, writing []string
	for _, tool := range listed.Tools {
		if tool.Annotations.ReadOnlyHint {
			reading = append(reading, tool.Name)
			continue
		}
		writing = append(writing, tool.Name)
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
			t.Errorf("%s is announced as destructive", tool.Name)
		}
	}
	if want := []string{"get_book", "list_annotations", "list_chapters", "list_shelves", "read_chapter", "search_books"}; !slices.Equal(reading, want) {
		t.Errorf("tools that read = %v, want %v", reading, want)
	}
	if want := []string{"add_book_to_shelf", "create_annotation", "create_shelf", "remove_book_from_shelf", "update_reading"}; !slices.Equal(writing, want) {
		t.Errorf("tools that write = %v, want %v", writing, want)
	}
}

func TestUsingATokenIsWrittenDown(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	assistant(t, api, url, machado)

	if used := personalTokensOf(t, api, machado)[0].LastUsedAt; used == nil || time.Since(*used) > time.Minute {
		t.Errorf("last used at %v, want now", used)
	}
}

func TestAnAssistantFindsAndReadsABook(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	book := uploadFile(t, api, machado, "casmurro.epub", readableEPUB(t, nil)).Id
	session := assistant(t, api, url, machado)

	found := call[searchBooksOutput](t, session, "search_books", map[string]any{"query": "casmurro", "language": "pt-BR", "status": "none"})
	if found.TotalCount != 1 || found.Books[0].Id != book || found.Books[0].Title != "Dom Casmurro" || !slices.Equal(found.Books[0].Authors, []string{"Machado de Assis"}) {
		t.Fatalf("found = %+v", found)
	}
	if none := call[searchBooksOutput](t, session, "search_books", map[string]any{"query": "quincas"}); none.TotalCount != 0 || none.Books == nil {
		t.Errorf("found = %+v, want an empty list", none)
	}

	chapters := call[listChaptersOutput](t, session, "list_chapters", map[string]any{"book_id": book})
	if chapters.TotalCount != 1 || chapters.Chapters[0].Id != "c1" || chapters.Chapters[0].Characters == 0 {
		t.Fatalf("chapters = %+v", chapters)
	}
	if past := call[listChaptersOutput](t, session, "list_chapters", map[string]any{"book_id": book, "offset": 5}); len(past.Chapters) != 0 {
		t.Errorf("chapters past the end = %+v, want none", past)
	}

	first := call[readChapterOutput](t, session, "read_chapter", map[string]any{"book_id": book, "chapter_id": "c1", "limit": 9})
	if first.Text != "Uma noite" || first.NextOffset != 9 {
		t.Errorf("first part = %+v", first)
	}
	rest := call[readChapterOutput](t, session, "read_chapter", map[string]any{"book_id": book, "chapter_id": "c1", "offset": first.NextOffset})
	if rest.Text != " destas." || rest.NextOffset != 0 || rest.Characters != 17 {
		t.Errorf("the rest = %+v", rest)
	}
}

func TestChaptersCarryTheHeadingsTheyHold(t *testing.T) {
	headings := map[string][]string{}
	gatherHeadings(headings, []appdocuments.HeadingDto{
		{Title: "Do título", UnitId: "c1", Children: []appdocuments.HeadingDto{{Title: "Do livro", UnitId: "c1"}}},
		{Title: "A denúncia", UnitId: "c2"},
	})
	if got := headings["c1"]; !slices.Equal(got, []string{"Do título", "Do livro"}) {
		t.Errorf("headings = %v", got)
	}
}

func TestAnAssistantOrganizesShelves(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	book := uploadFile(t, api, machado, "casmurro.epub", readableEPUB(t, nil)).Id
	session := assistant(t, api, url, machado)

	shelf := call[mcpShelf](t, session, "create_shelf", map[string]any{"name": "Realismo", "visibility": "public"})
	if shelf.Name != "Realismo" || shelf.Visibility != sharing.Public {
		t.Errorf("shelf = %+v", shelf)
	}
	both := map[string]any{"book_id": book, "shelf_id": shelf.Id}
	if changed := call[mcpShelf](t, session, "add_book_to_shelf", both); changed.BookCount != 1 {
		t.Errorf("shelf = %+v, want one book", changed)
	}
	if on := call[listShelvesOutput](t, session, "list_shelves", map[string]any{"book_id": book}); on.TotalCount != 1 || on.Shelves[0].Id != shelf.Id {
		t.Errorf("shelves of the book = %+v", on)
	}
	if on := call[searchBooksOutput](t, session, "search_books", map[string]any{"shelf_id": shelf.Id}); on.TotalCount != 1 {
		t.Errorf("books on the shelf = %+v", on)
	}
	if changed := call[mcpShelf](t, session, "remove_book_from_shelf", both); changed.BookCount != 0 {
		t.Errorf("shelf = %+v, want no book", changed)
	}
}

func TestAnAssistantAnnotatesAPassage(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	book := uploadFile(t, api, machado, "casmurro.epub", readableEPUB(t, nil)).Id
	session := assistant(t, api, url, machado)

	made := call[mcpAnnotation](t, session, "create_annotation", map[string]any{"book_id": book, "chapter_id": "c1", "quote": "noite  destas", "note": "A abertura"})
	if made.Quote != "noite destas" || made.Note != "A abertura" || made.Visibility != sharing.Private {
		t.Errorf("annotation = %+v", made)
	}
	kept := decode[page[struct {
		Target struct {
			Exact, Prefix, Suffix string
			Progression           float64
		}
	}]](t, api.Get("/documents/"+book+"/annotations", machado))
	if target := kept.Items[0].Target; target.Prefix != "Uma " || target.Suffix != "." || target.Progression != 4.0/17.0 {
		t.Errorf("target = %+v", target)
	}
	if listed := call[listAnnotationsOutput](t, session, "list_annotations", map[string]any{"book_id": book, "owner": "me"}); listed.TotalCount != 1 || listed.Annotations[0].Username != "machado" {
		t.Errorf("listed = %+v", listed)
	}
	expectRefusal(t, session, "create_annotation", map[string]any{"book_id": book, "chapter_id": "c1", "quote": "olhos de ressaca"}, "word for word")
}

func TestAnAssistantKeepsTheReading(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	book := uploadFile(t, api, machado, "casmurro.epub", readableEPUB(t, nil)).Id
	session := assistant(t, api, url, machado)

	updated := call[updateReadingOutput](t, session, "update_reading", map[string]any{"book_id": book, "status": "read", "rating_out_of_10": 9, "today": "1899-12-31"})
	if *updated.Status != "read" || *updated.Rating != 9 {
		t.Errorf("reading = %+v", updated)
	}
	expectDays(t, readThroughsOf(t, api, machado, book), [2]string{"", "1899-12-31"})
	expectStatus(t, api.Put("/documents/"+book+"/reading/position", machado, map[string]any{"unit_id": "c1", "text": "Uma noite", "progression": 0, "total_progression": 0.5}), http.StatusOK)

	described := call[getBookOutput](t, session, "get_book", map[string]any{"book_id": book})
	if *described.Status != "read" || described.StoppedAtChapter != "c1" || described.StoppedAtText != "Uma noite" || described.LastReadAt == nil {
		t.Errorf("book = %+v", described)
	}
	expectRefusal(t, session, "update_reading", map[string]any{"book_id": book, "today": "ontem"}, "not a date")
}

func TestAnAssistantSeesOnlyWhatItsUserSees(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	book := uploadFile(t, api, machado, "casmurro.epub", readableEPUB(t, nil)).Id
	shelf := createShelf(t, api, machado, map[string]any{"name": "Realismo", "visibility": "public"}).Id
	own := uploadFile(t, api, capitu, "casmurro.epub", readableEPUB(t, nil)).Id
	owner, other := assistant(t, api, url, machado), assistant(t, api, url, capitu)

	if seen := call[searchBooksOutput](t, other, "search_books", nil); seen.TotalCount != 1 || seen.Books[0].Id != own {
		t.Errorf("capitu's assistant sees %+v, want only her own book", seen)
	}
	if seen := call[searchBooksOutput](t, owner, "search_books", nil); seen.TotalCount != 1 || seen.Books[0].Id != book {
		t.Errorf("machado's assistant sees %+v, want only his own book", seen)
	}
	hidden := map[string]any{"book_id": book, "chapter_id": "c1", "quote": "noite", "shelf_id": shelf}
	for tool, arguments := range map[string][]string{
		"get_book":               {"book_id"},
		"list_chapters":          {"book_id"},
		"read_chapter":           {"book_id", "chapter_id"},
		"list_annotations":       {"book_id"},
		"create_annotation":      {"book_id", "chapter_id", "quote"},
		"update_reading":         {"book_id"},
		"add_book_to_shelf":      {"book_id", "shelf_id"},
		"remove_book_from_shelf": {"book_id", "shelf_id"},
	} {
		given := map[string]any{}
		for _, name := range arguments {
			given[name] = hidden[name]
		}
		text, failed := answerOf(t, other, tool, given)
		if !failed || strings.Contains(text, "Internal") {
			t.Errorf("%s on another user's answered %q (failed: %v), want a refusal", tool, text, failed)
		}
	}
}

func TestToolsExplainWhatTheyCannotTake(t *testing.T) {
	api, url := newMCPServer(t)
	session := assistant(t, api, url, registerAndLogin(t, api, "machado", nil))
	unknown := "01a1551e-be8f-7d54-a1d9-deb9472d1f84"

	for _, tool := range []string{"get_book", "list_chapters", "list_annotations", "update_reading"} {
		expectRefusal(t, session, tool, map[string]any{"book_id": "casmurro"}, "book_id is not an id")
		expectRefusal(t, session, tool, map[string]any{"book_id": unknown}, "not found")
	}
	for _, tool := range []string{"add_book_to_shelf", "remove_book_from_shelf"} {
		expectRefusal(t, session, tool, map[string]any{"book_id": "x", "shelf_id": unknown}, "book_id is not an id")
		expectRefusal(t, session, tool, map[string]any{"book_id": unknown, "shelf_id": "x"}, "shelf_id is not an id")
		expectRefusal(t, session, tool, map[string]any{"book_id": unknown, "shelf_id": unknown}, "Shelf not found")
	}
	expectRefusal(t, session, "read_chapter", map[string]any{"book_id": "x", "chapter_id": "c1"}, "book_id is not an id")
	expectRefusal(t, session, "create_annotation", map[string]any{"book_id": "x", "chapter_id": "c1", "quote": "a"}, "book_id is not an id")
	expectRefusal(t, session, "search_books", map[string]any{"shelf_id": "x"}, "shelf_id is not an id")
	expectRefusal(t, session, "search_books", map[string]any{"limit": 1000}, "maximum")
	expectRefusal(t, session, "search_books", map[string]any{"status": "lost"}, "enum")
	expectRefusal(t, session, "list_shelves", map[string]any{"book_id": "x"}, "book_id is not an id")
}

func TestAPDFHasNoTextToRead(t *testing.T) {
	api, url := newMCPServer(t)
	machado := registerAndLogin(t, api, "machado", nil)
	book := uploadFile(t, api, machado, "casmurro.pdf", pdfOf(
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 400] >>`,
	)).Id
	session := assistant(t, api, url, machado)

	expectRefusal(t, session, "read_chapter", map[string]any{"book_id": book, "chapter_id": "1"}, "cannot take the text")
}

func TestAPanicInACallIsAnswered(t *testing.T) {
	_, err := recovered(func(context.Context, string, mcp.Request) (mcp.Result, error) {
		panic("broken")
	})(t.Context(), "tools/call", nil)
	if err == nil || strings.Contains(err.Error(), "broken") {
		t.Errorf("error = %v, want one that hides the cause", err)
	}
}
