package filesystem

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"lum/internal/domain/documents"
)

type FilesystemStorageService struct {
	root *os.Root
}

// os.Root confines every operation to the storage directory, so a crafted path
// ("../..", an absolute path or a symlink) cannot reach anything outside it.
func NewFilesystemStorageService(dir string) (*FilesystemStorageService, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &FilesystemStorageService{root: root}, nil
}

func (s *FilesystemStorageService) Close() error {
	return s.root.Close()
}

// Creating the final name with O_EXCL claims it atomically, so a concurrent
// upload to the same path fails instead of being overwritten by the rename.
// The rename then swaps in the complete file, so a partial write never shows
// up under the final name.
func (s *FilesystemStorageService) Store(ctx context.Context, path string, content io.Reader) error {
	name := filepath.FromSlash(path)
	if err := s.root.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	placeholder, err := s.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}
	placeholder.Close()

	if err := s.writeAndReplace(name, content); err != nil {
		s.root.Remove(name)
		s.removeEmptyDirs(filepath.Dir(name))
		return err
	}
	return nil
}

func (s *FilesystemStorageService) writeAndReplace(name string, content io.Reader) error {
	tmp := filepath.Join(filepath.Dir(name), ".lum-upload-"+uuid.NewString())
	f, err := s.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, content)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = s.root.Rename(tmp, name)
	}
	if err != nil {
		s.root.Remove(tmp)
	}
	return err
}

func (s *FilesystemStorageService) Open(ctx context.Context, path string) (documents.StoredFile, error) {
	return s.root.Open(filepath.FromSlash(path))
}

// A hard link shares the bytes without copying them. Filesystems without hard
// links get a copy, which Store writes as carefully as an upload.
func (s *FilesystemStorageService) Link(ctx context.Context, path, newPath string) error {
	name, newName := filepath.FromSlash(path), filepath.FromSlash(newPath)
	if err := s.root.MkdirAll(filepath.Dir(newName), 0o750); err != nil {
		return err
	}
	err := s.root.Link(name, newName)
	if err == nil || errors.Is(err, fs.ErrExist) {
		return err
	}
	source, openErr := s.root.Open(name)
	if openErr != nil {
		s.removeEmptyDirs(filepath.Dir(newName))
		return openErr
	}
	defer source.Close()
	return s.Store(ctx, newPath, source)
}

func (s *FilesystemStorageService) Delete(ctx context.Context, path string) error {
	name := filepath.FromSlash(path)
	if err := s.root.Remove(name); err != nil {
		return err
	}
	s.removeEmptyDirs(filepath.Dir(name))
	return nil
}

// removeEmptyDirs climbs towards the root removing directories until one
// still holds something, so moving a library's files leaves no empty author
// or work directories behind.
func (s *FilesystemStorageService) removeEmptyDirs(dir string) {
	for dir != "." && s.root.Remove(dir) == nil {
		dir = filepath.Dir(dir)
	}
}
