package handlers

import (
	"net/http"
	"testing"

	"lum/internal/domain/auth"
)

type pageTimeBody struct {
	Page       int
	Seconds    int
	LastReadAt string `json:"last_read_at"`
}

func visit(page, seconds int, startedAt string) map[string]any {
	return map[string]any{"page": page, "seconds": seconds, "started_at": startedAt}
}

func TestTheTimeOnEachPageIsTheUsersAlone(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, map[string]string{"visibility": "public"})

	recorded := api.Post(readingOf(doc.Id)+"/page-visits", capitu, map[string]any{"visits": []map[string]any{
		visit(0, 30, "1899-12-04T09:00:00-03:00"),
		visit(1, 2, "1899-12-04T09:00:30-03:00"),
		visit(0, 500, "1899-12-05T21:00:00-03:00"),
	}})
	expectStatus(t, recorded, http.StatusNoContent)
	api.Post(readingOf(doc.Id)+"/page-visits", bentinho, map[string]any{"visits": []map[string]any{visit(7, 40, "1899-12-06T10:00:00Z")}})

	response := api.Get(readingOf(doc.Id)+"/page-times", capitu)
	expectStatus(t, response, http.StatusOK)
	times := decode[struct{ Items []pageTimeBody }](t, response).Items
	if len(times) != 1 || times[0].Page != 0 || times[0].Seconds != 150 || times[0].LastReadAt != "1899-12-06T00:00:00Z" {
		t.Errorf("capitu's page times = %+v, want page 0 alone, read 150 seconds", times)
	}
	if reading := decode[readingBody](t, api.Get(readingOf(doc.Id), capitu)); reading.Status != "" {
		t.Errorf("reading after visits = %+v, want no status, which only the position moves", reading)
	}

	later := decode[struct{ Items []pageTimeBody }](t, api.Get(readingOf(doc.Id)+"/page-times?first=5&count=5", bentinho)).Items
	if len(later) != 1 || later[0].Page != 7 {
		t.Errorf("bentinho's page times from page 5 = %+v, want his page 7 alone", later)
	}
}

func TestPageVisitsAreChecked(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	doc := upload(t, api, capitu, nil)

	expectStatus(t, api.Post(readingOf(doc.Id)+"/page-visits", capitu, map[string]any{"visits": []map[string]any{}}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post(readingOf(doc.Id)+"/page-visits", capitu, map[string]any{"visits": []map[string]any{visit(-1, 30, "1899-12-04T09:00:00Z")}}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Get(readingOf(doc.Id)+"/page-times?count=1001", capitu), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post(readingOf(doc.Id)+"/page-visits", bentinho, map[string]any{"visits": []map[string]any{visit(0, 30, "1899-12-04T09:00:00Z")}}), http.StatusNotFound)
	expectStatus(t, api.Get(readingOf(doc.Id)+"/page-times", bentinho), http.StatusNotFound)
}
