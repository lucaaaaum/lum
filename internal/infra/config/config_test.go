package config

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"charm.land/log/v2"

	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(map[string]string{"LUM_JWT_SECRET": testSecret}), files(nil))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		InstanceName:           defaultInstanceName,
		Addr:                   defaultAddr,
		DBPath:                 defaultDBPath,
		DataDir:                defaultDataDir,
		JWTSecret:              testSecret,
		JWTTTL:                 defaultJWTTTL,
		LogLevel:               defaultLogLevel,
		MaxUploadSize:          defaultMaxUploadSize,
		MetadataSources:        []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary},
		AgentSources:           []catalog.AgentSourceName{catalog.AgentSourceOpenLibrary, catalog.AgentSourceWikimedia},
		Registration:           auth.RegistrationClosed,
		UserVisibility:         auth.UserVisibilityUserChoice,
		DocumentDownload:       sharing.DownloadOwnerChoice,
		DocumentIdentification: sharing.IdentificationOwnerChoice,
		ReadingVisibility:      sharing.ReadingVisibilityUserChoice,
		AnnotationVisibility:   sharing.AnnotationVisibilityUserChoice,
		LibraryLayout:          documents.LibraryOrganized,
		LibraryTemplate:        documents.DefaultPathTemplate(),
		ReaderFetch:            documents.DefaultReaderFetch(),
	}
	want.Given = map[string]bool{"auth.jwt_secret": true}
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
	cfg, err := Load(env(map[string]string{
		"LUM_INSTANCE_NAME":           " Biblioteca Municipal ",
		"LUM_ADDR":                    "127.0.0.1:9000",
		"LUM_DB_PATH":                 "/var/lib/lum/lum.db",
		"LUM_DATA_DIR":                "/var/lib/lum/data",
		"LUM_JWT_SECRET":              testSecret,
		"LUM_JWT_TTL":                 "90m",
		"LUM_LOG_LEVEL":               "DEBUG",
		"LUM_MAX_UPLOAD_SIZE":         "1048576",
		"LUM_METADATA_SOURCES":        " OpenLibrary , openlibrary",
		"LUM_METADATA_AGENT_SOURCES":  "none",
		"LUM_REGISTRATION":            "Open",
		"LUM_USER_VISIBILITY":         "public",
		"LUM_DOCUMENT_DOWNLOAD":       "Forbidden",
		"LUM_DOCUMENT_IDENTIFICATION": "Admin",
		"LUM_READING_VISIBILITY":      "Private",
		"LUM_ANNOTATION_VISIBILITY":   "Private",
		"LUM_LIBRARY_LAYOUT":          "Fixed",
		"LUM_LIBRARY_TEMPLATE":        "{author}/{year} - {title}",
		"LUM_READER_FETCH_AHEAD":      " 20 ",
		"LUM_READER_FETCH_BEHIND":     "0",
	}), files(nil))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		InstanceName:           "Biblioteca Municipal",
		Addr:                   "127.0.0.1:9000",
		DBPath:                 "/var/lib/lum/lum.db",
		DataDir:                "/var/lib/lum/data",
		JWTSecret:              testSecret,
		JWTTTL:                 90 * time.Minute,
		LogLevel:               log.DebugLevel,
		MaxUploadSize:          1 << 20,
		MetadataSources:        []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary},
		AgentSources:           []catalog.AgentSourceName{},
		Registration:           auth.RegistrationOpen,
		UserVisibility:         auth.UserVisibilityPublic,
		DocumentDownload:       sharing.DownloadForbidden,
		DocumentIdentification: sharing.IdentificationAdmin,
		ReadingVisibility:      sharing.ReadingVisibilityPrivate,
		AnnotationVisibility:   sharing.AnnotationVisibilityPrivate,
		LibraryLayout:          documents.LibraryFixed,
		LibraryTemplate:        template,
		ReaderFetch:            documents.ReaderFetch{Ahead: 20, Behind: 0},
	}
	want.Given = everyKeyBut("auth.jwt_secret_file")
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadSecretFromFile(t *testing.T) {
	cfg, err := Load(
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
	_, err := Load(env(map[string]string{"LUM_JWT_SECRET_FILE": "/run/secrets/jwt"}), files(nil))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestLoadTurnsMetadataSourcesOff(t *testing.T) {
	cfg, err := Load(env(map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_METADATA_SOURCES": "none"}), files(nil))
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
			name: "blank instance name",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_INSTANCE_NAME": "  "},
			want: "LUM_INSTANCE_NAME is blank",
		},
		{
			name: "long instance name",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_INSTANCE_NAME": strings.Repeat("a", 101)},
			want: "LUM_INSTANCE_NAME is longer than 100 characters",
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
			name: "unknown agent source",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_METADATA_AGENT_SOURCES": "wikimedia,goodreads"},
			want: "LUM_METADATA_AGENT_SOURCES: unknown source \"goodreads\"",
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
			name: "unknown document identification policy",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_DOCUMENT_IDENTIFICATION": "nobody"},
			want: "LUM_DOCUMENT_IDENTIFICATION: unknown value \"nobody\"",
		},
		{
			name: "unknown document download policy",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_DOCUMENT_DOWNLOAD": "admin_only"},
			want: "LUM_DOCUMENT_DOWNLOAD: unknown value \"admin_only\"",
		},
		{
			name: "unknown reading visibility",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_READING_VISIBILITY": "public"},
			want: "LUM_READING_VISIBILITY: unknown value \"public\"",
		},
		{
			name: "unknown annotation visibility",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_ANNOTATION_VISIBILITY": "public"},
			want: "LUM_ANNOTATION_VISIBILITY: unknown value \"public\"",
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
		{
			name: "reader fetch that is no number",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_READER_FETCH_AHEAD": "ten"},
			want: "LUM_READER_FETCH_AHEAD: strconv.Atoi",
		},
		{
			name: "negative reader fetch",
			vars: map[string]string{"LUM_JWT_SECRET": testSecret, "LUM_READER_FETCH_BEHIND": "-1"},
			want: "LUM_READER_FETCH_BEHIND must not be negative",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(env(tt.vars), files(tt.files))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadReportsAllErrors(t *testing.T) {
	_, err := Load(env(map[string]string{"LUM_JWT_TTL": "0s", "LUM_LOG_LEVEL": "verbose"}), files(nil))
	if err == nil {
		t.Fatal("load succeeded, want an error")
	}
	for _, want := range []string{"LUM_JWT_SECRET", "LUM_JWT_TTL", "LUM_LOG_LEVEL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to mention %s", err, want)
		}
	}
}

const fullFile = `
log_level = "debug"

[instance]
name = "Biblioteca de Itaguaí"

[server]
addr = "127.0.0.1:9000"
max_upload_size = 1048576

[database]
path = "lum.db"

[storage]
data_dir = "/srv/lum/data"

[auth]
jwt_secret_file = "jwt"
jwt_ttl = "90m"
registration = "open"
user_visibility = "public"

[documents]
download = "forbidden"
identification = "admin"

[reading]
visibility = "private"

[annotations]
visibility = "private"

[library]
layout = "fixed"
template = "{author}/{year} - {title}"

[metadata]
sources = ["openlibrary"]
agent_sources = ["wikimedia"]

[reader]
fetch_ahead = 30
fetch_behind = 2
`

func TestLoadFromFile(t *testing.T) {
	template, err := documents.ParsePathTemplate("{author}/{year} - {title}")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(env(nil), files(map[string]string{
		"/etc/lum/lum.toml": fullFile,
		"/etc/lum/jwt":      testSecret + "\n",
	}))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := Config{
		File:                   "/etc/lum/lum.toml",
		InstanceName:           "Biblioteca de Itaguaí",
		Addr:                   "127.0.0.1:9000",
		DBPath:                 "/etc/lum/lum.db",
		DataDir:                "/srv/lum/data",
		JWTSecret:              testSecret,
		JWTTTL:                 90 * time.Minute,
		LogLevel:               log.DebugLevel,
		MaxUploadSize:          1 << 20,
		MetadataSources:        []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary},
		AgentSources:           []catalog.AgentSourceName{catalog.AgentSourceWikimedia},
		Registration:           auth.RegistrationOpen,
		UserVisibility:         auth.UserVisibilityPublic,
		DocumentDownload:       sharing.DownloadForbidden,
		DocumentIdentification: sharing.IdentificationAdmin,
		ReadingVisibility:      sharing.ReadingVisibilityPrivate,
		AnnotationVisibility:   sharing.AnnotationVisibilityPrivate,
		LibraryLayout:          documents.LibraryFixed,
		LibraryTemplate:        template,
		ReaderFetch:            documents.ReaderFetch{Ahead: 30, Behind: 2},
	}
	want.Given = everyKeyBut("auth.jwt_secret")
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadEnvironmentOverridesFile(t *testing.T) {
	cfg, err := Load(
		env(map[string]string{"LUM_ADDR": ":9090", "LUM_DB_PATH": "other.db", "LUM_JWT_SECRET": testSecret}),
		files(map[string]string{"lum.toml": "[server]\naddr = \":7000\"\n[database]\npath = \"lum.db\"\n[auth]\njwt_secret_file = \"missing\"\nregistration = \"open\"\n"}),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Addr != ":9090" || cfg.DBPath != "other.db" || cfg.JWTSecret != testSecret {
		t.Errorf("Addr, DBPath, JWTSecret = %q, %q, %q, want the environment's", cfg.Addr, cfg.DBPath, cfg.JWTSecret)
	}
	if cfg.Registration != auth.RegistrationOpen {
		t.Errorf("Registration = %q, want the file's %q", cfg.Registration, auth.RegistrationOpen)
	}
}

func TestLoadSecretFromFileSetting(t *testing.T) {
	cfg, err := Load(env(nil), files(map[string]string{"lum.toml": "[auth]\njwt_secret = \"" + testSecret + "\"\n"}))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.JWTSecret != testSecret {
		t.Errorf("JWTSecret = %q, want %q", cfg.JWTSecret, testSecret)
	}
}

func TestLoadTurnsMetadataSourcesOffFromFile(t *testing.T) {
	cfg, err := Load(
		env(map[string]string{"LUM_JWT_SECRET": testSecret}),
		files(map[string]string{"lum.toml": "[metadata]\nsources = []\n"}),
	)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cfg.MetadataSources) != 0 {
		t.Errorf("MetadataSources = %v, want none", cfg.MetadataSources)
	}
}

func TestLoadFindsFile(t *testing.T) {
	tests := []struct {
		name  string
		vars  map[string]string
		files []string
		want  string
	}{
		{
			name:  "named by the environment",
			vars:  map[string]string{"LUM_CONFIG_FILE": "/srv/lum.toml"},
			files: []string{"/srv/lum.toml", "lum.toml"},
			want:  "/srv/lum.toml",
		},
		{
			name:  "working directory first",
			vars:  map[string]string{"XDG_CONFIG_HOME": "/xdg", "HOME": "/home/ada"},
			files: []string{"lum.toml", "/xdg/lum/lum.toml", "/home/ada/.config/lum/lum.toml", "/etc/lum/lum.toml"},
			want:  "lum.toml",
		},
		{
			name:  "XDG_CONFIG_HOME before the home directory",
			vars:  map[string]string{"XDG_CONFIG_HOME": "/xdg", "HOME": "/home/ada"},
			files: []string{"/xdg/lum/lum.toml", "/home/ada/.config/lum/lum.toml", "/etc/lum/lum.toml"},
			want:  "/xdg/lum/lum.toml",
		},
		{
			name:  "home directory even when XDG_CONFIG_HOME is elsewhere",
			vars:  map[string]string{"XDG_CONFIG_HOME": "/xdg", "HOME": "/home/ada"},
			files: []string{"/home/ada/.config/lum/lum.toml", "/etc/lum/lum.toml"},
			want:  "/home/ada/.config/lum/lum.toml",
		},
		{
			name:  "relative XDG_CONFIG_HOME ignored",
			vars:  map[string]string{"XDG_CONFIG_HOME": "xdg"},
			files: []string{"xdg/lum/lum.toml", "/etc/lum/lum.toml"},
			want:  "/etc/lum/lum.toml",
		},
		{
			name: "none",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vars := map[string]string{"LUM_JWT_SECRET": testSecret}
			maps.Copy(vars, tt.vars)
			contents := map[string]string{}
			for _, path := range tt.files {
				contents[path] = ""
			}
			cfg, err := Load(env(vars), files(contents))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if cfg.File != tt.want {
				t.Errorf("File = %q, want %q", cfg.File, tt.want)
			}
		})
	}
}

func TestLoadRejectsInvalidFiles(t *testing.T) {
	tests := []struct {
		name    string
		vars    map[string]string
		content string
		want    string
	}{
		{
			name: "missing named file",
			vars: map[string]string{"LUM_CONFIG_FILE": "/srv/lum.toml"},
			want: "LUM_CONFIG_FILE: open /srv/lum.toml",
		},
		{
			name:    "not TOML",
			content: "addr: 8080",
			want:    "lum.toml: toml:",
		},
		{
			name:    "unknown setting",
			content: "[sever]\naddr = \":8080\"\n",
			want:    `lum.toml: unknown setting "sever.addr"`,
		},
		{
			name:    "string for an integer",
			content: "[server]\nmax_upload_size = \"512MiB\"\n",
			want:    "lum.toml: server.max_upload_size: want an integer",
		},
		{
			name:    "integer for a string",
			content: "[server]\naddr = 8080\n",
			want:    "lum.toml: server.addr: want a string",
		},
		{
			name:    "string for a list",
			content: "[metadata]\nsources = \"openlibrary\"\n",
			want:    "lum.toml: metadata.sources: want a list of strings",
		},
		{
			name:    "invalid value",
			content: "[auth]\njwt_ttl = \"-1h\"\n",
			want:    "lum.toml: auth.jwt_ttl must be positive",
		},
		{
			name:    "unknown enum value",
			content: "[library]\nlayout = \"by_author\"\n",
			want:    `lum.toml: library.layout: unknown value "by_author"`,
		},
		{
			name:    "secret and secret file",
			vars:    map[string]string{"LUM_JWT_SECRET": ""},
			content: "[auth]\njwt_secret = \"" + testSecret + "\"\njwt_secret_file = \"jwt\"\n",
			want:    "lum.toml: auth.jwt_secret and lum.toml: auth.jwt_secret_file are both set",
		},
		{
			name:    "empty secret",
			content: "[auth]\njwt_secret = \"\"\n",
			want:    "LUM_JWT_SECRET or LUM_JWT_SECRET_FILE is required",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contents := map[string]string{}
			if tt.content != "" {
				contents["lum.toml"] = tt.content
			}
			_, err := Load(env(tt.vars), files(contents))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func everyKeyBut(excluded string) map[string]bool {
	keys := map[string]bool{}
	for _, s := range allSettings {
		if s.key != excluded {
			keys[s.key] = true
		}
	}
	return keys
}

func TestTheExampleFileShowsTheDefaults(t *testing.T) {
	content, err := os.ReadFile("../../../lum.example.toml")
	if err != nil {
		t.Fatal(err)
	}
	setting := regexp.MustCompile(`^# ([a-z_]+ = .*)$`)
	var uncommented []string
	for line := range strings.Lines(string(content)) {
		line = strings.TrimSuffix(line, "\n")
		if match := setting.FindStringSubmatch(line); match != nil && !strings.HasPrefix(match[1], "jwt_secret") {
			line = match[1]
		}
		uncommented = append(uncommented, line)
	}
	const example = "/etc/lum/lum.toml"
	cfg, err := Load(env(map[string]string{"LUM_JWT_SECRET": testSecret}), files(map[string]string{example: strings.Join(uncommented, "\n")}))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	defaults, err := Load(env(map[string]string{"LUM_JWT_SECRET": testSecret}), files(nil))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	defaults.File = example
	defaults.Given = everyKeyBut("auth.jwt_secret_file")
	defaults.DBPath = filepath.Join("/etc/lum", defaultDBPath)
	defaults.DataDir = filepath.Join("/etc/lum", defaultDataDir)
	if !reflect.DeepEqual(cfg, defaults) {
		t.Errorf("got %+v, want the defaults %+v", cfg, defaults)
	}
}

func TestTheExampleFileSetsNothing(t *testing.T) {
	cfg, err := Load(env(map[string]string{"LUM_CONFIG_FILE": "../../../lum.example.toml", "LUM_JWT_SECRET": testSecret}), os.ReadFile)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if want := map[string]bool{"auth.jwt_secret": true}; !reflect.DeepEqual(cfg.Given, want) {
		t.Errorf("Given = %v, want only the secret, so copying the example locks no setting", cfg.Given)
	}
}
