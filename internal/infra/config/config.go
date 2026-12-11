package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"charm.land/log/v2"
)

type Config struct {
	Addr          string
	DBPath        string
	DataDir       string
	JWTSecret     string
	JWTTTL        time.Duration
	LogLevel      log.Level
	MaxUploadSize int64
}

const (
	envAddr          = "LUM_ADDR"
	envDBPath        = "LUM_DB_PATH"
	envDataDir       = "LUM_DATA_DIR"
	envJWTSecret     = "LUM_JWT_SECRET"
	envJWTTTL        = "LUM_JWT_TTL"
	envLogLevel      = "LUM_LOG_LEVEL"
	envMaxUploadSize = "LUM_MAX_UPLOAD_SIZE"
)

const (
	defaultAddr          = ":8080"
	defaultDBPath        = "lum.db"
	defaultDataDir       = "data"
	defaultJWTTTL        = 24 * time.Hour
	defaultLogLevel      = log.InfoLevel
	defaultMaxUploadSize = 512 << 20
)

func Load() (Config, error) {
	return load(os.Getenv, os.ReadFile)
}

func load(getenv func(string) string, readFile func(string) ([]byte, error)) (Config, error) {
	cfg := Config{
		Addr:          defaultAddr,
		DBPath:        defaultDBPath,
		DataDir:       defaultDataDir,
		JWTTTL:        defaultJWTTTL,
		LogLevel:      defaultLogLevel,
		MaxUploadSize: defaultMaxUploadSize,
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
