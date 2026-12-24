package system

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"lum/ent"
	_ "lum/ent/runtime"
	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
	"lum/internal/infra/database"
)

func openClient(t *testing.T) *ent.Client {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lum.db")
	if err := database.Migrate(path); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { client.Close() })
	return client
}

func configured(locked ...Key) Configured {
	keys := map[Key]bool{}
	for _, key := range locked {
		keys[key] = true
	}
	return Configured{
		Settings: Settings{
			InstanceName:           "lum",
			Registration:           auth.RegistrationClosed,
			UserVisibility:         auth.UserVisibilityUserChoice,
			DocumentDownload:       sharing.DownloadOwnerChoice,
			DocumentIdentification: sharing.IdentificationOwnerChoice,
			Library:                documents.LibrarySettings{Layout: documents.LibraryOrganized, Template: documents.DefaultPathTemplate()},
			MetadataSources:        []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary},
			AgentSources:           []catalog.AgentSourceName{catalog.AgentSourceWikimedia},
			ReaderFetch:            documents.DefaultReaderFetch(),
		},
		Locked: keys,
	}
}

func pointer[T any](value T) *T {
	return &value
}

func TestWithNothingSavedTheConfiguredSettingsApply(t *testing.T) {
	client := openClient(t)
	got, err := Current(context.Background(), client, configured())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, configured().Settings) {
		t.Errorf("Current = %+v, want the configured settings", got)
	}
}

func TestSavedSettingsApplyWhereTheConfigurationLeavesThemOpen(t *testing.T) {
	ctx := context.Background()
	client := openClient(t)
	template, err := documents.ParsePathTemplate("{author}/{title}")
	if err != nil {
		t.Fatal(err)
	}

	got, err := Update(ctx, client, configured(), Changes{
		InstanceName:           pointer("Biblioteca de Itaguaí"),
		Registration:           pointer(auth.RegistrationOpen),
		UserVisibility:         pointer(auth.UserVisibilityPublic),
		DocumentDownload:       pointer(sharing.DownloadForbidden),
		DocumentIdentification: pointer(sharing.IdentificationAdmin),
		LibraryLayout:          pointer(documents.LibraryFixed),
		LibraryTemplate:        &template,
		MetadataSources:        &[]documents.MetadataSourceName{},
		AgentSources:           &[]catalog.AgentSourceName{},
		ReaderFetchAhead:       pointer(20),
		ReaderFetchBehind:      pointer(0),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	want := Settings{
		InstanceName:           "Biblioteca de Itaguaí",
		Registration:           auth.RegistrationOpen,
		UserVisibility:         auth.UserVisibilityPublic,
		DocumentDownload:       sharing.DownloadForbidden,
		DocumentIdentification: sharing.IdentificationAdmin,
		Library:                documents.LibrarySettings{Layout: documents.LibraryFixed, Template: template},
		MetadataSources:        []documents.MetadataSourceName{},
		AgentSources:           []catalog.AgentSourceName{},
		ReaderFetch:            documents.ReaderFetch{Ahead: 20, Behind: 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Update = %+v, want %+v", got, want)
	}

	got, err = Update(ctx, client, configured(), Changes{Registration: pointer(auth.RegistrationClosed)})
	if err != nil {
		t.Fatalf("second Update: %v", err)
	}
	want.Registration = auth.RegistrationClosed
	if !reflect.DeepEqual(got, want) {
		t.Errorf("second Update = %+v, want only the registration changed: %+v", got, want)
	}

	locked := configured(KeyInstanceName, KeyRegistration, KeyLibraryTemplate, KeyMetadataSources, KeyAgentSources, KeyReaderFetchAhead)
	got, err = Current(ctx, client, locked)
	if err != nil {
		t.Fatal(err)
	}
	if got.InstanceName != "lum" || got.Registration != auth.RegistrationClosed || got.Library.Template.String() != documents.DefaultPathTemplate().String() || !slices.Equal(got.MetadataSources, locked.Settings.MetadataSources) || !slices.Equal(got.AgentSources, locked.Settings.AgentSources) {
		t.Errorf("Current = %+v, want the configured values of the locked settings", got)
	}
	if got.ReaderFetch != (documents.ReaderFetch{Ahead: 10, Behind: 0}) {
		t.Errorf("reader fetch = %+v, want the configured 10 ahead, locked, and the saved 0 behind", got.ReaderFetch)
	}
	if got.Library.Layout != documents.LibraryFixed {
		t.Errorf("layout = %q, want the saved fixed, since the configuration leaves it open", got.Library.Layout)
	}
}

func TestChangesToLockedSettingsAreRefusedWhole(t *testing.T) {
	ctx := context.Background()
	client := openClient(t)
	locked := configured(KeyDocumentDownload, KeyMetadataSources)

	_, err := Update(ctx, client, locked, Changes{
		Registration:     pointer(auth.RegistrationOpen),
		DocumentDownload: pointer(sharing.DownloadAllowed),
		MetadataSources:  &[]documents.MetadataSourceName{},
	})
	var lockedErr *LockedError
	if !errors.As(err, &lockedErr) || !slices.Equal(lockedErr.Keys, []Key{KeyDocumentDownload, KeyMetadataSources}) {
		t.Fatalf("Update = %v, want a LockedError naming documents.download and metadata.sources", err)
	}
	if got, _ := Current(ctx, client, locked); got.Registration != auth.RegistrationClosed {
		t.Errorf("registration = %q, want nothing saved from a refused change", got.Registration)
	}
}

func TestMetadataSourcesAreCheckedAndKeptOnce(t *testing.T) {
	ctx := context.Background()
	client := openClient(t)

	got, err := Update(ctx, client, configured(), Changes{MetadataSources: &[]documents.MetadataSourceName{documents.MetadataSourceOpenLibrary, documents.MetadataSourceOpenLibrary}})
	if err != nil || !slices.Equal(got.MetadataSources, []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary}) {
		t.Errorf("Update = %v, %v; want openlibrary once", got.MetadataSources, err)
	}
	if _, err := Update(ctx, client, configured(), Changes{MetadataSources: &[]documents.MetadataSourceName{"goodreads"}}); !errors.Is(err, ErrUnknownMetadataSource) {
		t.Errorf("Update with an unknown source = %v, want ErrUnknownMetadataSource", err)
	}

	agents, err := Update(ctx, client, configured(), Changes{AgentSources: &[]catalog.AgentSourceName{catalog.AgentSourceWikimedia, catalog.AgentSourceWikimedia}})
	if err != nil || !slices.Equal(agents.AgentSources, []catalog.AgentSourceName{catalog.AgentSourceWikimedia}) {
		t.Errorf("Update = %v, %v; want wikimedia once", agents.AgentSources, err)
	}
	if _, err := Update(ctx, client, configured(), Changes{AgentSources: &[]catalog.AgentSourceName{"goodreads"}}); !errors.Is(err, ErrUnknownMetadataSource) {
		t.Errorf("Update with an unknown agent source = %v, want ErrUnknownMetadataSource", err)
	}
}
