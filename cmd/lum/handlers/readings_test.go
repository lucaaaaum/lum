package handlers

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
)

type readingBody struct {
	Status     string
	Rating     int
	Visibility string
	Position   *struct {
		UnitId           string `json:"unit_id"`
		Cfi              string
		Text             string
		Progression      float64
		TotalProgression float64 `json:"total_progression"`
	}
	LastReadAt *time.Time `json:"last_read_at"`
}

type readingSummaryBody struct {
	Status           string
	Rating           int
	TotalProgression float64 `json:"total_progression"`
}

type otherReadingBody struct {
	User struct {
		Username string
	}
	Reading readingSummaryBody
}

func readingOf(documentId string) string {
	return "/documents/" + documentId + "/reading"
}

func position(unitId string, progression, total float64) map[string]any {
	return map[string]any{
		"unit_id":           unitId,
		"cfi":               "/4/2/10/1:120",
		"text":              "Capitu tinha olhos de cigana",
		"progression":       progression,
		"total_progression": total,
	}
}

func TestAReadingFollowsWhereTheUserStopped(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, map[string]string{"description": "Dom Casmurro"})

	unread := decode[readingBody](t, api.Get(readingOf(doc.Id), machado))
	if unread.Status != "" || unread.Rating != 0 || unread.Visibility != "private" || unread.Position != nil || unread.LastReadAt != nil {
		t.Errorf("reading of an unread document = %+v, want nothing read and private", unread)
	}

	opened := api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-32", 0.4273, 0.31))
	expectStatus(t, opened, http.StatusOK)
	saved := decode[readingBody](t, opened)
	if saved.Status != "reading" || saved.Position == nil || saved.Position.UnitId != "chapter-32" || saved.Position.Cfi != "/4/2/10/1:120" || saved.Position.Progression != 0.4273 || saved.LastReadAt == nil {
		t.Errorf("reading after opening = %+v, want the position saved and the book being read", saved)
	}

	expectStatus(t, api.Put(readingOf(doc.Id)+"/position", machado, map[string]any{"unit_id": "chapter-148", "progression": 0.9, "total_progression": 1}), http.StatusOK)
	reread := decode[readingBody](t, api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-1", 0, 0.01)))
	if reread.Status != "read" {
		t.Errorf("status after reaching the end and opening it again = %q, want read", reread.Status)
	}
	if reread.Position.Text != "Capitu tinha olhos de cigana" {
		t.Errorf("text = %q, want the passage saved again", reread.Position.Text)
	}

	listed := decode[page[struct{ Reading *readingSummaryBody }]](t, api.Get("/documents", machado))
	if got := listed.Items[0].Reading; got == nil || got.Status != "read" || got.TotalProgression != 0.01 {
		t.Errorf("document's reading = %+v, want the user's status and progress beside it", got)
	}
}

func TestAPositionWithoutItsAnchorForgetsTheOldOne(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-1", 0.5, 0.1))
	moved := decode[readingBody](t, api.Put(readingOf(doc.Id)+"/position", machado, map[string]any{"unit_id": "chapter-2", "progression": 0, "total_progression": 0.2}))
	if moved.Position.Cfi != "" || moved.Position.Text != "" {
		t.Errorf("position = %+v, want no CFI or passage from chapter 1", moved.Position)
	}
}

func TestTheUserChoosesTheStatusRatingAndVisibility(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	planned := decode[readingBody](t, api.Patch(readingOf(doc.Id), machado, map[string]any{"status": "want_to_read", "rating": 9, "visibility": "public"}))
	if planned.Status != "want_to_read" || planned.Rating != 9 || planned.Visibility != "public" || planned.Position != nil {
		t.Errorf("reading = %+v, want the choices saved before the book was opened", planned)
	}

	if opened := decode[readingBody](t, api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-1", 0, 0.01))); opened.Status != "reading" || opened.Rating != 9 {
		t.Errorf("reading after opening = %+v, want it being read, with its rating", opened)
	}

	abandoned := decode[readingBody](t, api.Patch(readingOf(doc.Id), machado, map[string]any{"status": "abandoned", "clear": []string{"rating"}}))
	if abandoned.Status != "abandoned" || abandoned.Rating != 0 || abandoned.Visibility != "public" {
		t.Errorf("reading = %+v, want it abandoned, without a rating and still public", abandoned)
	}
	if reopened := decode[readingBody](t, api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-2", 0, 0.1))); reopened.Status != "reading" || reopened.Position.UnitId != "chapter-2" {
		t.Errorf("reading after opening an abandoned book = %+v, want it taken up again where it stopped", reopened)
	}
	if cleared := decode[readingBody](t, api.Patch(readingOf(doc.Id), machado, map[string]any{"clear": []string{"status"}})); cleared.Status != "" {
		t.Errorf("status = %q, want none once cleared", cleared.Status)
	}

	expectStatus(t, api.Patch(readingOf(doc.Id), machado, map[string]any{"rating": 8, "clear": []string{"rating"}}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(readingOf(doc.Id), machado, map[string]any{"rating": 11}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-1", 0, 1.5)), http.StatusUnprocessableEntity)
}

func TestNewReadingsTakeTheUsersDefaultVisibility(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	first := upload(t, api, machado, map[string]string{"description": "Dom Casmurro"})
	second := upload(t, api, machado, map[string]string{"description": "Quincas Borba"})

	settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"default_reading_visibility": "public"}))
	if settings["default_reading_visibility"] != "public" {
		t.Errorf("settings = %v, want readings public by default", settings)
	}

	if unread := decode[readingBody](t, api.Get(readingOf(first.Id), machado)); unread.Visibility != "public" {
		t.Errorf("visibility of an unread document = %q, want the user's default", unread.Visibility)
	}
	if opened := decode[readingBody](t, api.Put(readingOf(first.Id)+"/position", machado, position("chapter-1", 0, 0.01))); opened.Visibility != "public" {
		t.Errorf("visibility once opened = %q, want the user's default", opened.Visibility)
	}
	if rated := decode[readingBody](t, api.Patch(readingOf(second.Id), machado, map[string]any{"rating": 10})); rated.Visibility != "public" {
		t.Errorf("visibility once rated = %q, want the user's default", rated.Visibility)
	}
}

func TestReadingsOfADocumentTheUserCannotSeeAreNotFound(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"description": "Capitu's copy"})

	expectStatus(t, api.Get(readingOf(doc.Id), bentinho), http.StatusNotFound)
	expectStatus(t, api.Put(readingOf(doc.Id)+"/position", bentinho, position("chapter-1", 0, 0.1)), http.StatusNotFound)
	expectStatus(t, api.Patch(readingOf(doc.Id), bentinho, map[string]any{"status": "read"}), http.StatusNotFound)
	expectStatus(t, api.Get(readingOf(doc.Id)+"s", bentinho), http.StatusNotFound)
}

func TestOthersSeeThePublicReadingsOfADocumentTheySee(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	escobar := registerAndLogin(t, api, "escobar", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public"})

	api.Put(readingOf(doc.Id)+"/position", capitu, position("chapter-32", 0.4, 0.42))
	api.Patch(readingOf(doc.Id), capitu, map[string]any{"rating": 9, "visibility": "public"})
	api.Patch(readingOf(doc.Id), escobar, map[string]any{"status": "want_to_read"})
	api.Patch(readingOf(doc.Id), bentinho, map[string]any{"status": "read", "visibility": "public"})

	response := api.Get(readingOf(doc.Id)+"s", bentinho)
	expectStatus(t, response, http.StatusOK)
	listed := decode[page[otherReadingBody]](t, response)
	if listed.TotalCount != 1 || len(listed.Items) != 1 {
		t.Fatalf("readings = %+v, want capitu's alone: escobar's is private and bentinho's is his own", listed)
	}
	got := listed.Items[0]
	if got.User.Username != "capitu" || got.Reading.Status != "reading" || got.Reading.Rating != 9 || got.Reading.TotalProgression != 0.42 {
		t.Errorf("reading = %+v, want capitu's status, rating and progress", got)
	}
	shown := decode[map[string]any](t, response)["items"].([]any)[0].(map[string]any)["reading"].(map[string]any)
	for _, private := range []string{"position", "last_read_at", "visibility"} {
		if _, ok := shown[private]; ok {
			t.Errorf("reading shows %s, which stays with its reader", private)
		}
	}
}

func TestAPrivateAccountHidesItsReadings(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPrivate)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public"})
	api.Patch(readingOf(doc.Id), capitu, map[string]any{"status": "reading", "visibility": "public"})

	if listed := decode[page[otherReadingBody]](t, api.Get(readingOf(doc.Id)+"s", bentinho)); listed.TotalCount != 0 {
		t.Errorf("readings = %+v, want none from an account bentinho cannot see", listed)
	}
}

func TestTheAdministratorKeepsEveryReadingPrivate(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public"})
	api.Patch(readingOf(doc.Id), capitu, map[string]any{"status": "reading", "visibility": "public"})

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"reading": map[string]any{"visibility": "private"}}), http.StatusOK)

	if listed := decode[page[otherReadingBody]](t, api.Get(readingOf(doc.Id)+"s", bentinho)); listed.TotalCount != 0 {
		t.Errorf("readings = %+v, want none while the instance keeps readings private", listed)
	}
	if own := decode[readingBody](t, api.Get(readingOf(doc.Id), capitu)); own.Visibility != "public" {
		t.Errorf("visibility = %q, want capitu's choice kept for when the instance allows it again", own.Visibility)
	}
	public := decode[struct{ Reading struct{ Visibility string } }](t, api.Get("/system/settings/public", bentinho))
	if public.Reading.Visibility != "private" {
		t.Errorf("public settings = %v, want readings private, so clients offer no choice", public)
	}
}

func TestAConfiguredReadingVisibilityIsLocked(t *testing.T) {
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityPublic, sharing.DownloadOwnerChoice)
	configured.Settings.ReadingVisibility = sharing.ReadingVisibilityPrivate
	configured.Locked["reading.visibility"] = true
	api := newTestAPIFor(t, t.TempDir(), configured, func(context.Context, uuid.UUID) error { return nil }, func(context.Context, documents.LibrarySettings) error { return nil })
	admin := registerAndLogin(t, api, "machado", nil)

	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"reading": map[string]any{"visibility": "user_choice"}}), http.StatusConflict)
	got := decode[struct {
		Reading struct{ Visibility setting[string] }
	}](t, api.Get("/system/settings", admin))
	if got.Reading.Visibility != (setting[string]{Value: "private", Locked: true}) {
		t.Errorf("reading visibility = %+v, want private and locked", got.Reading.Visibility)
	}
}

func TestReadingEnumTagsMatchTheirValues(t *testing.T) {
	body, _ := reflect.TypeOf(UpdateReadingRequest{}).FieldByName("Body")
	tests := []struct {
		field  string
		values []string
	}{
		{"Status", reading.Status("").Values()},
		{"Visibility", sharing.Visibility("").Values()},
		{"Clear", appdocuments.ReadingField("").Values()},
	}
	for _, tt := range tests {
		field, _ := body.Type.FieldByName(tt.field)
		if got, want := field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s enum = %q, want %q", tt.field, got, want)
		}
	}
}

func TestAUserMayKeepAnAbandonedBookAbandonedWhenOpeningIt(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"resume_abandoned_readings": false}))
	if settings["resume_abandoned_readings"] != false {
		t.Errorf("settings = %v, want abandoned books left abandoned", settings)
	}
	api.Patch(readingOf(doc.Id), machado, map[string]any{"status": "abandoned"})

	looked := decode[readingBody](t, api.Put(readingOf(doc.Id)+"/position", machado, position("chapter-3", 0.5, 0.2)))
	if looked.Status != "abandoned" || looked.Position == nil || looked.Position.UnitId != "chapter-3" {
		t.Errorf("reading = %+v, want it still abandoned, with where it stopped saved", looked)
	}
}
