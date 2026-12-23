package handlers

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	appannotations "lum/internal/application/annotations"
	"lum/internal/domain/annotations"
	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

type annotationBody struct {
	Id         string
	Motivation string
	Visibility string
	Body       string
	Target     struct {
		UnitId           string `json:"unit_id"`
		Cfi              string
		Exact            string
		Prefix           string
		Suffix           string
		Progression      float64
		TotalProgression float64 `json:"total_progression"`
	}
	User struct{ Username string }
}

func annotationsOf(documentId string) string {
	return "/documents/" + documentId + "/annotations"
}

func highlight(unitId string, total float64, extra map[string]any) map[string]any {
	body := map[string]any{
		"motivation": "highlighting",
		"target": map[string]any{
			"unit_id":           unitId,
			"cfi":               "/4/2,/1:13,/1:41",
			"exact":             "olhos de cigana oblíqua e dissimulada",
			"prefix":            "tinha ",
			"suffix":            ".",
			"progression":       0.4,
			"total_progression": total,
		},
	}
	for key, value := range extra {
		body[key] = value
	}
	return body
}

func bookmark(unitId string, total float64) map[string]any {
	return map[string]any{
		"motivation": "bookmarking",
		"target":     map[string]any{"unit_id": unitId, "progression": 0, "total_progression": total},
	}
}

func annotate(t *testing.T, api humatest.TestAPI, documentId, token string, body map[string]any) annotationBody {
	t.Helper()
	response := api.Post(annotationsOf(documentId), token, body)
	expectStatus(t, response, http.StatusCreated)
	return decode[annotationBody](t, response)
}

func bodiesOf(listed page[annotationBody]) []string {
	bodies := make([]string, len(listed.Items))
	for i, item := range listed.Items {
		bodies[i] = item.Body
	}
	return bodies
}

func TestAUserAnnotatesADocument(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	noted := annotate(t, api, doc.Id, machado, highlight("chapter-32", 0.3, map[string]any{"body": "  A **ressaca** começa aqui.\n"}))
	if noted.Body != "A **ressaca** começa aqui." || noted.Visibility != "private" || noted.User.Username != "machado" {
		t.Errorf("annotation = %+v, want machado's private note, trimmed", noted)
	}
	if noted.Target.Cfi != "/4/2,/1:13,/1:41" || noted.Target.Exact != "olhos de cigana oblíqua e dissimulada" || noted.Target.Prefix != "tinha " || noted.Target.Progression != 0.4 {
		t.Errorf("target = %+v, want the passage as sent", noted.Target)
	}
	marked := annotate(t, api, doc.Id, machado, bookmark("chapter-2", 0.1))

	listed := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), machado))
	if listed.TotalCount != 2 || listed.Items[0].Id != marked.Id || listed.Items[1].Id != noted.Id {
		t.Errorf("annotations = %+v, want both in the order of the book", listed)
	}

	path := annotationsOf(doc.Id) + "/" + noted.Id
	changed := decode[annotationBody](t, api.Patch(path, machado, map[string]any{"visibility": "public"}))
	if changed.Visibility != "public" || changed.Body != noted.Body {
		t.Errorf("annotation = %+v, want it public with its note kept", changed)
	}
	if cleared := decode[annotationBody](t, api.Patch(path, machado, map[string]any{"body": ""})); cleared.Body != "" || cleared.Target.Exact == "" {
		t.Errorf("annotation = %+v, want the highlight without its note", cleared)
	}

	expectStatus(t, api.Delete(path, machado), http.StatusNoContent)
	expectStatus(t, api.Delete(path, machado), http.StatusNotFound)
	if left := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), machado)); left.TotalCount != 1 {
		t.Errorf("annotations = %+v, want the bookmark alone", left)
	}
}

func TestAUserStretchesAndNarrowsTheirHighlight(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, machado, map[string]string{"visibility": "public"})
	noted := annotate(t, api, doc.Id, machado, highlight("chapter-32", 0.3, map[string]any{"body": "Os olhos", "visibility": "public"}))
	path := annotationsOf(doc.Id) + "/" + noted.Id

	stretched := map[string]any{
		"unit_id":           "chapter-32",
		"cfi":               "/4/2,/1:7,/1:41",
		"exact":             "tinha olhos de cigana oblíqua e dissimulada",
		"prefix":            "Capitu ",
		"suffix":            ". Pois",
		"progression":       0.39,
		"total_progression": 0.29,
	}
	changed := decode[annotationBody](t, api.Patch(path, machado, map[string]any{"target": stretched}))
	if changed.Target.Cfi != "/4/2,/1:7,/1:41" || changed.Target.Exact != "tinha olhos de cigana oblíqua e dissimulada" || changed.Target.Prefix != "Capitu " || changed.Target.Suffix != ". Pois" || changed.Target.Progression != 0.39 || changed.Target.TotalProgression != 0.29 {
		t.Errorf("target = %+v, want the stretched passage", changed.Target)
	}
	if changed.Body != "Os olhos" || changed.Visibility != "public" {
		t.Errorf("annotation = %+v, want its note and visibility kept", changed)
	}
	if seen := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), capitu)); seen.TotalCount != 1 || seen.Items[0].Target.Exact != changed.Target.Exact {
		t.Errorf("capitu sees %+v, want the passage as it is now", seen)
	}

	elsewhere := map[string]any{}
	for key, value := range stretched {
		elsewhere[key] = value
	}
	elsewhere["unit_id"] = "chapter-33"
	quoteless := map[string]any{"unit_id": "chapter-32", "exact": " ", "progression": 0.4, "total_progression": 0.3}
	marked := annotate(t, api, doc.Id, machado, bookmark("chapter-32", 0.3))
	for name, request := range map[string]struct {
		path string
		body map[string]any
		want int
	}{
		"a passage in another unit":     {path, map[string]any{"target": elsewhere}, http.StatusUnprocessableEntity},
		"a passage that quotes nothing": {path, map[string]any{"target": quoteless}, http.StatusUnprocessableEntity},
		"a new place for a bookmark":    {annotationsOf(doc.Id) + "/" + marked.Id, map[string]any{"target": stretched}, http.StatusUnprocessableEntity},
		"another user's highlight":      {path, map[string]any{"target": stretched}, http.StatusForbidden},
	} {
		token := machado
		if request.want == http.StatusForbidden {
			token = capitu
		}
		if response := api.Patch(request.path, token, request.body); response.Code != request.want {
			t.Errorf("%s answers %d, want %d", name, response.Code, request.want)
		}
	}
	if kept := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+"?motivation=highlighting", machado)); kept.Items[0].Target.Exact != changed.Target.Exact || kept.Items[0].Target.UnitId != "chapter-32" {
		t.Errorf("highlight = %+v, want it as it was before the refused changes", kept.Items[0].Target)
	}
}

func TestAnnotationsAreFilteredAndSorted(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, machado, map[string]string{"visibility": "public"})
	annotate(t, api, doc.Id, machado, highlight("chapter-3", 0.9, map[string]any{"body": "end"}))
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"body": "start"}))
	annotate(t, api, doc.Id, machado, bookmark("chapter-1", 0.05))
	annotate(t, api, doc.Id, capitu, highlight("chapter-2", 0.5, map[string]any{"body": "middle", "visibility": "public"}))

	tests := []struct {
		query string
		want  string
	}{
		{"", ",start,middle,end"},
		{"?sort=newest", "middle,,start,end"},
		{"?owner=me", ",start,end"},
		{"?owner=others", "middle"},
		{"?motivation=highlighting", "start,middle,end"},
		{"?motivation=bookmarking", ""},
		{"?unit_id=chapter-2&unit_id=chapter-3", "middle,end"},
		{"?limit=1&offset=1", "start"},
	}
	for _, tt := range tests {
		listed := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+tt.query, machado))
		if got := strings.Join(bodiesOf(listed), ","); got != tt.want {
			t.Errorf("annotations%s = %q, want %q", tt.query, got, tt.want)
		}
	}
}

func TestOthersSeeThePublicAnnotationsOfADocumentTheySee(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", map[string]any{"profile_visibility": "public"})
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public"})

	private := annotate(t, api, doc.Id, capitu, highlight("chapter-1", 0.1, map[string]any{"body": "private"}))
	public := annotate(t, api, doc.Id, capitu, highlight("chapter-1", 0.2, map[string]any{"body": "public", "visibility": "public"}))
	annotate(t, api, doc.Id, bentinho, highlight("chapter-1", 0.3, map[string]any{"body": "hidden account", "visibility": "public"}))

	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), bentinho))); !reflect.DeepEqual(got, []string{"public", "hidden account"}) {
		t.Errorf("bentinho sees %q, want capitu's public note and his own", got)
	}
	if got := bodiesOf(decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id)+"?owner=others", capitu))); len(got) != 0 {
		t.Errorf("capitu sees %q, want nothing from an account she cannot see", got)
	}

	expectStatus(t, api.Patch(annotationsOf(doc.Id)+"/"+public.Id, bentinho, map[string]any{"body": "mine"}), http.StatusForbidden)
	expectStatus(t, api.Delete(annotationsOf(doc.Id)+"/"+public.Id, bentinho), http.StatusForbidden)
	expectStatus(t, api.Patch(annotationsOf(doc.Id)+"/"+private.Id, bentinho, map[string]any{"body": "mine"}), http.StatusNotFound)
	expectStatus(t, api.Delete(annotationsOf(doc.Id)+"/"+private.Id, bentinho), http.StatusNotFound)

	expectStatus(t, api.Patch("/documents/"+doc.Id, capitu, map[string]any{"visibility": "private"}), http.StatusOK)
	expectStatus(t, api.Get(annotationsOf(doc.Id), bentinho), http.StatusNotFound)
	expectStatus(t, api.Post(annotationsOf(doc.Id), bentinho, highlight("chapter-1", 0.1, nil)), http.StatusNotFound)
	expectStatus(t, api.Patch(annotationsOf(doc.Id)+"/"+public.Id, bentinho, map[string]any{"body": "mine"}), http.StatusNotFound)
	expectStatus(t, api.Delete(annotationsOf(doc.Id)+"/"+public.Id, bentinho), http.StatusNotFound)
}

func TestNewHighlightsTakeTheUsersDefaultVisibility(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)
	settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"default_annotation_visibility": "public"}))
	if settings["default_annotation_visibility"] != "public" {
		t.Errorf("settings = %v, want highlights public by default", settings)
	}

	if got := annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, nil)); got.Visibility != "public" {
		t.Errorf("visibility = %q, want the user's default", got.Visibility)
	}
	if got := annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"visibility": "private"})); got.Visibility != "private" {
		t.Errorf("visibility = %q, want the one chosen", got.Visibility)
	}
	if got := annotate(t, api, doc.Id, machado, bookmark("chapter-1", 0.1)); got.Visibility != "private" {
		t.Errorf("visibility of a bookmark = %q, want private whatever the default", got.Visibility)
	}
}

func TestInvalidAnnotationsAreRefused(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	quoteless := bookmark("chapter-1", 0.1)
	quoteless["motivation"] = "highlighting"
	publicBookmark := bookmark("chapter-1", 0.1)
	publicBookmark["visibility"] = "public"
	for name, body := range map[string]map[string]any{
		"a highlight without a quote": quoteless,
		"a public bookmark":           publicBookmark,
		"a place past the book's end": highlight("chapter-1", 1.2, nil),
		"a note too long":             highlight("chapter-1", 0.1, map[string]any{"body": strings.Repeat("ã", 10001)}),
	} {
		if response := api.Post(annotationsOf(doc.Id), machado, body); response.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s answers %d, want 422", name, response.Code)
		}
	}
	annotate(t, api, doc.Id, machado, highlight("chapter-1", 0.1, map[string]any{"body": strings.Repeat("ã", 10000)}))

	marked := annotate(t, api, doc.Id, machado, bookmark("chapter-1", 0.1))
	expectStatus(t, api.Patch(annotationsOf(doc.Id)+"/"+marked.Id, machado, map[string]any{"visibility": "public"}), http.StatusUnprocessableEntity)
}

func TestTheAdministratorKeepsEveryAnnotationPrivate(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public"})
	api.Patch("/users/me/settings", capitu, map[string]any{"default_annotation_visibility": "public"})
	before := annotate(t, api, doc.Id, capitu, highlight("chapter-1", 0.1, nil))

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"annotations": map[string]any{"visibility": "private"}}), http.StatusOK)

	if listed := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), admin)); listed.TotalCount != 0 {
		t.Errorf("annotations = %+v, want none while the instance keeps them private", listed)
	}
	if own := decode[page[annotationBody]](t, api.Get(annotationsOf(doc.Id), capitu)); own.TotalCount != 1 || own.Items[0].Id != before.Id || own.Items[0].Visibility != "public" {
		t.Errorf("annotations = %+v, want capitu's choice kept for when the instance allows it again", own)
	}
	if meanwhile := annotate(t, api, doc.Id, capitu, highlight("chapter-1", 0.2, nil)); meanwhile.Visibility != "private" {
		t.Errorf("visibility = %q, want private whatever the user's default", meanwhile.Visibility)
	}
	expectStatus(t, api.Post(annotationsOf(doc.Id), capitu, highlight("chapter-1", 0.2, map[string]any{"visibility": "public"})), http.StatusUnprocessableEntity)

	public := decode[struct{ Annotations struct{ Visibility string } }](t, api.Get("/system/settings/public", capitu))
	if public.Annotations.Visibility != "private" {
		t.Errorf("public settings = %v, want annotations private, so clients offer no choice", public)
	}
}

func TestAConfiguredAnnotationVisibilityIsLocked(t *testing.T) {
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadOwnerChoice)
	configured.Settings.AnnotationVisibility = sharing.AnnotationVisibilityPrivate
	configured.Locked["annotations.visibility"] = true
	api := newTestAPIFor(t, t.TempDir(), configured, func(context.Context, uuid.UUID) error { return nil }, func(context.Context, documents.LibrarySettings) error { return nil })
	admin := registerAndLogin(t, api, "machado", nil)

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"annotations": map[string]any{"visibility": "user_choice"}}), http.StatusConflict)
	got := decode[struct {
		Annotations struct{ Visibility setting[string] }
	}](t, api.Get("/system/settings", admin))
	if got.Annotations.Visibility != (setting[string]{Value: "private", Locked: true}) {
		t.Errorf("annotation visibility = %+v, want private and locked", got.Annotations.Visibility)
	}
}

func TestAnnotationEnumTagsMatchTheirValues(t *testing.T) {
	create, _ := reflect.TypeOf(CreateAnnotationRequest{}).FieldByName("Body")
	update, _ := reflect.TypeOf(UpdateAnnotationRequest{}).FieldByName("Body")
	tests := []struct {
		of     reflect.Type
		field  string
		values []string
	}{
		{reflect.TypeOf(ListAnnotationsRequest{}), "Motivation", annotations.Motivation("").Values()},
		{reflect.TypeOf(ListAnnotationsRequest{}), "Sort", appannotations.Sort("").Values()},
		{create.Type, "Motivation", annotations.Motivation("").Values()},
		{create.Type, "Visibility", sharing.Visibility("").Values()},
		{update.Type, "Visibility", sharing.Visibility("").Values()},
		{reflect.TypeOf(appannotations.AnnotationDto{}), "Motivation", annotations.Motivation("").Values()},
		{reflect.TypeOf(appannotations.AnnotationDto{}), "Visibility", sharing.Visibility("").Values()},
	}
	for _, tt := range tests {
		field, _ := tt.of.FieldByName(tt.field)
		if got, want := field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s.%s enum = %q, want %q", tt.of.Name(), tt.field, got, want)
		}
	}
}
