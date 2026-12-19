package config

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"time"

	"charm.land/log/v2"

	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(env(map[string]string{"LUM_JWT_SECRET": testSecret}), files(nil))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		Addr:             defaultAddr,
		DBPath:           defaultDBPath,
		DataDir:          defaultDataDir,
		JWTSecret:        testSecret,
		JWTTTL:           defaultJWTTTL,
		LogLevel:         defaultLogLevel,
		MaxUploadSize:    defaultMaxUploadSize,
		MetadataSources:  []string{"openlibrary"},
		Registration:     auth.RegistrationClosed,
		UserVisibility:   auth.UserVisibilityUserChoice,
		DocumentDownload: sharing.DownloadOwnerChoice,
		LibraryLayout:    documents.LibraryOrganized,
		LibraryTemplate:  documents.DefaultPathTemplate(),
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func env(vars map[string]string) func(string) string {
	return func(name string) string {
		return vars[name]
	}
}

func files(contents map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		c, ok := contents[path]
		if !ok {
			return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}
		return []byte(c), nil
	}
}

func TestLoadOverrides(t *testing.T) {
	template, err := documents.ParsePathTemplate("{author}/{year} - {title}")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := load(env(map[string]string{
		"LUM_ADDR":              "127.0.0.1:9000",
		"LUM_DB_PATH":           "/var/lib/lum/lum.db",
		"LUM_DATA_DIR":          "/var/lib/lum/data",
		"LUM_JWT_SECRET":        testSecret,
		"LUM_JWT_TTL":           "90m",
		"LUM_LOG_LEVEL":         "DEBUG",
		"LUM_MAX_UPLOAD_SIZE":   "1048576",
		"LUM_METADATA_SOURCES":  " OpenLibrary , openlibrary",
		"LUM_REGISTRATION":      "Open",
		"LUM_USER_VISIBILITY":   "public",
		"LUM_DOCUMENT_DOWNLOAD": "Forbidden",
		"LUM_LIBRARY_LAYOUT":    "Fixed",
		"LUM_LIBRARY_TEMPLATE":  "{author}/{year} - {title}",
	}), files(nil))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		Addr:             "127.0.0.1:9000",
		DBPath:           "/var/lib/lum/lum.db",
		DataDir:          "/var/lib/lum/data",
		JWTSecret:        testSecret,
		JWTTTL:           90 * time.Minute,
		LogLevel:         log.DebugLevel,
		MaxUploadSize:    1 << 20,
		MetadataSources:  []string{"openlibrary"},
		Registration:     auth.RegistrationOpen,
		UserVisibility:   auth.UserVisibilityPublic,
		DocumentDownload: sharing.DownloadForbidden,
		LibraryLayout:    documents.LibraryFixed,
		LibraryTemplate:  template,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadSecretFromFile(t *testing.T) {
	cfg, err := load(
		env(map[string]string{"LUM_JWT_SECRET_FILE": "/run/secrets/jwt"}),
		files(map[string]string{"/run/secrets/jwt": testSecret + "\n"}),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.JWTSecret != testSecret {
		t.Errorf("JWTSecret = %q, want %q", cfg.JWTSecret, testSecret)
	}
}

func TestLoadSecretFileMissing(t *testing.T) {
	_, err := load(env(map[string]string{"LUM_JWT_SECRET_FILE": "/run/secrets/jwt"}), files(nil))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestLoadTurnsMetadataSourcesOff(t *testing.T) {
	cfg, err := load(env(map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_METADATA_SOURCES": "none"}), files(nil))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cfg.MetadataSources) != 0 {
		t.Errorf("MetadataSources = %v, want none", cfg.MetadataSources)
	}
}

func TestLoadRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name  string
		vars  map[string]string
		files map[string]string
		want  string
	}{
		{
			name: "missing secret",
			vars: map[string]string{},
			want: "LUM_JWT_SECRET or LUM_JWT_SECRET_FILE is required",
		},
		{
			name: "empty secret",
			vars: map[string]string{"LUM_JWT_SECRET": ""},
			want: "LUM_JWT_SECRET or LUM_JWT_SECRET_FILE is required",
		},
		{
			name:  "empty secret file",
			vars:  map[string]string{"LUM_JWT_SECRET_FILE": "/run/secrets/jwt"},
			files: map[string]string{"/run/secrets/jwt": "\n"},
			want:  "is empty",
		},
		{
			name: "secret and secret file",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_JWT_SECRET_FILE": "/run/secrets/jwt"},
			want: "both set",
		},
		{
			name: "unparsable ttl",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_JWT_TTL": "one day"},
			want: "LUM_JWT_TTL",
		},
		{
			name: "non-positive ttl",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_JWT_TTL": "-1h"},
			want: "LUM_JWT_TTL must be positive",
		},
		{
			name: "unknown log level",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_LOG_LEVEL": "verbose"},
			want: "LUM_LOG_LEVEL",
		},
		{
			name: "unparsable max upload size",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_MAX_UPLOAD_SIZE": "512MiB"},
			want: "LUM_MAX_UPLOAD_SIZE",
		},
		{
			name: "non-positive max upload size",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_MAX_UPLOAD_SIZE": "0"},
			want: "LUM_MAX_UPLOAD_SIZE must be positive",
		},
		{
			name: "unknown metadata source",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_METADATA_SOURCES": "openlibrary,goodreads"},
			want: "LUM_METADATA_SOURCES: unknown source \"goodreads\"",
		},
		{
			name: "unknown registration",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_REGISTRATION": "invite"},
			want: "LUM_REGISTRATION: unknown value \"invite\"",
		},
		{
			name: "unknown user visibility",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_USER_VISIBILITY": "friends"},
			want: "LUM_USER_VISIBILITY: unknown value \"friends\"",
		},
		{
			name: "unknown document download policy",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_DOCUMENT_DOWNLOAD": "admin_only"},
			want: "LUM_DOCUMENT_DOWNLOAD: unknown value \"admin_only\"",
		},
		{
			name: "unknown library layout",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_LIBRARY_LAYOUT": "by_author"},
			want: "LUM_LIBRARY_LAYOUT: unknown value \"by_author\"",
		},
		{
			name: "invalid library template",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_LIBRARY_TEMPLATE": "{author}/{isbn13}"},
			want: "LUM_LIBRARY_TEMPLATE: the path template \"{author}/{isbn13}\": unknown field {isbn13}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load(env(tt.vars), files(tt.files))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadReportsAllErrors(t *testing.T) {
	_, err := load(env(map[string]string{"LUM_JWT_TTL": "0s", "LUM_LOG_LEVEL": "verbose"}), files(nil))
	if err == nil {
		t.Fatal("load succeeded, want an error")
	}
	for _, want := range []string{"LUM_JWT_SECRET", "LUM_JWT_TTL", "LUM_LOG_LEVEL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to mention %s", err, want)
		}
	}
}
