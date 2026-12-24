package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// interfaceDocument is the copy of the OpenAPI document the web interface
// generates its API client from.
const interfaceDocument = "../../web/src/lib/api/openapi.json"

var update = flag.Bool("update", false, "rewrite the interface's copy of the OpenAPI document")

// TestTheInterfaceKnowsTheAPI keeps the interface's client in step with the
// API: any change to an operation fails here until the copy is rewritten
// with `go test ./cmd/lum -run TestTheInterfaceKnowsTheAPI -update`.
func TestTheInterfaceKnowsTheAPI(t *testing.T) {
	addr := freeAddr(t)
	getenv := configuredIn(t, t.TempDir(), fmt.Sprintf("[server]\naddr = %q\n[metadata]\nsources = []\n[library]\nlayout = \"flat\"\n", addr))
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- run(ctx, getenv, os.ReadFile, strings.NewReader("")) }()
	t.Cleanup(func() {
		cancel()
		<-stopped
	})
	url := "http://" + addr + "/api/v1/openapi.json"
	waitUntilServing(t, url, stopped)

	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	served, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	document, err := withoutBuildVersion(served)
	if err != nil {
		t.Fatal(err)
	}

	if *update {
		if err := os.WriteFile(interfaceDocument, document, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	copied, err := os.ReadFile(interfaceDocument)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(copied, document) {
		t.Errorf("%s differs from the API's OpenAPI document; rewrite it with `go test ./cmd/lum -run TestTheInterfaceKnowsTheAPI -update`", interfaceDocument)
	}
}

// withoutBuildVersion drops the version of the build, which changes with
// every commit while the API stays the same, and indents the document so
// its changes read well in a diff.
func withoutBuildVersion(served []byte) ([]byte, error) {
	var document map[string]any
	if err := json.Unmarshal(served, &document); err != nil {
		return nil, err
	}
	if info, ok := document["info"].(map[string]any); ok {
		info["version"] = "v1"
	}
	indented, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(indented, '\n'), nil
}
