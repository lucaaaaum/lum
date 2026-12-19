package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestRunServesTheAPIUntilItsContextEnds(t *testing.T) {
	for _, settings := range []string{
		"[metadata]\nsources = []\n[library]\nlayout = \"flat\"\n",
		"[metadata]\nsources = [\"openlibrary\"]\n",
	} {
		dir := t.TempDir()
		addr := freeAddr(t)
		getenv := configuredIn(t, dir, fmt.Sprintf("[server]\naddr = %q\n%s", addr, settings))

		ctx, cancel := context.WithCancel(context.Background())
		stopped := make(chan error, 1)
		go func() { stopped <- run(ctx, getenv, os.ReadFile) }()

		waitUntilServing(t, "http://"+addr+"/openapi.json", stopped)
		response, err := http.Post("http://"+addr+"/auth/register", "application/json", strings.NewReader(`{"username":"machado","password":"memorias postumas de bras cubas"}`))
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusCreated {
			t.Errorf("POST /auth/register = %d, want %d", response.StatusCode, http.StatusCreated)
		}

		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Errorf("run = %v, want nil once stopped", err)
			}
		case <-time.After(shutdownTimeout):
			t.Fatal("run did not stop")
		}
		if _, err := os.Stat(filepath.Join(dir, "lum.db")); err != nil {
			t.Errorf("database beside the configuration file: %v", err)
		}
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func configuredIn(t *testing.T, dir, settings string) func(string) string {
	t.Helper()
	file := filepath.Join(dir, "lum.toml")
	content := "[auth]\njwt_secret = \"" + testSecret + "\"\nregistration = \"open\"\n" + settings
	if !strings.Contains(settings, "[database]") {
		content += "[database]\npath = \"lum.db\"\n"
	}
	if !strings.Contains(settings, "[storage]") {
		content += "[storage]\ndata_dir = \"data\"\n"
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return func(name string) string {
		if name == "LUM_CONFIG_FILE" {
			return file
		}
		return ""
	}
}

func waitUntilServing(t *testing.T, url string, stopped <-chan error) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-stopped:
			t.Fatalf("run stopped before serving: %v", err)
		default:
		}
		if response, err := http.Get(url); err == nil {
			response.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the server never answered")
}

func TestRunStopsOnAnInvalidSetup(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()

	tests := []struct {
		name     string
		settings func(dir string) string
		want     string
	}{
		{
			name:     "invalid configuration",
			settings: func(string) string { return "[auth]\njwt_ttl = \"never\"\n" },
			want:     "invalid configuration",
		},
		{
			name: "database in a missing directory",
			settings: func(dir string) string {
				return fmt.Sprintf("[database]\npath = %q\n", filepath.Join(dir, "missing", "lum.db"))
			},
			want: "failed to migrate the database",
		},
		{
			name: "data directory over a file",
			settings: func(dir string) string {
				return "[storage]\ndata_dir = \"lum.toml\"\n"
			},
			want: "failed to open the data directory",
		},
		{
			name:     "address in use",
			settings: func(string) string { return fmt.Sprintf("[server]\naddr = %q\n", busy.Addr()) },
			want:     "failed to listen on " + busy.Addr().String(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			getenv := configuredIn(t, dir, "[metadata]\nsources = []\n"+tt.settings(dir))
			err := run(context.Background(), getenv, os.ReadFile)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestRunFailsWithoutAConfiguredSecret(t *testing.T) {
	err := run(context.Background(), func(string) string { return "" }, func(path string) ([]byte, error) {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	})
	if err == nil || !strings.Contains(err.Error(), "LUM_JWT_SECRET") {
		t.Errorf("run = %v, want the missing secret reported", err)
	}
}

func TestBuildVersionFallsBackToTheModuleVersion(t *testing.T) {
	if got := buildVersion(); got == "" {
		t.Error("buildVersion() is empty")
	}
	version = "v0.1.0"
	t.Cleanup(func() { version = "" })
	if got := buildVersion(); got != "v0.1.0" {
		t.Errorf("buildVersion() = %q, want the linked version", got)
	}
}
