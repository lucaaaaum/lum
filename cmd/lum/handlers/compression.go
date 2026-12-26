package handlers

import (
	"compress/gzip"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// smallestCompressed is about what one network packet carries: a smaller
// answer arrives no sooner compressed.
const smallestCompressed = 1024

var compressors = sync.Pool{New: func() any {
	return gzip.NewWriter(io.Discard)
}}

// Compressed sends the text next answers with, such as the interface's
// scripts, the API's JSON and a book's chapters, compressed to the clients
// that take it (RFC 9110, content coding): they are several times smaller, and
// a phone waits for them on a slow network. Images, books and other formats
// that are compressed already go as they are, and so does every part of a file
// asked for by range, whose positions count the file's own bytes.
func Compressed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead || !takesGzip(r.Header.Values("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}
		response := &compressedResponse{ResponseWriter: w}
		defer response.close()
		next.ServeHTTP(response, r)
	})
}

func takesGzip(accepted []string) bool {
	for coding := range strings.SplitSeq(strings.Join(accepted, ","), ",") {
		name, parameters, _ := strings.Cut(coding, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		quality, weighted := strings.CutPrefix(strings.TrimSpace(parameters), "q=")
		if !weighted {
			return true
		}
		weight, err := strconv.ParseFloat(quality, 64)
		return err == nil && weight > 0
	}
	return false
}

// compressedResponse holds the status back until the first bytes of the body,
// which tell whether compressing them is worth it.
type compressedResponse struct {
	http.ResponseWriter
	status     int
	sent       bool
	compressor *gzip.Writer
}

func (w *compressedResponse) WriteHeader(status int) {
	if status < http.StatusOK {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	if w.status == 0 {
		w.status = status
	}
}

func (w *compressedResponse) Write(body []byte) (int, error) {
	if !w.sent {
		w.start(body)
	}
	if w.compressor != nil {
		return w.compressor.Write(body)
	}
	return w.ResponseWriter.Write(body)
}

func (w *compressedResponse) start(body []byte) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	header := w.Header()
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", http.DetectContentType(body))
	}
	if isText(header.Get("Content-Type")) {
		header.Add("Vary", "Accept-Encoding")
		if w.worthCompressing(len(body)) {
			w.compress()
		}
	}
	w.send()
}

func (w *compressedResponse) worthCompressing(size int) bool {
	header := w.Header()
	if length, err := strconv.Atoi(header.Get("Content-Length")); err == nil {
		size = length
	}
	return size >= smallestCompressed &&
		w.status != http.StatusPartialContent &&
		header.Get("Content-Encoding") == ""
}

// compress makes a strong ETag weak: it named the exact bytes of the body,
// which are now others, while it still tells whether the content changed.
func (w *compressedResponse) compress() {
	header := w.Header()
	header.Set("Content-Encoding", "gzip")
	header.Del("Content-Length")
	header.Del("Accept-Ranges")
	if etag := header.Get("ETag"); strings.HasPrefix(etag, `"`) {
		header.Set("ETag", "W/"+etag)
	}
	w.compressor = compressors.Get().(*gzip.Writer)
	w.compressor.Reset(w.ResponseWriter)
}

func (w *compressedResponse) send() {
	w.sent = true
	w.ResponseWriter.WriteHeader(w.status)
}

func isText(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	switch mediaType {
	case "application/json", "application/javascript", "application/xml", "application/wasm", "font/ttf":
		return true
	}
	return strings.HasPrefix(mediaType, "text/") ||
		strings.HasSuffix(mediaType, "+json") ||
		strings.HasSuffix(mediaType, "+xml")
}

// Flush sends what was written so far, for answers that arrive in parts.
func (w *compressedResponse) Flush() {
	if !w.sent {
		w.start(nil)
	}
	if w.compressor != nil {
		w.compressor.Flush()
	}
	http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *compressedResponse) close() {
	if w.compressor != nil {
		w.compressor.Close()
		compressors.Put(w.compressor)
		return
	}
	if !w.sent && w.status != 0 {
		w.send()
	}
}
