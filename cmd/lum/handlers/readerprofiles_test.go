package handlers

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	appreader "lum/internal/application/reader"
	"lum/internal/domain/auth"
	"lum/internal/domain/reader"
)

type readerProfileBody struct {
	Id   string
	Name string
	Flow struct {
		Value      string
		Customized bool
	}
	WheelPaging struct {
		Value      string
		Customized bool
	} `json:"wheel_paging"`
	ColumnCount struct {
		Value      int
		Customized bool
	} `json:"column_count"`
	FontSize struct {
		Value      int
		Customized bool
	} `json:"font_size"`
	LineHeight struct {
		Value      float64
		Customized bool
	} `json:"line_height"`
	FetchAhead struct {
		Value      int
		Customized bool
	} `json:"fetch_ahead"`
	FetchBehind struct {
		Value      int
		Customized bool
	} `json:"fetch_behind"`
	NotePopups         switchSetting `json:"note_popups"`
	LinkPopups         switchSetting `json:"link_popups"`
	ExternalLinkPopups switchSetting `json:"external_link_popups"`
	AnnouncePages      switchSetting `json:"announce_pages"`
	HideInterface      switchSetting `json:"hide_interface"`
}

type switchSetting struct {
	Value      bool
	Customized bool
}

const profiles = "/users/me/reader-profiles"

func TestPopupsAreOnUntilAProfileTurnsThemOff(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	created := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Phone", "link_popups": false}))
	if !created.NotePopups.Value || created.NotePopups.Customized || created.LinkPopups.Value || !created.LinkPopups.Customized || !created.ExternalLinkPopups.Value {
		t.Errorf("profile = %+v, want every popup on but those of links, turned off by the profile", created)
	}

	changed := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{
		"note_popups": false, "external_link_popups": false, "restore": []string{"link_popups"},
	}))
	if changed.NotePopups.Value || !changed.NotePopups.Customized || !changed.LinkPopups.Value || changed.LinkPopups.Customized || changed.ExternalLinkPopups.Value {
		t.Errorf("profile after the change = %+v, want notes and external links off, links restored", changed)
	}
	expectStatus(t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"note_popups": true, "restore": []string{"note_popups"}}), http.StatusUnprocessableEntity)
}

func TestPagesAreAnnouncedUntilAProfileTurnsThemOff(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	created := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Phone"}))
	if !created.AnnouncePages.Value || created.AnnouncePages.Customized {
		t.Errorf("announce_pages = %+v, want on by default", created.AnnouncePages)
	}
	silent := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"announce_pages": false}))
	if silent.AnnouncePages.Value || !silent.AnnouncePages.Customized {
		t.Errorf("announce_pages after turning it off = %+v, want off and customized", silent.AnnouncePages)
	}
	restored := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"restore": []string{"announce_pages"}}))
	if !restored.AnnouncePages.Value || restored.AnnouncePages.Customized {
		t.Errorf("announce_pages after restoring it = %+v, want the default again", restored.AnnouncePages)
	}
}

func TestTheReaderOpensWithItsInterfaceUntilAProfileHidesIt(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	created := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Bed"}))
	if created.HideInterface.Value || created.HideInterface.Customized {
		t.Errorf("hide_interface = %+v, want off by default", created.HideInterface)
	}
	bare := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"hide_interface": true}))
	if !bare.HideInterface.Value || !bare.HideInterface.Customized {
		t.Errorf("hide_interface after turning it on = %+v, want on and customized", bare.HideInterface)
	}
	restored := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"restore": []string{"hide_interface"}}))
	if restored.HideInterface.Value || restored.HideInterface.Customized {
		t.Errorf("hide_interface after restoring it = %+v, want the default again", restored.HideInterface)
	}
	fresh := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Train", "hide_interface": true}))
	if !fresh.HideInterface.Value || !fresh.HideInterface.Customized {
		t.Errorf("hide_interface of a profile created with it = %+v, want on", fresh.HideInterface)
	}
}

func TestAProfileKeepsOnlyWhatItSetsAndTakesTheRestFromItsDefaults(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)

	created := api.Post(profiles, capitu, map[string]any{"name": "  Phone ", "flow": "scrolled"})
	expectStatus(t, created, http.StatusCreated)
	phone := decode[readerProfileBody](t, created)
	if phone.Name != "Phone" || phone.Flow.Value != "scrolled" || !phone.Flow.Customized {
		t.Errorf("phone = %+v, want the trimmed name and scrolling, set by the profile", phone)
	}
	if phone.FetchAhead.Value != 10 || phone.FetchAhead.Customized || phone.FetchBehind.Value != 5 {
		t.Errorf("phone fetches %+v and %+v, want the instance's 10 and 5, not set by the profile", phone.FetchAhead, phone.FetchBehind)
	}

	monitor := decode[readerProfileBody](t, api.Post(profiles, capitu, map[string]any{"name": "Monitor"}))
	if monitor.Flow.Value != "paged" || monitor.Flow.Customized {
		t.Errorf("monitor flow = %+v, want the System Default, pages", monitor.Flow)
	}
	expectStatus(t, api.Patch("/users/me/settings", capitu, map[string]any{"reader_fetch_ahead": 3}), http.StatusOK)
	if got := decode[readerProfileBody](t, api.Get(profiles+"/"+monitor.Id, capitu)); got.FetchAhead.Value != 3 || got.FetchAhead.Customized {
		t.Errorf("monitor fetches %+v, want the user's own 3", got.FetchAhead)
	}

	changed := decode[readerProfileBody](t, api.Patch(profiles+"/"+phone.Id, capitu, map[string]any{"fetch_ahead": 2, "restore": []string{"flow"}}))
	if changed.Flow.Value != "paged" || changed.Flow.Customized || changed.FetchAhead.Value != 2 || !changed.FetchAhead.Customized || changed.Name != "Phone" {
		t.Errorf("phone after the change = %+v, want pages restored and 2 ahead set", changed)
	}

	listed := decode[page[readerProfileBody]](t, api.Get(profiles, capitu))
	if listed.TotalCount != 2 || listed.Items[0].Name != "Monitor" || listed.Items[1].Name != "Phone" {
		t.Errorf("profiles = %+v, want Monitor and Phone, by name", listed)
	}
}

func TestProfilesRefuseWhatTheReaderCouldNotHonor(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	phone := decode[readerProfileBody](t, api.Post(profiles, capitu, map[string]any{"name": "Phone"}))

	expectStatus(t, api.Post(profiles, capitu, map[string]any{"name": "Phone"}), http.StatusConflict)
	expectStatus(t, api.Post(profiles, capitu, map[string]any{"name": "   "}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Post(profiles, capitu, map[string]any{"name": "Tablet", "fetch_ahead": 11}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(profiles+"/"+phone.Id, capitu, map[string]any{"fetch_behind": 6}), http.StatusUnprocessableEntity)
	expectStatus(t, api.Patch(profiles+"/"+phone.Id, capitu, map[string]any{"flow": "scrolled", "restore": []string{"flow"}}), http.StatusUnprocessableEntity)
	if got := decode[readerProfileBody](t, api.Get(profiles+"/"+phone.Id, capitu)); got.Flow.Customized || got.FetchBehind.Customized {
		t.Errorf("phone = %+v, want nothing saved from refused changes", got)
	}
}

func TestProfilesBelongToTheirUserAlone(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	admin := registerAndLogin(t, api, "machado", nil)
	capitu := registerAndLogin(t, api, "capitu", nil)
	phone := decode[readerProfileBody](t, api.Post(profiles, capitu, map[string]any{"name": "Phone"}))

	expectStatus(t, api.Get(profiles+"/"+phone.Id, admin), http.StatusNotFound)
	expectStatus(t, api.Patch(profiles+"/"+phone.Id, admin, map[string]any{"name": "Mine"}), http.StatusNotFound)
	expectStatus(t, api.Delete(profiles+"/"+phone.Id, admin), http.StatusNotFound)
	if listed := decode[page[readerProfileBody]](t, api.Get(profiles, admin)); listed.TotalCount != 0 {
		t.Errorf("the administrator lists %d profiles, want none of capitu's", listed.TotalCount)
	}
	expectStatus(t, api.Post(profiles, admin, map[string]any{"name": "Phone"}), http.StatusCreated)

	expectStatus(t, api.Delete(profiles+"/"+phone.Id, capitu), http.StatusNoContent)
	expectStatus(t, api.Get(profiles+"/"+phone.Id, capitu), http.StatusNotFound)
}

func TestProfileEnumTagsMatchTheirValues(t *testing.T) {
	field := func(request any, name string) reflect.StructField {
		body, _ := reflect.TypeOf(request).FieldByName("Body")
		f, _ := body.Type.FieldByName(name)
		return f
	}
	tests := []struct {
		name   string
		field  reflect.StructField
		values []string
	}{
		{"created flow", field(CreateReaderProfileRequest{}, "Flow"), reader.Flow("").Values()},
		{"changed flow", field(UpdateReaderProfileRequest{}, "Flow"), reader.Flow("").Values()},
		{"created wheel paging", field(CreateReaderProfileRequest{}, "WheelPaging"), reader.WheelPaging("").Values()},
		{"changed wheel paging", field(UpdateReaderProfileRequest{}, "WheelPaging"), reader.WheelPaging("").Values()},
		{"restored settings", field(UpdateReaderProfileRequest{}, "Restore"), appreader.Setting("").Values()},
	}
	for _, tt := range tests {
		if got, want := tt.field.Tag.Get("enum"), strings.Join(tt.values, ","); got != want {
			t.Errorf("%s enum = %q, want %q", tt.name, got, want)
		}
	}
}

func TestTheWheelTurnsForwardUntilAProfileChangesIt(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	created := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Laptop"}))
	if created.WheelPaging.Value != "forward" || created.WheelPaging.Customized {
		t.Errorf("wheel paging = %+v, want forward by default", created.WheelPaging)
	}

	changed := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"wheel_paging": "backward"}))
	if changed.WheelPaging.Value != "backward" || !changed.WheelPaging.Customized {
		t.Errorf("wheel paging after the change = %+v, want backward, set by the profile", changed.WheelPaging)
	}

	restored := decode[readerProfileBody](t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"restore": []string{"wheel_paging"}}))
	if restored.WheelPaging.Value != "forward" || restored.WheelPaging.Customized {
		t.Errorf("wheel paging after restoring it = %+v, want forward again", restored.WheelPaging)
	}
	expectStatus(t, api.Patch(profiles+"/"+created.Id, machado, map[string]any{"wheel_paging": "sideways"}), http.StatusUnprocessableEntity)
}

func TestAProfileSetsHowManyColumnsAPageShows(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	phone := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Phone"}))
	if phone.ColumnCount.Value != 2 || phone.ColumnCount.Customized {
		t.Errorf("columns = %+v, want the default, 2", phone.ColumnCount)
	}
	monitor := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Monitor", "column_count": 4}))
	if monitor.ColumnCount.Value != 4 || !monitor.ColumnCount.Customized {
		t.Errorf("columns = %+v, want 4, set by the profile", monitor.ColumnCount)
	}

	path := profiles + "/" + monitor.Id
	if changed := decode[readerProfileBody](t, api.Patch(path, machado, map[string]any{"column_count": 1})); changed.ColumnCount.Value != 1 {
		t.Errorf("columns after the change = %+v, want 1", changed.ColumnCount)
	}
	if restored := decode[readerProfileBody](t, api.Patch(path, machado, map[string]any{"restore": []string{"column_count"}})); restored.ColumnCount.Value != 2 || restored.ColumnCount.Customized {
		t.Errorf("columns after restoring them = %+v, want the default", restored.ColumnCount)
	}
	for _, invalid := range []map[string]any{
		{"column_count": 0},
		{"column_count": 5},
		{"column_count": 3, "restore": []string{"column_count"}},
	} {
		expectStatus(t, api.Patch(path, machado, invalid), http.StatusUnprocessableEntity)
	}
}

func TestAProfileSetsTheSizeOfTheTextAndOfItsLines(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)

	phone := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Phone"}))
	if phone.FontSize.Value != 100 || phone.FontSize.Customized || phone.LineHeight.Value != 1.5 || phone.LineHeight.Customized {
		t.Errorf("profile = %+v, want the default size and line height", phone)
	}
	monitor := decode[readerProfileBody](t, api.Post(profiles, machado, map[string]any{"name": "Monitor", "font_size": 400, "line_height": 1.75}))
	if monitor.FontSize.Value != 400 || !monitor.FontSize.Customized || monitor.LineHeight.Value != 1.75 || !monitor.LineHeight.Customized {
		t.Errorf("profile = %+v, want what it sets", monitor)
	}

	path := profiles + "/" + monitor.Id
	changed := decode[readerProfileBody](t, api.Patch(path, machado, map[string]any{"font_size": 120, "restore": []string{"line_height"}}))
	if changed.FontSize.Value != 120 || changed.LineHeight.Value != 1.5 || changed.LineHeight.Customized {
		t.Errorf("profile after the change = %+v, want 120%% and the line height restored", changed)
	}
	if restored := decode[readerProfileBody](t, api.Patch(path, machado, map[string]any{"restore": []string{"font_size"}})); restored.FontSize.Value != 100 || restored.FontSize.Customized {
		t.Errorf("font size after restoring it = %+v, want the default", restored.FontSize)
	}
	for _, invalid := range []map[string]any{
		{"font_size": 0},
		{"line_height": 0.9},
		{"font_size": 110, "restore": []string{"font_size"}},
		{"line_height": 2, "restore": []string{"line_height"}},
	} {
		expectStatus(t, api.Patch(path, machado, invalid), http.StatusUnprocessableEntity)
	}
}

func TestAProfileSetsTheTypographyAndColors(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	machado := registerAndLogin(t, api, "machado", nil)
	created := decode[map[string]any](t, api.Post(profiles, machado, map[string]any{"name": "Monitor"}))
	path := profiles + "/" + created["id"].(string)

	for _, setting := range []struct {
		name             string
		fallback, chosen any
		saved            any
		invalid          any
	}{
		{"typeface", "serif", "literata", "literata", "comic"},
		{"line_length", 60.0, 45, 45.0, 0},
		{"letter_spacing", 0.0, 0.12, 0.12, -0.1},
		{"word_spacing", 0.0, 0.16, 0.16, -0.1},
		{"paragraph_spacing", 0.0, 2, 2.0, -1},
		{"margin_inline", 24.0, 0, 0.0, -1},
		{"margin_block", 32.0, 500, 500.0, -1},
		{"text_align", "start", "justify", "justify", "center"},
		{"hyphenation", false, true, true, "sometimes"},
		{"palette", "paper", "custom", "custom", "neon"},
		{"text_color", "#221e19", "#FFEEDD", "#ffeedd", "red"},
		{"background_color", "#f8f2e6", "#101010", "#101010", "#fff"},
	} {
		t.Run(setting.name, func(t *testing.T) {
			expectSetting(t, created, setting.name, setting.fallback, false)
			changed := decode[map[string]any](t, api.Patch(path, machado, map[string]any{setting.name: setting.chosen}))
			expectSetting(t, changed, setting.name, setting.saved, true)
			expectStatus(t, api.Patch(path, machado, map[string]any{setting.name: setting.invalid}), http.StatusUnprocessableEntity)
			expectStatus(t, api.Patch(path, machado, map[string]any{setting.name: setting.chosen, "restore": []string{setting.name}}), http.StatusUnprocessableEntity)
			restored := decode[map[string]any](t, api.Patch(path, machado, map[string]any{"restore": []string{setting.name}}))
			expectSetting(t, restored, setting.name, setting.fallback, false)
		})
	}
}

func expectSetting(t *testing.T, profile map[string]any, name string, value any, customized bool) {
	t.Helper()
	setting := profile[name].(map[string]any)
	if setting["value"] != value || setting["customized"] != customized {
		t.Errorf("%s = %v, want %v, customized %t", name, setting, value, customized)
	}
}
