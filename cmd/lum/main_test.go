package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"lum/internal/application/system"
	"lum/internal/domain/documents"
	"lum/internal/infra/config"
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
		go func() { stopped <- run(ctx, getenv, os.ReadFile, strings.NewReader("")) }()

		waitUntilServing(t, "http://"+addr+"/api/v1/openapi.json", stopped)
		response, err := http.Post("http://"+addr+"/api/v1/auth/register", "application/json", strings.NewReader(`{"username":"machado","password":"memorias postumas de bras cubas"}`))
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusCreated {
			t.Errorf("POST /auth/register = %d, want %d", response.StatusCode, http.StatusCreated)
		}
		page, err := http.Get("http://" + addr + "/documents")
		if err != nil {
			t.Fatal(err)
		}
		page.Body.Close()
		if page.StatusCode != http.StatusOK && page.StatusCode != http.StatusNotFound {
			t.Errorf("GET /documents = %d, want the interface's page, or 404 when it was not built", page.StatusCode)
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

// The desktop app holds the other end of lum's stdin, which closes when the
// app ends, whatever ended it.
func TestLocalModeStopsWithTheProgramThatStartedIt(t *testing.T) {
	addr := freeAddr(t)
	fromFile := configuredIn(t, t.TempDir(), fmt.Sprintf("[server]\naddr = %q\n[library]\nlayout = \"flat\"\n", addr))
	getenv := func(name string) string {
		if name == "LUM_LOCAL_SECRET" {
			return testSecret
		}
		return fromFile(name)
	}
	stdin, parent := io.Pipe()
	stopped := make(chan error, 1)
	go func() { stopped <- run(context.Background(), getenv, os.ReadFile, stdin) }()

	waitUntilServing(t, "http://"+addr+"/api/v1/server", stopped)
	post(t, "http://"+addr+"/api/v1/auth/local", `{"secret":"`+testSecret+`"}`)
	rebound, err := http.NewRequest(http.MethodGet, "http://"+addr+"/api/v1/server", nil)
	if err != nil {
		t.Fatal(err)
	}
	rebound.Host = "rebound.example"
	response, err := http.DefaultClient.Do(rebound)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusMisdirectedRequest {
		t.Errorf("a request for another host = %d, want %d", response.StatusCode, http.StatusMisdirectedRequest)
	}

	parent.Close()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("run = %v, want nil once stopped", err)
		}
	case <-time.After(shutdownTimeout):
		t.Fatal("run did not stop with its parent")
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
			err := run(context.Background(), getenv, os.ReadFile, strings.NewReader(""))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestRunFailsWithoutAConfiguredSecret(t *testing.T) {
	err := run(context.Background(), func(string) string { return "" }, func(path string) ([]byte, error) {
		return nil, &os.PathError{Op: "open", Path: path, Err: os.ErrNotExist}
	}, strings.NewReader(""))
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

func TestEverySystemSettingIsLockedByItsKeyInTheFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lum.toml")
	content := `[instance]
name = "Biblioteca de Itaguaí"
[auth]
jwt_secret = "` + testSecret + `"
registration = "open"
user_visibility = "public"
[documents]
download = "allowed"
identification = "everyone"
[reading]
visibility = "private"
[annotations]
visibility = "private"
[library]
layout = "fixed"
template = "{title}"
[metadata]
sources = []
agent_sources = []
[reader]
fetch_ahead = 3
fetch_behind = 1
`
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(func(name string) string {
		if name == "LUM_CONFIG_FILE" {
			return file
		}
		return ""
	}, os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}

	configured := configuredSettings(cfg)
	for _, key := range system.Keys {
		if !configured.Locked[key] {
			t.Errorf("%s is not locked by the file that sets it", key)
		}
	}
	if configured.Settings.InstanceName != "Biblioteca de Itaguaí" || configured.Settings.Library.Template.String() != "{title}" || configured.Settings.Registration != "open" || len(configured.Settings.MetadataSources) != 0 || configured.Settings.ReaderFetch != (documents.ReaderFetch{Ahead: 3, Behind: 1}) {
		t.Errorf("settings = %+v, want the file's", configured.Settings)
	}
}

func TestTheAPIShowsWhichSettingsTheFileLocks(t *testing.T) {
	dir := t.TempDir()
	addr := freeAddr(t)
	getenv := configuredIn(t, dir, fmt.Sprintf("[server]\naddr = %q\n[library]\ntemplate = \"{title}\"\n[metadata]\nsources = []\n", addr))
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- run(ctx, getenv, os.ReadFile, strings.NewReader("")) }()
	t.Cleanup(func() {
		cancel()
		<-stopped
	})
	base := "http://" + addr
	waitUntilServing(t, base+"/api/v1/openapi.json", stopped)

	account := `{"username":"machado","password":"memorias postumas de bras cubas"}`
	post(t, base+"/api/v1/auth/register", account)
	var login struct{ Token string }
	json.Unmarshal(post(t, base+"/api/v1/auth/login", account), &login)

	request, _ := http.NewRequest(http.MethodGet, base+"/api/v1/system/settings", nil)
	request.Header.Set("Authorization", "Bearer "+login.Token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var settings struct {
		Auth    struct{ Registration struct{ Locked bool } }
		Library struct {
			Template struct {
				Value  string
				Locked bool
			}
		}
	}
	json.NewDecoder(response.Body).Decode(&settings)
	if settings.Library.Template.Value != "{title}" || !settings.Library.Template.Locked || !settings.Auth.Registration.Locked {
		t.Errorf("settings = %+v, want the template and the registration the file sets, locked", settings)
	}
}

func post(t *testing.T, url, body string) []byte {
	t.Helper()
	response, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	if response.StatusCode >= 300 {
		t.Fatalf("POST %s = %d: %s", url, response.StatusCode, content)
	}
	return content
}
