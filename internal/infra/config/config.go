package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/log/v2"
	"github.com/BurntSushi/toml"

	"lum/internal/domain/auth"
	"lum/internal/domain/catalog"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

type Config struct {
	// File is the configuration file the settings were read from, empty when
	// none was found.
	File string
	// Given holds the file keys, such as library.template, of the settings
	// the file or the environment set, which nothing else may change.
	Given map[string]bool
	// InstanceName is what clients show for this lum.
	InstanceName string
	Addr         string
	DBPath       string
	DataDir      string
	JWTSecret    string
	JWTTTL       time.Duration
	// LocalSecret puts lum in local mode, for the one person at this
	// computer, who enters with it instead of a password. Empty otherwise.
	LocalSecret   string
	LogLevel      log.Level
	MaxUploadSize int64
	// MetadataSources are the external catalogs cataloging may query, in order
	// of preference.
	MetadataSources []documents.MetadataSourceName
	// AgentSources are the external sources of agents' profiles, in order of
	// preference.
	AgentSources []catalog.AgentSourceName
	// Registration says who may create an account once the administrator's
	// exists.
	Registration auth.Registration
	// UserVisibility says whether users see one another's accounts.
	UserVisibility auth.UserVisibility
	// DocumentDownload says whether those who see a Document may download its
	// whole file.
	DocumentDownload sharing.DownloadPolicy
	// DocumentIdentification says who may tell lum which publication a
	// Document is.
	DocumentIdentification sharing.IdentificationPolicy
	// ReadingVisibility says whether users may see one another's readings.
	// AnnotationVisibility says whether users may see one another's highlights and notes.
	ReadingVisibility    sharing.ReadingVisibility
	AnnotationVisibility sharing.AnnotationVisibility
	// LibraryLayout says where stored files go and whether they follow
	// changes to the catalog.
	LibraryLayout documents.LibraryLayout
	// LibraryTemplate says where the layout places a cataloged file.
	LibraryTemplate documents.PathTemplate
	// ReaderFetch is how many pages the reader may fetch beyond the one
	// shown; each user may fetch less.
	ReaderFetch documents.ReaderFetch
}

const (
	envConfigFile             = "LUM_CONFIG_FILE"
	envInstanceName           = "LUM_INSTANCE_NAME"
	envAddr                   = "LUM_ADDR"
	envDBPath                 = "LUM_DB_PATH"
	envDataDir                = "LUM_DATA_DIR"
	envJWTSecret              = "LUM_JWT_SECRET"
	envJWTSecretFile          = "LUM_JWT_SECRET_FILE"
	envJWTTTL                 = "LUM_JWT_TTL"
	envLogLevel               = "LUM_LOG_LEVEL"
	envMaxUploadSize          = "LUM_MAX_UPLOAD_SIZE"
	envMetadataSources        = "LUM_METADATA_SOURCES"
	envAgentSources           = "LUM_METADATA_AGENT_SOURCES"
	envRegistration           = "LUM_REGISTRATION"
	envUserVisibility         = "LUM_USER_VISIBILITY"
	envDocumentDownload       = "LUM_DOCUMENT_DOWNLOAD"
	envDocumentIdentification = "LUM_DOCUMENT_IDENTIFICATION"
	envReadingVisibility      = "LUM_READING_VISIBILITY"
	envAnnotationVisibility   = "LUM_ANNOTATION_VISIBILITY"
	envLibraryLayout          = "LUM_LIBRARY_LAYOUT"
	envLibraryTemplate        = "LUM_LIBRARY_TEMPLATE"
	envReaderFetchAhead       = "LUM_READER_FETCH_AHEAD"
	envReaderFetchBehind      = "LUM_READER_FETCH_BEHIND"
)

const (
	defaultInstanceName           = "lum"
	defaultAddr                   = ":8080"
	defaultDBPath                 = "lum.db"
	defaultDataDir                = "data"
	defaultJWTTTL                 = 24 * time.Hour
	defaultLogLevel               = log.InfoLevel
	defaultMaxUploadSize          = 512 << 20
	defaultRegistration           = auth.RegistrationClosed
	defaultUserVisibility         = auth.UserVisibilityUserChoice
	defaultDocumentDownload       = sharing.DownloadOwnerChoice
	defaultDocumentIdentification = sharing.IdentificationOwnerChoice
	defaultReadingVisibility      = sharing.ReadingVisibilityUserChoice
	defaultAnnotationVisibility   = sharing.AnnotationVisibilityUserChoice
	defaultLibraryLayout          = documents.LibraryOrganized
)

const (
	fileName      = "lum.toml"
	systemFile    = "/etc/lum/lum.toml"
	appConfigDir  = "lum"
	userConfigDir = ".config"
)

// noMetadataSources turns external lookups off. A word, rather than an empty
// value, because an empty variable reads the same as an unset one.
const noMetadataSources = "none"

var defaultMetadataSources = []documents.MetadataSourceName{documents.MetadataSourceOpenLibrary}

var defaultAgentSources = []catalog.AgentSourceName{catalog.AgentSourceOpenLibrary, catalog.AgentSourceWikimedia}

type kind int

const (
	text kind = iota
	integer
	list
)

// setting is one configuration value, read from the environment variable env
// or from key in the configuration file.
type setting struct {
	env  string
	key  string
	kind kind
	// path marks a file system path, which the configuration file gives
	// relative to its own directory.
	path  bool
	apply func(cfg *Config, name, v string) error
}

var settings = []setting{
	{env: envLogLevel, key: "log_level", apply: func(cfg *Config, name, v string) (err error) {
		cfg.LogLevel, err = parseLogLevel(name, v)
		return err
	}},
	{env: envInstanceName, key: "instance.name", apply: func(cfg *Config, name, v string) (err error) {
		cfg.InstanceName, err = parseInstanceName(name, v)
		return err
	}},
	{env: envAddr, key: "server.addr", apply: func(cfg *Config, _, v string) error {
		cfg.Addr = v
		return nil
	}},
	{env: envMaxUploadSize, key: "server.max_upload_size", kind: integer, apply: func(cfg *Config, name, v string) (err error) {
		cfg.MaxUploadSize, err = parseMaxUploadSize(name, v)
		return err
	}},
	{env: envDBPath, key: "database.path", path: true, apply: func(cfg *Config, _, v string) error {
		cfg.DBPath = v
		return nil
	}},
	{env: envDataDir, key: "storage.data_dir", path: true, apply: func(cfg *Config, _, v string) error {
		cfg.DataDir = v
		return nil
	}},
	{env: envJWTTTL, key: "auth.jwt_ttl", apply: func(cfg *Config, name, v string) (err error) {
		cfg.JWTTTL, err = parseTTL(name, v)
		return err
	}},
	{env: envRegistration, key: "auth.registration", apply: func(cfg *Config, name, v string) (err error) {
		cfg.Registration, err = parseEnum[auth.Registration](name, v)
		return err
	}},
	{env: envUserVisibility, key: "auth.user_visibility", apply: func(cfg *Config, name, v string) (err error) {
		cfg.UserVisibility, err = parseEnum[auth.UserVisibility](name, v)
		return err
	}},
	{env: envDocumentDownload, key: "documents.download", apply: func(cfg *Config, name, v string) (err error) {
		cfg.DocumentDownload, err = parseEnum[sharing.DownloadPolicy](name, v)
		return err
	}},
	{env: envDocumentIdentification, key: "documents.identification", apply: func(cfg *Config, name, v string) (err error) {
		cfg.DocumentIdentification, err = parseEnum[sharing.IdentificationPolicy](name, v)
		return err
	}},
	{env: envReadingVisibility, key: "reading.visibility", apply: func(cfg *Config, name, v string) (err error) {
		cfg.ReadingVisibility, err = parseEnum[sharing.ReadingVisibility](name, v)
		return err
	}},
	{env: envAnnotationVisibility, key: "annotations.visibility", apply: func(cfg *Config, name, v string) (err error) {
		cfg.AnnotationVisibility, err = parseEnum[sharing.AnnotationVisibility](name, v)
		return err
	}},
	{env: envLibraryLayout, key: "library.layout", apply: func(cfg *Config, name, v string) (err error) {
		cfg.LibraryLayout, err = parseEnum[documents.LibraryLayout](name, v)
		return err
	}},
	{env: envLibraryTemplate, key: "library.template", apply: func(cfg *Config, name, v string) (err error) {
		cfg.LibraryTemplate, err = parseLibraryTemplate(name, v)
		return err
	}},
	{env: envReaderFetchAhead, key: "reader.fetch_ahead", kind: integer, apply: func(cfg *Config, name, v string) (err error) {
		cfg.ReaderFetch.Ahead, err = parseReaderFetchPages(name, v)
		return err
	}},
	{env: envReaderFetchBehind, key: "reader.fetch_behind", kind: integer, apply: func(cfg *Config, name, v string) (err error) {
		cfg.ReaderFetch.Behind, err = parseReaderFetchPages(name, v)
		return err
	}},
	{env: envMetadataSources, key: "metadata.sources", kind: list, apply: func(cfg *Config, name, v string) (err error) {
		cfg.MetadataSources, err = parseSources[documents.MetadataSourceName](name, v)
		return err
	}},
	{env: envAgentSources, key: "metadata.agent_sources", kind: list, apply: func(cfg *Config, name, v string) (err error) {
		cfg.AgentSources, err = parseSources[catalog.AgentSourceName](name, v)
		return err
	}},
}

const (
	keyJWTSecret     = "auth.jwt_secret"
	keyJWTSecretFile = "auth.jwt_secret_file"
)

var secretSettings = []setting{
	{env: envJWTSecret, key: keyJWTSecret},
	{env: envJWTSecretFile, key: keyJWTSecretFile, path: true},
}

var allSettings = slices.Concat(settings, secretSettings)

// value is a setting as text, the form the environment gives it, with where it
// came from for error messages.
type value struct {
	text   string
	source string
}

// Load reads the settings from the configuration file and the environment,
// through getenv and readFile, reporting every invalid setting at once.
func Load(getenv func(string) string, readFile func(string) ([]byte, error)) (Config, error) {
	cfg := Config{
		InstanceName:           defaultInstanceName,
		Addr:                   defaultAddr,
		DBPath:                 defaultDBPath,
		DataDir:                defaultDataDir,
		JWTTTL:                 defaultJWTTTL,
		LogLevel:               defaultLogLevel,
		MaxUploadSize:          defaultMaxUploadSize,
		MetadataSources:        defaultMetadataSources,
		AgentSources:           defaultAgentSources,
		Registration:           defaultRegistration,
		UserVisibility:         defaultUserVisibility,
		DocumentDownload:       defaultDocumentDownload,
		DocumentIdentification: defaultDocumentIdentification,
		ReadingVisibility:      defaultReadingVisibility,
		AnnotationVisibility:   defaultAnnotationVisibility,
		LibraryLayout:          defaultLibraryLayout,
		LibraryTemplate:        documents.DefaultPathTemplate(),
		ReaderFetch:            documents.DefaultReaderFetch(),
	}
	var errs []error

	values := map[string]value{}
	path, content, err := findFile(getenv, readFile)
	if err != nil {
		errs = append(errs, err)
	} else if path != "" {
		cfg.File = path
		fileValues, err := readSettings(path, content)
		errs = append(errs, err)
		maps.Copy(values, fileValues)
	}
	overrideWithEnvironment(values, getenv)

	cfg.Given = map[string]bool{}
	for _, s := range allSettings {
		if _, ok := values[s.env]; ok {
			cfg.Given[s.key] = true
		}
	}
	for _, s := range settings {
		if v, ok := values[s.env]; ok {
			errs = append(errs, s.apply(&cfg, v.source, v.text))
		}
	}

	if secret, err := requiredSecret(values, readFile); err != nil {
		errs = append(errs, err)
	} else {
		cfg.JWTSecret = secret
	}
	if secret, err := localSecret(getenv, cfg.Addr); err != nil {
		errs = append(errs, err)
	} else {
		cfg.LocalSecret = secret
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func findFile(getenv func(string) string, readFile func(string) ([]byte, error)) (string, []byte, error) {
	if path := getenv(envConfigFile); path != "" {
		content, err := readFile(path)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", envConfigFile, err)
		}
		return path, content, nil
	}
	for _, path := range searchedFiles(getenv) {
		content, err := readFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", nil, err
		}
		return path, content, nil
	}
	return "", nil, nil
}

func searchedFiles(getenv func(string) string) []string {
	paths := []string{fileName}
	// The XDG Base Directory specification makes a relative
	// XDG_CONFIG_HOME invalid, to be ignored.
	if dir := getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		paths = append(paths, filepath.Join(dir, appConfigDir, fileName))
	}
	if home := getenv("HOME"); filepath.IsAbs(home) {
		path := filepath.Join(home, userConfigDir, appConfigDir, fileName)
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	return append(paths, systemFile)
}

func readSettings(path string, content []byte) (map[string]value, error) {
	var document map[string]any
	if _, err := toml.Decode(string(content), &document); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	keys := map[string]any{}
	flatten(document, "", keys)

	values := map[string]value{}
	var errs []error
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		s, ok := fileSetting(key)
		if !ok {
			errs = append(errs, fmt.Errorf("%s: unknown setting %q", path, key))
			continue
		}
		v, err := textOf(s.kind, keys[key])
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %s: %w", path, key, err))
			continue
		}
		if s.path {
			v = relativeTo(path, v)
		}
		values[s.env] = value{text: v, source: path + ": " + key}
	}
	return values, errors.Join(errs...)
}

func flatten(table map[string]any, prefix string, keys map[string]any) {
	for name, v := range table {
		if prefix != "" {
			name = prefix + "." + name
		}
		if inner, ok := v.(map[string]any); ok {
			flatten(inner, name, keys)
		} else {
			keys[name] = v
		}
	}
}

func fileSetting(key string) (setting, bool) {
	i := slices.IndexFunc(allSettings, func(s setting) bool { return s.key == key })
	if i < 0 {
		return setting{}, false
	}
	return allSettings[i], true
}

func textOf(k kind, raw any) (string, error) {
	switch k {
	case integer:
		if n, ok := raw.(int64); ok {
			return strconv.FormatInt(n, 10), nil
		}
		return "", fmt.Errorf("want an integer, got %v", raw)
	case list:
		items, ok := raw.([]any)
		if !ok {
			return "", fmt.Errorf("want a list of strings, got %v", raw)
		}
		if len(items) == 0 {
			return noMetadataSources, nil
		}
		texts := make([]string, len(items))
		for i, item := range items {
			if texts[i], ok = item.(string); !ok {
				return "", fmt.Errorf("want a list of strings, got %v", raw)
			}
		}
		return strings.Join(texts, ","), nil
	default:
		if s, ok := raw.(string); ok {
			return s, nil
		}
		return "", fmt.Errorf("want a string, got %v", raw)
	}
}

// relativeTo reads a relative path from the configuration file against the
// file's directory, so the file means the same wherever lum is started from.
func relativeTo(file, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(file), path)
}

// overrideWithEnvironment lets each variable replace the file's value. The
// secret's two forms override as a pair, so a secret given in the environment
// never collides with the other form in the file.
func overrideWithEnvironment(values map[string]value, getenv func(string) string) {
	if getenv(envJWTSecret) != "" || getenv(envJWTSecretFile) != "" {
		delete(values, envJWTSecret)
		delete(values, envJWTSecretFile)
	}
	for _, s := range allSettings {
		if v := getenv(s.env); v != "" {
			values[s.env] = value{text: v, source: s.env}
		}
	}
}

// requiredSecret also accepts the secret from a file, because that is how
// Docker secrets, systemd credentials and agenix/sops-nix expose secrets
// without leaking them through the environment.
func requiredSecret(values map[string]value, readFile func(string) ([]byte, error)) (string, error) {
	secret, hasSecret := values[envJWTSecret]
	file, hasFile := values[envJWTSecretFile]

	switch {
	case hasSecret && hasFile:
		return "", fmt.Errorf("%s and %s are both set; use only one", secret.source, file.source)
	case hasSecret && secret.text != "":
		return secret.text, nil
	case hasFile && file.text != "":
		b, err := readFile(file.text)
		if err != nil {
			return "", fmt.Errorf("%s: %w", file.source, err)
		}
		// Editors and `echo` end files with a newline that is not part of
		// the secret.
		if secret := strings.TrimRight(string(b), "\r\n"); secret != "" {
			return secret, nil
		}
		return "", fmt.Errorf("%s: %s is empty", file.source, file.text)
	default:
		return "", fmt.Errorf("%s or %s is required, or %s or %s in the configuration file", envJWTSecret, envJWTSecretFile, keyJWTSecret, keyJWTSecretFile)
	}
}

func parseLogLevel(name, v string) (log.Level, error) {
	level, err := log.ParseLevel(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return level, nil
}

// maxInstanceNameLength matches what the administrator may save through the
// API.
const maxInstanceNameLength = 100

func parseInstanceName(name, v string) (string, error) {
	instanceName := strings.TrimSpace(v)
	switch {
	case instanceName == "":
		return "", fmt.Errorf("%s is blank", name)
	case utf8.RuneCountInString(instanceName) > maxInstanceNameLength:
		return "", fmt.Errorf("%s is longer than %d characters", name, maxInstanceNameLength)
	}
	return instanceName, nil
}

func parseMaxUploadSize(name, v string) (int64, error) {
	size, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	if size <= 0 {
		return 0, fmt.Errorf("%s must be positive, got %s", name, v)
	}
	return size, nil
}

func parseTTL(name, v string) (time.Duration, error) {
	ttl, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	if ttl <= 0 {
		return 0, fmt.Errorf("%s must be positive, got %s", name, v)
	}
	return ttl, nil
}

type enum interface {
	~string
	Values() []string
}

func parseEnum[E enum](name, v string) (E, error) {
	value := E(strings.ToLower(strings.TrimSpace(v)))
	if !slices.Contains(value.Values(), string(value)) {
		return "", fmt.Errorf("%s: unknown value %q; use %s", name, v, strings.Join(value.Values(), ", "))
	}
	return value, nil
}

func parseLibraryTemplate(name, v string) (documents.PathTemplate, error) {
	template, err := documents.ParsePathTemplate(v)
	if err != nil {
		return documents.PathTemplate{}, fmt.Errorf("%s: %w", name, err)
	}
	return template, nil
}

func parseReaderFetchPages(name, v string) (int, error) {
	pages, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	if !documents.IsValidReaderFetchPages(pages) {
		return 0, fmt.Errorf("%s must not be negative, got %s", name, v)
	}
	return pages, nil
}

// parseSources reads a list of sources, each one of the names the type
// declares, or the word that turns them off.
func parseSources[Name interface {
	~string
	Values() []string
}](name, v string) ([]Name, error) {
	if strings.TrimSpace(v) == noMetadataSources {
		return []Name{}, nil
	}
	var sources []Name
	for text := range strings.SplitSeq(v, ",") {
		source := Name(strings.ToLower(strings.TrimSpace(text)))
		if !slices.Contains(source.Values(), string(source)) {
			return nil, fmt.Errorf("%s: unknown source %q; use %s, or %q to turn lookups off", name, source, strings.Join(source.Values(), ", "), noMetadataSources)
		}
		if !slices.Contains(sources, source) {
			sources = append(sources, source)
		}
	}
	return sources, nil
}
