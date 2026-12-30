package handlers

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTextGoesCompressedToWhoTakesIt(t *testing.T) {
	long := strings.Repeat("Ao vencedor, as batatas. ", 200)
	tests := []struct {
		name        string
		method      string
		accept      string
		contentType string
		body        string
		status      int
		compressed  bool
	}{
		{"a script", http.MethodGet, "gzip, deflate, br", "text/javascript; charset=utf-8", long, http.StatusOK, true},
		{"JSON", http.MethodGet, "br;q=1.0, gzip;q=0.8", "application/json", long, http.StatusOK, true},
		{"a problem", http.MethodGet, "gzip", "application/problem+json", long, http.StatusNotFound, true},
		{"a chapter", http.MethodGet, "GZIP", "application/xhtml+xml", long, http.StatusOK, true},
		{"a type left to detect", http.MethodGet, "gzip", "", long, http.StatusOK, true},
		{"an image", http.MethodGet, "gzip", "image/jpeg", long, http.StatusOK, false},
		{"a malformed type", http.MethodGet, "gzip", "text/", long, http.StatusOK, false},
		{"a short text", http.MethodGet, "gzip", "text/plain", "Capitu", http.StatusOK, false},
		{"a part of a file", http.MethodGet, "gzip", "text/plain", long, http.StatusPartialContent, false},
		{"a client that takes none", http.MethodGet, "", "text/plain", long, http.StatusOK, false},
		{"a client that refuses it", http.MethodGet, "gzip;q=0, br", "text/plain", long, http.StatusOK, false},
		{"only the headers", http.MethodHead, "gzip", "text/plain", long, http.StatusOK, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := Compressed(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.contentType != "" {
					w.Header().Set("Content-Type", tt.contentType)
				}
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			request := httptest.NewRequest(tt.method, "/", nil)
			request.Header.Set("Accept-Encoding", tt.accept)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != tt.status {
				t.Errorf("status = %d, want %d", response.Code, tt.status)
			}
			if got := response.Header().Get("Content-Encoding") == "gzip"; got != tt.compressed {
				t.Fatalf("compressed = %v, want %v", got, tt.compressed)
			}
			if tt.compressed && response.Body.Len() >= len(tt.body) {
				t.Errorf("sent %d bytes for a text of %d", response.Body.Len(), len(tt.body))
			}
			if got := bodySent(t, response); got != tt.body {
				t.Errorf("body = %.40q, want %.40q", got, tt.body)
			}
		})
	}
}

func bodySent(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	var body io.Reader = response.Body
	if response.Header().Get("Content-Encoding") == "gzip" {
		reader, err := gzip.NewReader(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = reader
	}
	sent, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(sent)
}

func TestACompressedAnswerIsStillRecognizedByItsETag(t *testing.T) {
	text := strings.Repeat("Verdade tropical. ", 200)
	handler := Compressed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"digest"`)
		http.ServeContent(w, r, "chapter.xhtml", time.Time{}, strings.NewReader(text))
	}))
	get := func(name, value string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Accept-Encoding", "gzip")
		request.Header.Set(name, value)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	first := get("Accept", "*/*")
	etag := first.Header().Get("ETag")
	if etag != `W/"digest"` {
		t.Errorf("ETag = %q, want a weak one", etag)
	}
	if first.Header().Get("Content-Length") != "" || first.Header().Get("Accept-Ranges") != "" {
		t.Errorf("headers still describe the uncompressed text: %v", first.Header())
	}
	if again := get("If-None-Match", etag); again.Code != http.StatusNotModified {
		t.Errorf("status with the ETag received = %d, want 304", again.Code)
	}
	part := get("Range", "bytes=0-1499")
	if part.Code != http.StatusPartialContent || part.Body.String() != text[:1500] {
		t.Errorf("a range answered %d with %d bytes, want 206 with the text's own 1500", part.Code, part.Body.Len())
	}
}

func TestAnAnswerSentInPartsArrivesAsItIsFlushed(t *testing.T) {
	part := strings.Repeat("Capítulo dos chapéus. ", 100)
	arrived := make(chan struct{})
	server := httptest.NewServer(Compressed(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, part)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("Flush() = %v", err)
		}
		<-arrived
		io.WriteString(w, part)
	})))
	defer server.Close()

	response, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if !response.Uncompressed {
		t.Error("the answer came uncompressed")
	}
	first := make([]byte, len(part))
	if _, err := io.ReadFull(response.Body, first); err != nil || string(first) != part {
		t.Fatalf("read %.40q (%v) before the rest was sent", first, err)
	}
	close(arrived)
	if rest, err := io.ReadAll(response.Body); err != nil || string(rest) != part {
		t.Errorf("read %.40q (%v) after the flush, want the second part", rest, err)
	}
}

func TestAnAnswerFlushedBeforeItsBodyGoesAsItIs(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	Compressed(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		http.NewResponseController(w).Flush()
		io.WriteString(w, "Helena")
	})).ServeHTTP(response, request)
	if response.Header().Get("Content-Encoding") != "" || response.Body.String() != "Helena" {
		t.Errorf("answered %q with %v", response.Body.String(), response.Header())
	}
}
