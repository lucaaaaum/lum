package users

import (
	"context"
	"errors"
	"testing"

	"lum/ent"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

func TestSettingsAreSavedOnTheirFirstChange(t *testing.T) {
	manager := openManager(t)
	machado, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.User, error) {
		return client.User.Create().SetUsername("machado").Save(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	settings := func() *ent.UserSettings {
		t.Helper()
		found, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.UserSettings, error) {
			return Settings(ctx, client, machado.ID)
		})
		if err != nil {
			t.Fatalf("Settings: %v", err)
		}
		return found
	}
	update := func(changes SettingsChanges) {
		t.Helper()
		if _, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.UserSettings, error) {
			return UpdateSettings(ctx, client, machado.ID, changes, documents.DefaultReaderFetch())
		}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
	}

	if got := settings(); got.DefaultDocumentVisibility != sharing.Private || !got.DefaultDocumentDownloadable || got.ProfileVisibility != sharing.Private {
		t.Errorf("settings never saved = %+v, want every default", got)
	}

	public, notDownloadable := sharing.Public, false
	update(SettingsChanges{ProfileVisibility: &public})
	if got := settings(); got.ProfileVisibility != sharing.Public || got.DefaultDocumentVisibility != sharing.Private || !got.DefaultDocumentDownloadable {
		t.Errorf("settings after the first change = %+v, want a public profile and the other defaults", got)
	}

	update(SettingsChanges{DefaultDocumentDownloadable: &notDownloadable})
	if got := settings(); got.ProfileVisibility != sharing.Public || got.DefaultDocumentDownloadable {
		t.Errorf("settings after the second change = %+v, want the first change kept and downloads off", got)
	}
}

func TestAReaderFetchAboveTheLimitIsRefusedWhole(t *testing.T) {
	manager := openManager(t)
	limit := documents.ReaderFetch{Ahead: 10, Behind: 5}
	pages := func(n int) *int { return &n }
	public := sharing.Public
	machado, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.User, error) {
		return client.User.Create().SetUsername("machado").Save(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	update := func(changes SettingsChanges) (*ent.UserSettings, error) {
		return write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.UserSettings, error) {
			return UpdateSettings(ctx, client, machado.ID, changes, limit)
		})
	}

	if _, err := update(SettingsChanges{ProfileVisibility: &public, ReaderFetchAhead: pages(11)}); !errors.Is(err, documents.ErrAboveReaderFetchLimit) {
		t.Fatalf("UpdateSettings = %v, want ErrAboveReaderFetchLimit", err)
	}
	saved, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.UserSettings, error) {
		return Settings(ctx, client, machado.ID)
	})
	if err != nil || saved.ProfileVisibility != sharing.Private || saved.ReaderFetchAhead != nil {
		t.Errorf("settings = %+v, %v; want nothing saved from a refused change", saved, err)
	}

	saved, err = update(SettingsChanges{ReaderFetchAhead: pages(10), ReaderFetchBehind: pages(0)})
	if err != nil || *saved.ReaderFetchAhead != 10 || *saved.ReaderFetchBehind != 0 {
		t.Errorf("UpdateSettings at the limit = %+v, %v; want 10 and 0 saved", saved, err)
	}
}

func TestTheInterfaceLanguageIsChosenAndLeftToTheDevicesAgain(t *testing.T) {
	manager := openManager(t)
	language := func(tag string) *string { return &tag }
	machado, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.User, error) {
		return client.User.Create().SetUsername("machado").Save(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	update := func(changes SettingsChanges) *ent.UserSettings {
		t.Helper()
		saved, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.UserSettings, error) {
			return UpdateSettings(ctx, client, machado.ID, changes, documents.DefaultReaderFetch())
		})
		if err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
		return saved
	}

	if saved := update(SettingsChanges{InterfaceLanguage: language("")}); saved.InterfaceLanguage != nil {
		t.Errorf("first settings leaving the language to the devices = %q, want none", *saved.InterfaceLanguage)
	}
	if saved := update(SettingsChanges{InterfaceLanguage: language("pt-BR")}); saved.InterfaceLanguage == nil || *saved.InterfaceLanguage != "pt-BR" {
		t.Errorf("language after choosing pt-BR = %v, want pt-BR", saved.InterfaceLanguage)
	}
	public := sharing.Public
	if saved := update(SettingsChanges{ProfileVisibility: &public}); saved.InterfaceLanguage == nil || *saved.InterfaceLanguage != "pt-BR" {
		t.Errorf("language after another change = %v, want pt-BR kept", saved.InterfaceLanguage)
	}
	if saved := update(SettingsChanges{InterfaceLanguage: language("")}); saved.InterfaceLanguage != nil {
		t.Errorf("language after leaving it to the devices = %q, want none", *saved.InterfaceLanguage)
	}
	if dto := SettingsFromEntity(update(SettingsChanges{InterfaceLanguage: language("en")}), documents.DefaultReaderFetch()); dto.InterfaceLanguage != "en" {
		t.Errorf("SettingsDto.InterfaceLanguage = %q, want en", dto.InterfaceLanguage)
	}
}

func TestANewUserChoosingALanguageSavesIt(t *testing.T) {
	manager := openManager(t)
	machado, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.User, error) {
		return client.User.Create().SetUsername("machado").Save(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	english := "en"
	saved, err := write(t, manager, func(ctx context.Context, client *ent.Client) (*ent.UserSettings, error) {
		return UpdateSettings(ctx, client, machado.ID, SettingsChanges{InterfaceLanguage: &english}, documents.DefaultReaderFetch())
	})
	if err != nil || saved.InterfaceLanguage == nil || *saved.InterfaceLanguage != "en" {
		t.Errorf("UpdateSettings = %+v, %v; want en saved on the first change", saved, err)
	}
	if dto := SettingsFromEntity(defaultSettings(machado.ID), documents.DefaultReaderFetch()); dto.InterfaceLanguage != "" {
		t.Errorf("default SettingsDto.InterfaceLanguage = %q, want none", dto.InterfaceLanguage)
	}
}
