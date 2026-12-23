package handlers

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"lum/ent"
	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
	"lum/internal/infra/database"
)

type creditBody struct {
	License    string
	SourceName string `json:"source_name"`
}

type profileBody struct {
	Status   string
	Portrait *struct {
		MediaType string `json:"media_type"`
		Width     int
		Height    int
	}
	Biographies []struct {
		Language string
		Text     string
		Credit   creditBody
	}
	Quotes []struct{ Language, Text string }
}

func TestAgentProfilesAreLookedUpOnceAndServed(t *testing.T) {
	dir := t.TempDir()
	var enqueued []uuid.UUID
	api := newTestAPIWithProfiles(t, dir, configuredWith(auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice),
		func(context.Context, uuid.UUID) error { return nil },
		func(context.Context, documents.LibrarySettings) error { return nil },
		func(_ context.Context, agentId uuid.UUID) error {
			enqueued = append(enqueued, agentId)
			return nil
		})
	capitu := registerAndLogin(t, api, "capitu", nil)
	bentinho := registerAndLogin(t, api, "bentinho", nil)
	uploadEPUB(t, api, capitu, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	agents := decode[page[idBody]](t, api.Get("/agents", capitu))
	agentId := agents.Items[0].Id
	path := "/agents/" + agentId

	pending := decode[profileBody](t, api.Get(path+"/profile", capitu))
	if pending.Status != "pending" || len(enqueued) != 1 || enqueued[0].String() != agentId {
		t.Errorf("first profile = %+v, enqueued %v; want pending and one lookup of the agent", pending, enqueued)
	}
	expectStatus(t, api.Get(path+"/profile", bentinho), http.StatusNotFound)
	expectStatus(t, api.Get(path+"/portrait", capitu), http.StatusNotFound)

	client := openTestClient(t, dir)
	err := appdocuments.SaveAgentProfile(t.Context(), client, uuid.MustParse(agentId), &catalog.AgentProfile{
		Identifiers: []catalog.AgentIdentifier{{Scheme: catalog.AgentIdentifierWikidata, Value: "Q311145"}},
		Portrait:    &catalog.Portrait{MediaType: "image/jpeg", Content: []byte("jpeg"), Width: 480, Height: 600, Credit: catalog.License{Name: "Public domain"}},
		Texts: []catalog.ProfileText{
			{Kind: catalog.ProfileTextBiography, Language: "pt", Text: "Escritor brasileiro.", Credit: catalog.License{Name: "CC BY-SA 4.0", SourceName: "Wikipedia"}},
			{Kind: catalog.ProfileTextQuote, Language: "pt", Text: "Não tive filhos."},
		},
	})
	if err != nil {
		t.Fatalf("SaveAgentProfile: %v", err)
	}

	found := decode[profileBody](t, api.Get(path+"/profile", capitu))
	if found.Status != "found" ||
		found.Portrait == nil || found.Portrait.Width != 480 ||
		len(found.Biographies) != 1 || found.Biographies[0].Credit.SourceName != "Wikipedia" ||
		len(found.Quotes) != 1 || found.Quotes[0].Text != "Não tive filhos." {
		t.Errorf("profile = %+v, want what was saved", found)
	}
	if len(enqueued) != 1 {
		t.Errorf("enqueued %d lookups, want the first request's alone", len(enqueued))
	}

	portrait := api.Get(path+"/portrait", capitu)
	expectStatus(t, portrait, http.StatusOK)
	if portrait.Body.String() != "jpeg" || portrait.Header().Get("Content-Type") != "image/jpeg" || portrait.Header().Get("ETag") == "" {
		t.Errorf("portrait = %q, %v", portrait.Body.String(), portrait.Header())
	}
	cached := api.Get(path+"/portrait", capitu, "If-None-Match: "+portrait.Header().Get("ETag"))
	expectStatus(t, cached, http.StatusNotModified)
	expectStatus(t, api.Get(path+"/portrait", bentinho), http.StatusNotFound)

	identified := decode[struct {
		Identifiers []struct{ Scheme, Value string }
	}](t, api.Get(path, capitu))
	if len(identified.Identifiers) != 1 || identified.Identifiers[0].Scheme != "wikidata" || identified.Identifiers[0].Value != "Q311145" {
		t.Errorf("agent identifiers = %+v, want the Wikidata item found", identified.Identifiers)
	}

	if err := appdocuments.SaveAgentProfile(t.Context(), client, uuid.MustParse(agentId), nil); err != nil {
		t.Fatalf("SaveAgentProfile of none: %v", err)
	}
	if notFound := decode[profileBody](t, api.Get(path+"/profile", capitu)); notFound.Status != "not_found" || notFound.Portrait != nil || len(notFound.Biographies) != 0 {
		t.Errorf("profile no source knew = %+v, want not_found and nothing else", notFound)
	}
	expectStatus(t, api.Get(path+"/portrait", capitu), http.StatusNotFound)
}

func TestAgentProfilesWithLookupsOff(t *testing.T) {
	configured := configuredWith(auth.RegistrationOpen, auth.UserVisibilityUserChoice, sharing.DownloadOwnerChoice)
	configured.Settings.AgentSources = []catalog.AgentSourceName{}
	enqueued := 0
	api := newTestAPIWithProfiles(t, t.TempDir(), configured,
		func(context.Context, uuid.UUID) error { return nil },
		func(context.Context, documents.LibrarySettings) error { return nil },
		func(context.Context, uuid.UUID) error {
			enqueued++
			return nil
		})
	capitu := registerAndLogin(t, api, "capitu", nil)
	uploadEPUB(t, api, capitu, epub(t, "Dom Casmurro", "Machado de Assis", "9780000000002"))
	agentId := decode[page[idBody]](t, api.Get("/agents", capitu)).Items[0].Id

	if off := decode[profileBody](t, api.Get("/agents/"+agentId+"/profile", capitu)); off.Status != "off" || enqueued != 0 {
		t.Errorf("profile = %+v, enqueued %d; want off and no lookup", off, enqueued)
	}
}

func TestAgentSourcesAreASetting(t *testing.T) {
	api := newTestAPI(t, auth.RegistrationOpen, auth.UserVisibilityUserChoice)
	admin := registerAndLogin(t, api, "machado", nil)
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"metadata": map[string]any{"agent_sources": []string{}}}), http.StatusOK)
	got := decode[struct {
		Metadata struct {
			AgentSources struct {
				Value []string
			} `json:"agent_sources"`
		}
	}](t, api.Get("/system/settings", admin))
	if got.Metadata.AgentSources.Value == nil || len(got.Metadata.AgentSources.Value) != 0 {
		t.Errorf("agent_sources = %v, want none", got.Metadata.AgentSources.Value)
	}
	expectStatus(t, api.Patch("/system/settings", admin, map[string]any{"metadata": map[string]any{"agent_sources": []string{"goodreads"}}}), http.StatusUnprocessableEntity)
}

func openTestClient(t *testing.T, dir string) *ent.Client {
	t.Helper()
	db, err := database.Open(filepath.Join(dir, "lum.db"))
	if err != nil {
		t.Fatal(err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { client.Close() })
	return client
}
