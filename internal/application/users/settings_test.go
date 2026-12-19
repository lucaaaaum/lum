package users

import (
	"context"
	"testing"

	"lum/ent"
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
			return UpdateSettings(ctx, client, machado.ID, changes)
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
