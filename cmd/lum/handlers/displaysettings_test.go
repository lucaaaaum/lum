package handlers

import (
	"net/http"
	"testing"

	"lum/internal/domain/auth"
	"lum/internal/domain/display"
)

func TestKeyboardShortcutsAreUserSettings(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)

	settings := decode[map[string]any](t, api.Get("/users/me/settings", machado))
	if settings["single_key_shortcuts"] != true {
		t.Errorf("single_key_shortcuts = %v, want true by default", settings["single_key_shortcuts"])
	}
	if keys, ok := settings["shortcut_keys"].(map[string]any); !ok || len(keys) != 0 {
		t.Errorf("shortcut_keys = %v, want an empty object by default", settings["shortcut_keys"])
	}

	changed := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{
		"single_key_shortcuts": false,
		"shortcut_keys":        map[string]string{"contents": "Alt+t", "go_documents": "g d"},
	}))
	keys, _ := changed["shortcut_keys"].(map[string]any)
	if changed["single_key_shortcuts"] != false || keys["contents"] != "Alt+t" || keys["go_documents"] != "g d" {
		t.Errorf("settings = %v, want the shortcuts saved", changed)
	}

	other := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"resume_abandoned_readings": false}))
	if kept, _ := other["shortcut_keys"].(map[string]any); kept["contents"] != "Alt+t" {
		t.Errorf("shortcut_keys = %v, want them kept by a change that leaves them out", other["shortcut_keys"])
	}

	reset := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"shortcut_keys": map[string]string{}}))
	if left, _ := reset["shortcut_keys"].(map[string]any); len(left) != 0 {
		t.Errorf("shortcut_keys = %v, want every action back to its default", reset["shortcut_keys"])
	}

	for name, keys := range map[string]map[string]string{
		"not an action":       {"Contents!": "t"},
		"empty keys":          {"contents": ""},
		"a control character": {"contents": "t\n"},
	} {
		t.Run(name, func(t *testing.T) {
			response := api.Patch("/users/me/settings", machado, map[string]any{"shortcut_keys": keys})
			if response.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422", response.Code)
			}
		})
	}
}

func TestKeyboardShortcutsAreSavedWithTheFirstSettings(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	ada := registerAndLogin(t, api, "ada", nil)
	saved := decode[map[string]any](t, api.Patch("/users/me/settings", ada, map[string]any{
		"shortcut_keys": map[string]string{"help": "Shift+?"},
	}))
	if keys, _ := saved["shortcut_keys"].(map[string]any); keys["help"] != "Shift+?" || saved["single_key_shortcuts"] != true {
		t.Errorf("settings = %v, want the keys saved with every other default", saved)
	}
}

func TestMotionIsAUserSetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	if settings := decode[map[string]any](t, api.Get("/users/me/settings", machado)); settings["motion"] != "system" {
		t.Errorf("motion = %v, want system by default", settings["motion"])
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"motion": "reduce"})); settings["motion"] != "reduce" {
		t.Errorf("motion = %v, want reduce once set", settings["motion"])
	}
	if response := api.Patch("/users/me/settings", machado, map[string]any{"motion": "spin"}); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 for an unknown motion", response.Code)
	}
}

func TestThemeIsAUserSetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	if settings := decode[map[string]any](t, api.Get("/users/me/settings", machado)); settings["theme"] != "paper" {
		t.Errorf("theme = %v, want paper by default", settings["theme"])
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"theme": "desk"})); settings["theme"] != "desk" {
		t.Errorf("theme = %v, want desk once set", settings["theme"])
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"motion": "reduce"})); settings["theme"] != "desk" {
		t.Errorf("theme = %v, want it kept by a change that leaves it out", settings["theme"])
	}
	if response := api.Patch("/users/me/settings", machado, map[string]any{"theme": "wood"}); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 for an unknown theme", response.Code)
	}
}

func TestColorSchemeIsAUserSetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	if settings := decode[map[string]any](t, api.Get("/users/me/settings", machado)); settings["color_scheme"] != "system" {
		t.Errorf("color_scheme = %v, want system by default", settings["color_scheme"])
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"color_scheme": "light"})); settings["color_scheme"] != "light" {
		t.Errorf("color_scheme = %v, want light once set", settings["color_scheme"])
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"theme": "desk"})); settings["color_scheme"] != "light" {
		t.Errorf("color_scheme = %v, want it kept by a change that leaves it out", settings["color_scheme"])
	}
	if response := api.Patch("/users/me/settings", machado, map[string]any{"color_scheme": "sepia"}); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 for an unknown color scheme", response.Code)
	}
}

func TestBookViewIsAUserSetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityPublic)
	machado := registerAndLogin(t, api, "machado", nil)
	if settings := decode[map[string]any](t, api.Get("/users/me/settings", machado)); settings["book_view"] != "front" {
		t.Errorf("book_view = %v, want front by default", settings["book_view"])
	}
	for _, view := range display.BookView("").Values() {
		if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"book_view": view})); settings["book_view"] != view {
			t.Errorf("book_view = %v, want %s once set", settings["book_view"], view)
		}
	}
	if settings := decode[map[string]any](t, api.Patch("/users/me/settings", machado, map[string]any{"theme": "desk"})); settings["book_view"] != "side_perspective" {
		t.Errorf("book_view = %v, want it kept by a change that leaves it out", settings["book_view"])
	}
	if response := api.Patch("/users/me/settings", machado, map[string]any{"book_view": "below"}); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422 for an unknown view", response.Code)
	}
}
