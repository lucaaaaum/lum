package handlers

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// immutableAssets holds the files the interface's build names after their
// contents, so a new build never reuses a name and browsers may keep them.
const immutableAssets = "_app/immutable/"

const indexPage = "index.html"

// Interface serves the web interface from files, a single-page application:
// a path that names no file gets its index page, which routes it in the
// browser.
func Interface(files fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if !isFile(files, name) {
			name = indexPage
		}
		if !isFile(files, name) {
			http.Error(w, "The web interface was not built into this lum: run `npm run build` in web/ and build lum again.", http.StatusNotFound)
			return
		}
		if strings.HasPrefix(name, immutableAssets) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFileFS(w, r, files, name)
	})
}

func isFile(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)
	return err == nil && !info.IsDir()
}
