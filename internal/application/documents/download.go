package documents

import (
	"path"
	"strings"
	"unicode"

	"lum/ent"
)

// maxFileNameBytes is the longest file name ext4, NTFS and APFS all accept.
const maxFileNameBytes = 255

// DownloadName is the file name a download of the Document suggests, named
// as calibre names its files, "Title - Author & Author", from the Document's
// own catalog data; the name it was uploaded with when it is uncataloged, and
// its id when it has neither. The extension always follows the stored media
// type. It needs the Document's File loaded, and its Manifestation as
// WithManifestationSummary loads it.
func DownloadName(d *ent.Document) string {
	extension := path.Ext(d.Edges.File.Path)
	maxStemBytes := maxFileNameBytes - len(extension)
	for _, stem := range []string{catalogStem(d.Edges.Manifestation), uploadStem(d.OriginalFilename)} {
		if stem = safeStem(stem, maxStemBytes); stem != "" {
			return stem + extension
		}
	}
	return d.ID.String() + extension
}

func catalogStem(m *ent.Manifestation) string {
	if m == nil {
		return ""
	}
	summary := ManifestationSummaryFromEntity(m)
	names := make([]string, len(summary.Authors))
	for i, author := range summary.Authors {
		names[i] = author.Name
	}
	if len(names) == 0 {
		return summary.Title
	}
	return summary.Title + " - " + strings.Join(names, " & ")
}

func uploadStem(filename string) string {
	return strings.TrimSuffix(filename, path.Ext(filename))
}

// Characters Windows forbids in file names, and path separators everywhere,
// become "_", as calibre does; trailing dots and spaces are dropped because
// Windows drops them too.
func safeStem(stem string, maxBytes int) string {
	stem = strings.Map(func(r rune) rune {
		switch {
		case strings.ContainsRune(`<>:"/\|?*`, r):
			return '_'
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, stem)
	stem = strings.Join(strings.Fields(stem), " ")
	stem = truncate(stem, maxBytes)
	return strings.TrimRight(stem, ". ")
}
