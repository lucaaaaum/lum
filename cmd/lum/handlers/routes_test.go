package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"lum/ent"
	"lum/internal/infra/database"
)

func TestErrorsMapToHTTPStatuses(t *testing.T) {
	ctx := context.Background()
	client := openClient(t)
	if _, err := client.User.Create().SetUsername("machado").Save(ctx); err != nil {
		t.Fatal(err)
	}
	_, notFound := client.User.Get(ctx, uuid.New())
	_, invalid := client.User.Create().SetUsername(strings.Repeat("a", 101)).Save(ctx)
	_, duplicate := client.User.Create().SetUsername("machado").Save(ctx)
	_, orphan := client.Document.Create().SetFileID(uuid.New()).Save(ctx)

	tests := []struct {
		name string
		err  error
		want int
	}{
		{"status error", huma.Error403Forbidden("no"), http.StatusForbidden},
		{"not found", notFound, http.StatusNotFound},
		{"validation", invalid, http.StatusUnprocessableEntity},
		{"unique constraint", duplicate, http.StatusConflict},
		{"missing referenced row", orphan, http.StatusUnprocessableEntity},
		{"a client that left", fmt.Errorf("begin: %w", context.Canceled), statusClientClosedRequest},
		{"anything else", errors.New("the disk is gone"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var status huma.StatusError
			if !errors.As(toStatusError(tt.err), &status) || status.GetStatus() != tt.want {
				t.Errorf("toStatusError(%v) = %v, want status %d", tt.err, status, tt.want)
			}
		})
	}
}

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
