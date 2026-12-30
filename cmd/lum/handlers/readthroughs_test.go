package handlers

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"lum/internal/domain/auth"
)

type readThroughBody struct {
	Id         string
	StartedOn  string `json:"started_on"`
	FinishedOn string `json:"finished_on"`
}

func readThroughsOf(t *testing.T, api humatest.TestAPI, header, documentId string) []readThroughBody {
	t.Helper()
	response := api.Get(readingOf(documentId)+"/read-throughs", header)
	expectStatus(t, response, http.StatusOK)
	return decode[page[readThroughBody]](t, response).Items
}

func expectDays(t *testing.T, got []readThroughBody, want ...[2]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("read-throughs = %+v, want %d", got, len(want))
	}
	for i, days := range want {
		if got[i].StartedOn != days[0] || got[i].FinishedOn != days[1] {
			t.Errorf("read-through %d = %+v, want from %q to %q", i, got[i], days[0], days[1])
		}
	}
}

func chooseStatus(t *testing.T, api humatest.TestAPI, header, documentId, status, today string) readingBody {
	t.Helper()
	response := api.Patch(readingOf(documentId), header, map[string]any{"status": status, "today": today})
	expectStatus(t, response, http.StatusOK)
	return decode[readingBody](t, response)
}

func readTo(t *testing.T, api humatest.TestAPI, header, documentId string, total float64, today string) readingBody {
	t.Helper()
	place := position("chapter-1", 0.5, total)
	place["today"] = today
	response := api.Put(readingOf(documentId)+"/position", header, place)
	expectStatus(t, response, http.StatusOK)
	return decode[readingBody](t, response)
}

func TestReadingABookStampsItsDays(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)
	expectDays(t, readThroughsOf(t, api, machado, doc.Id))

	readTo(t, api, machado, doc.Id, 0.1, "1899-12-01")
	readTo(t, api, machado, doc.Id, 0.6, "1899-12-20")
	expectDays(t, readThroughsOf(t, api, machado, doc.Id), [2]string{"1899-12-01", ""})

	readTo(t, api, machado, doc.Id, 1, "1900-01-05")
	readTo(t, api, machado, doc.Id, 0.2, "1900-02-01")
	expectDays(t, readThroughsOf(t, api, machado, doc.Id), [2]string{"1899-12-01", "1900-01-05"})
}

func TestABookReadAgainHasAReadThroughForEachTime(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)
	readTo(t, api, machado, doc.Id, 1, "1899-12-01")

	again := chooseStatus(t, api, machado, doc.Id, "reading", "1904-03-02")
	if again.Status != "reading" || again.Position != nil {
		t.Errorf("reading taken up again = %+v, want it to start from the beginning", again)
	}
	chooseStatus(t, api, machado, doc.Id, "abandoned", "1904-03-03")
	chooseStatus(t, api, machado, doc.Id, "reading", "1904-04-01")
	expectDays(t, readThroughsOf(t, api, machado, doc.Id), [2]string{"1904-03-02", ""}, [2]string{"1899-12-01", "1899-12-01"})

	chooseStatus(t, api, machado, doc.Id, "read", "1904-03-01")
	expectDays(t, readThroughsOf(t, api, machado, doc.Id), [2]string{"1904-03-02", "1904-03-02"}, [2]string{"1899-12-01", "1899-12-01"})
}

func TestABookFinishedBeforeLumKnewItHasNoStart(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)

	chooseStatus(t, api, machado, doc.Id, "want_to_read", "1899-12-01")
	chooseStatus(t, api, machado, doc.Id, "read", "1899-12-02")
	expectDays(t, readThroughsOf(t, api, machado, doc.Id), [2]string{"", "1899-12-02"})
}

func TestUndoingAStatusTakesBackItsStamp(t *testing.T) {
	undo := func(status, today string) map[string]any {
		body := map[string]any{"undo": true, "today": today}
		if status == "" {
			body["clear"] = []string{"status"}
		} else {
			body["status"] = status
		}
		return body
	}
	tests := []struct {
		name   string
		before []string
		undo   map[string]any
		status string
		want   [][2]string
	}{
		{"the end of the book", []string{"reading", "read"}, undo("reading", "1899-12-01"), "reading", [][2]string{{"1899-12-01", ""}}},
		{"read chosen by mistake", []string{"read"}, undo("", "1899-12-01"), "", nil},
		{"the start", []string{"reading"}, undo("", "1899-12-01"), "", nil},
		{"a day that is already a record", []string{"reading", "read"}, undo("reading", "1899-12-09"), "reading", [][2]string{{"1899-12-01", "1899-12-01"}}},
		{"a status that stamps nothing", []string{"reading", "abandoned"}, undo("reading", "1899-12-01"), "reading", [][2]string{{"1899-12-01", ""}}},
		{"a book with no stamp", []string{"want_to_read"}, undo("", "1899-12-01"), "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
			machado := registerAndLogin(t, api, "machado", nil)
			doc := upload(t, api, machado, nil)
			for _, status := range tt.before {
				chooseStatus(t, api, machado, doc.Id, status, "1899-12-01")
			}
			response := api.Patch(readingOf(doc.Id), machado, tt.undo)
			expectStatus(t, response, http.StatusOK)
			if got := decode[readingBody](t, response).Status; got != tt.status {
				t.Errorf("status = %q, want %q", got, tt.status)
			}
			expectDays(t, readThroughsOf(t, api, machado, doc.Id), tt.want...)
		})
	}
}

func TestTheUserCorrectsTheDaysOfAReadThrough(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	carolina := registerAndLogin(t, api, "carolina", nil)
	doc := upload(t, api, machado, nil)
	readTo(t, api, machado, doc.Id, 1, "1899-12-10")
	path := readingOf(doc.Id) + "/read-throughs/" + readThroughsOf(t, api, machado, doc.Id)[0].Id

	corrected := api.Patch(path, machado, map[string]any{"started_on": "1899-11-02"})
	expectStatus(t, corrected, http.StatusOK)
	expectDays(t, []readThroughBody{decode[readThroughBody](t, corrected)}, [2]string{"1899-11-02", "1899-12-10"})
	expectStatus(t, api.Patch(path, machado, map[string]any{"finished_on": "1899-12-24", "clear": []string{"started_on"}}), http.StatusOK)
	expectDays(t, readThroughsOf(t, api, machado, doc.Id), [2]string{"", "1899-12-24"})

	for name, body := range map[string]map[string]any{
		"started after it was finished": {"started_on": "1900-01-01"},
		"no day left":                   {"clear": []string{"finished_on"}},
		"set and cleared":               {"finished_on": "1899-12-25", "clear": []string{"finished_on"}},
		"no such day":                   {"finished_on": "1899-02-30"},
	} {
		if status := api.Patch(path, machado, body).Code; status != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", name, status)
		}
	}

	expectStatus(t, api.Patch(path, carolina, map[string]any{"finished_on": "1899-12-25"}), http.StatusNotFound)
	expectStatus(t, api.Delete(path, carolina), http.StatusNotFound)
	expectStatus(t, api.Delete(path, machado), http.StatusNoContent)
	expectStatus(t, api.Delete(path, machado), http.StatusNotFound)
	expectDays(t, readThroughsOf(t, api, machado, doc.Id))
}

func TestReadThroughsAreOnlyTheirReaders(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	carolina := registerAndLogin(t, api, "carolina", nil)
	shared := upload(t, api, machado, map[string]string{"visibility": "public"})
	private := upload(t, api, machado, map[string]string{"visibility": "private", "owner_note": "Quincas Borba"})
	readTo(t, api, machado, shared.Id, 1, "1899-12-10")
	path := readingOf(shared.Id) + "/read-throughs"

	expectDays(t, readThroughsOf(t, api, carolina, shared.Id))
	expectStatus(t, api.Delete(path+"/"+readThroughsOf(t, api, machado, shared.Id)[0].Id, carolina), http.StatusNotFound)
	expectStatus(t, api.Get(readingOf(private.Id)+"/read-throughs", carolina), http.StatusNotFound)
}

func TestADayLeftOutIsTodayInUTC(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	doc := upload(t, api, machado, nil)
	expectStatus(t, api.Patch(readingOf(doc.Id), machado, map[string]any{"status": "read"}), http.StatusOK)
	if got := readThroughsOf(t, api, machado, doc.Id); len(got) != 1 || got[0].FinishedOn == "" {
		t.Errorf("read-throughs = %+v, want one finished today", got)
	}
}
