package documents

import (
	"context"
	"io"
)

// StorageService keeps file contents under slash-separated paths relative to
// the storage root. Store never overwrites: it fails with fs.ErrExist when the
// path is taken, so callers pick another name instead of losing a file.
type StorageService interface {
	Store(ctx context.Context, path string, content io.Reader) error
	Delete(ctx context.Context, path string) error
}
