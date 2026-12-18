package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/log/v2"

	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

type Config struct {
	Addr          string
	DBPath        string
	DataDir       string
	JWTSecret     string
	JWTTTL        time.Duration
	LogLevel      log.Level
	MaxUploadSize int64
	// MetadataSources are the external catalogs cataloging may query, in order
	// of preference.
	MetadataSources []string
	// Registration says who may create an account once the administrator's
	// exists.
	Registration auth.Registration
	// UserVisibility says whether users see one another's accounts.
	UserVisibility auth.UserVisibility
	// DocumentDownload says whether those who see a Document may download its
	// whole file.
	DocumentDownload sharing.DownloadPolicy
	// LibraryLayout says where stored files go and whether they follow
	// changes to the catalog.
	LibraryLayout documents.LibraryLayout
	// LibraryTemplate says where the layout places a cataloged file.
	LibraryTemplate documents.PathTemplate
}

const (
	envAddr             = "LUM_ADDR"
	envDBPath           = "LUM_DB_PATH"
	envDataDir          = "LUM_DATA_DIR"
	envJWTSecret        = "LUM_JWT_SECRET"
	envJWTTTL           = "LUM_JWT_TTL"
	envLogLevel         = "LUM_LOG_LEVEL"
	envMaxUploadSize    = "LUM_MAX_UPLOAD_SIZE"
	envMetadataSources  = "LUM_METADATA_SOURCES"
	envRegistration     = "LUM_REGISTRATION"
	envUserVisibility   = "LUM_USER_VISIBILITY"
	envDocumentDownload = "LUM_DOCUMENT_DOWNLOAD"
	envLibraryLayout    = "LUM_LIBRARY_LAYOUT"
	envLibraryTemplate  = "LUM_LIBRARY_TEMPLATE"
)

const (
	defaultAddr             = ":8080"
	defaultDBPath           = "lum.db"
	defaultDataDir          = "data"
	defaultJWTTTL           = 24 * time.Hour
	defaultLogLevel         = log.InfoLevel
	defaultMaxUploadSize    = 512 << 20
	defaultRegistration     = auth.RegistrationClosed
	defaultUserVisibility   = auth.UserVisibilityUserChoice
	defaultDocumentDownload = sharing.DownloadOwnerChoice
	defaultLibraryLayout    = documents.LibraryOrganized
)

// MetadataSourceOpenLibrary names Open Library in LUM_METADATA_SOURCES.
const MetadataSourceOpenLibrary = "openlibrary"

// noMetadataSources turns external lookups off. A word, rather than an empty
// value, because an empty variable reads the same as an unset one.
const noMetadataSources = "none"

var defaultMetadataSources = []string{MetadataSourceOpenLibrary}

var knownMetadataSources = []string{MetadataSourceOpenLibrary}

func Load() (Config, error) {
	return load(os.Getenv, os.ReadFile)
}

func load(getenv func(string) string, readFile func(string) ([]byte, error)) (Config, error) {
	cfg := Config{
		Addr:             defaultAddr,
		DBPath:           defaultDBPath,
		DataDir:          defaultDataDir,
		JWTTTL:           defaultJWTTTL,
		LogLevel:         defaultLogLevel,
		MaxUploadSize:    defaultMaxUploadSize,
		MetadataSources:  defaultMetadataSources,
		Registration:     defaultRegistration,
		UserVisibility:   defaultUserVisibility,
		DocumentDownload: defaultDocumentDownload,
		LibraryLayout:    defaultLibraryLayout,
		LibraryTemplate:  documents.DefaultPathTemplate(),
	}
	var errs []error

	if v := getenv(envAddr); v != "" {
		cfg.Addr = v
	}
	if v := getenv(envDBPath); v != "" {
		cfg.DBPath = v
	}
	if v := getenv(envDataDir); v != "" {
		cfg.DataDir = v
	}

	if secret, err := requiredSecret(getenv, readFile, envJWTSecret); err != nil {
		errs = append(errs, err)
	} else {
		cfg.JWTSecret = secret
	}

	if v := getenv(envJWTTTL); v != "" {
		if ttl, err := parseTTL(v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.JWTTTL = ttl
		}
	}

	if v := getenv(envLogLevel); v != "" {
		if level, err := log.ParseLevel(v); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", envLogLevel, err))
		} else {
			cfg.LogLevel = level
		}
	}

	if v := getenv(envMaxUploadSize); v != "" {
		if size, err := parseMaxUploadSize(v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.MaxUploadSize = size
		}
	}

	if v := getenv(envMetadataSources); v != "" {
		if sources, err := parseMetadataSources(v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.MetadataSources = sources
		}
	}

	if v := getenv(envRegistration); v != "" {
		if registration, err := parseEnum[auth.Registration](envRegistration, v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.Registration = registration
		}
	}

	if v := getenv(envUserVisibility); v != "" {
		if visibility, err := parseEnum[auth.UserVisibility](envUserVisibility, v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.UserVisibility = visibility
		}
	}

	if v := getenv(envDocumentDownload); v != "" {
		if policy, err := parseEnum[sharing.DownloadPolicy](envDocumentDownload, v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.DocumentDownload = policy
		}
	}

	if v := getenv(envLibraryLayout); v != "" {
		if layout, err := parseEnum[documents.LibraryLayout](envLibraryLayout, v); err != nil {
			errs = append(errs, err)
		} else {
			cfg.LibraryLayout = layout
		}
	}

	if v := getenv(envLibraryTemplate); v != "" {
		if template, err := documents.ParsePathTemplate(v); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", envLibraryTemplate, err))
		} else {
			cfg.LibraryTemplate = template
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}

// requiredSecret also accepts the secret from the file named by name+"_FILE",
// because that is how Docker secrets, systemd credentials and agenix/sops-nix
// expose secrets without leaking them through the environment.
func requiredSecret(getenv func(string) string, readFile func(string) ([]byte, error), name string) (string, error) {
	fileName := name + "_FILE"
	value, path := getenv(name), getenv(fileName)

	switch {
	case value != "" && path != "":
		return "", fmt.Errorf("%s and %s are both set; use only one", name, fileName)
	case value != "":
		return value, nil
	case path != "":
		b, err := readFile(path)
		if err != nil {
			return "", fmt.Errorf("%s: %w", fileName, err)
		}
		// Editors and `echo` end files with a newline that is not part of
		// the secret.
		if secret := strings.TrimRight(string(b), "\r\n"); secret != "" {
			return secret, nil
		}
		return "", fmt.Errorf("%s: %s is empty", fileName, path)
	default:
		return "", fmt.Errorf("%s or %s is required", name, fileName)
	}
}

func parseTTL(v string) (time.Duration, error) {
	ttl, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", envJWTTTL, err)
	}
	if ttl <= 0 {
		return 0, fmt.Errorf("%s must be positive, got %s", envJWTTTL, v)
	}
	return ttl, nil
}

func parseMaxUploadSize(v string) (int64, error) {
	size, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", envMaxUploadSize, err)
	}
	if size <= 0 {
		return 0, fmt.Errorf("%s must be positive, got %s", envMaxUploadSize, v)
	}
	return size, nil
}

func parseMetadataSources(v string) ([]string, error) {
	if strings.TrimSpace(v) == noMetadataSources {
		return nil, nil
	}
	var sources []string
	for _, source := range strings.Split(v, ",") {
		source = strings.ToLower(strings.TrimSpace(source))
		if !slices.Contains(knownMetadataSources, source) {
			return nil, fmt.Errorf("%s: unknown source %q; use %s, or %q to turn lookups off", envMetadataSources, source, strings.Join(knownMetadataSources, ", "), noMetadataSources)
		}
		if !slices.Contains(sources, source) {
			sources = append(sources, source)
		}
	}
	return sources, nil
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
