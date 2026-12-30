package documents

import (
	"errors"
	"fmt"
)

// CoverWidths are the widths, in pixels, a cover is also kept at, so a screen
// of them does not fetch every full image: the smallest fills a place on a
// shelf, and the largest the book's own screen, both on dense screens. They
// are few because each is a copy in storage.
var CoverWidths = []int{320, 640}

// ErrNotScalable is the answer of an ImageScaler for an image that has no
// smaller copy worth making.
var ErrNotScalable = errors.New("the image cannot be made smaller")

// ImageScaler makes an image narrower, keeping its proportions. It fails with
// ErrNotScalable for one already that narrow, or that it cannot draw.
type ImageScaler interface {
	Scale(image []byte, width int) (*Content, error)
}

// SmallCoverMediaType is the format of every small cover, whatever the
// original's.
const SmallCoverMediaType = "image/jpeg"

// SmallCoverPath is where the cover of the file with this SHA-256 is stored at
// one of CoverWidths. The digest names the content, so a copy never goes
// stale and Documents that share a File share it.
func SmallCoverPath(sha256 string, width int) string {
	return fmt.Sprintf("covers/%s/%s-%d.jpg", sha256[:2], sha256, width)
}

// SmallCoverPaths is everywhere the cover of a file may be stored.
func SmallCoverPaths(sha256 string) []string {
	paths := make([]string, 0, len(CoverWidths))
	for _, width := range CoverWidths {
		paths = append(paths, SmallCoverPath(sha256, width))
	}
	return paths
}
