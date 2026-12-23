package epub

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"slices"
	"strings"

	"golang.org/x/text/encoding/htmlindex"

	"lum/internal/domain/documents"
)

const (
	containerPath       = "META-INF/container.xml"
	encryptionPath      = "META-INF/encryption.xml"
	packageDocumentType = "application/oebps-package+xml"
	// The archive comes from an upload, so a small entry could inflate to
	// gigabytes; the cap stops a decompression bomb before it fills memory.
	maxEntryBytes = 64 << 20
)

// book is an EPUB opened for reading: its package document indexed by
// identifier and by path, and the archive's entries by name.
type book struct {
	entries   map[string]*zip.File
	items     map[string]*item
	byPath    map[string]*item
	spine     []spineItem
	ncxId     string
	layout    documents.Layout
	direction documents.Direction
	language  string
	// deobfuscate holds, by path, how to restore the fonts the publisher
	// obfuscated so they could not be copied out of the book by hand.
	deobfuscate map[string]func([]byte)
	styles      map[string]*styleSheet
	sizes       map[string][2]int
	cover       *item
}

type item struct {
	id         string
	path       string
	mediaType  string
	properties []string
	unit       bool
}

type spineItem struct {
	item   *item
	linear bool
}

func open(r io.ReaderAt, size int64) (*book, error) {
	archive, err := zip.NewReader(r, size)
	if err != nil {
		return nil, unreadable(err)
	}
	b := &book{
		entries: map[string]*zip.File{},
		items:   map[string]*item{},
		byPath:  map[string]*item{},
		styles:  map[string]*styleSheet{},
		sizes:   map[string][2]int{},
	}
	for _, f := range archive.File {
		b.entries[f.Name] = f
	}
	packagePath, err := b.packageDocumentPath()
	if err != nil {
		return nil, unreadable(err)
	}
	var pkg opfPackage
	if err := b.decode(packagePath, &pkg); err != nil {
		return nil, unreadable(fmt.Errorf("reading the package document: %w", err))
	}
	b.index(packagePath, pkg)
	if err := b.readEncryption(pkg); err != nil {
		return nil, unreadable(err)
	}
	return b, nil
}

func unreadable(err error) error {
	return fmt.Errorf("%w: %w", documents.ErrUnreadable, err)
}

type container struct {
	Rootfiles []struct {
		FullPath  string `xml:"full-path,attr"`
		MediaType string `xml:"media-type,attr"`
	} `xml:"rootfiles>rootfile"`
}

func (b *book) packageDocumentPath() (string, error) {
	var c container
	if err := b.decode(containerPath, &c); err != nil {
		return "", fmt.Errorf("reading the container: %w", err)
	}
	for _, rootfile := range c.Rootfiles {
		if rootfile.MediaType == packageDocumentType && rootfile.FullPath != "" {
			return rootfile.FullPath, nil
		}
	}
	return "", errors.New("the container declares no package document")
}

func (b *book) decode(name string, v any) error {
	raw, err := b.readEntry(name)
	if err != nil {
		return err
	}
	return newDecoder(raw).Decode(v)
}

func (b *book) readEntry(name string) ([]byte, error) {
	f, found := b.entries[name]
	if !found {
		return nil, fmt.Errorf("%q is missing from the archive", name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	raw, err := io.ReadAll(io.LimitReader(rc, maxEntryBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxEntryBytes {
		return nil, fmt.Errorf("%q is larger than %d bytes", name, maxEntryBytes)
	}
	return raw, nil
}

// Older EPUBs declare legacy encodings, such as ISO-8859-1, which the XML
// decoder only reads through a converter.
func newDecoder(raw []byte) *xml.Decoder {
	d := xml.NewDecoder(bytes.NewReader(raw))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		encoding, err := htmlindex.Get(label)
		if err != nil {
			return nil, err
		}
		return encoding.NewDecoder().Reader(input), nil
	}
	return d
}

type opfPackage struct {
	UniqueIdentifier string `xml:"unique-identifier,attr"`
	Metadata         struct {
		Identifiers []struct {
			Id    string `xml:"id,attr"`
			Value string `xml:",chardata"`
		} `xml:"http://purl.org/dc/elements/1.1/ identifier"`
		Languages []string `xml:"http://purl.org/dc/elements/1.1/ language"`
		Metas     []struct {
			Property string `xml:"property,attr"`
			Name     string `xml:"name,attr"`
			Content  string `xml:"content,attr"`
			Value    string `xml:",chardata"`
		} `xml:"meta"`
	} `xml:"metadata"`
	Manifest []struct {
		Id         string `xml:"id,attr"`
		Href       string `xml:"href,attr"`
		MediaType  string `xml:"media-type,attr"`
		Properties string `xml:"properties,attr"`
	} `xml:"manifest>item"`
	Spine struct {
		Toc       string `xml:"toc,attr"`
		Direction string `xml:"page-progression-direction,attr"`
		Items     []struct {
			IdRef  string `xml:"idref,attr"`
			Linear string `xml:"linear,attr"`
		} `xml:"itemref"`
	} `xml:"spine"`
}

func (b *book) index(packagePath string, pkg opfPackage) {
	for _, entry := range pkg.Manifest {
		target, ok := resolve(packagePath, entry.Href)
		if !ok || entry.Id == "" || b.items[entry.Id] != nil || target.path == "" {
			continue
		}
		it := &item{
			id:         entry.Id,
			path:       target.path,
			mediaType:  strings.ToLower(strings.TrimSpace(entry.MediaType)),
			properties: strings.Fields(entry.Properties),
		}
		b.items[it.id] = it
		if b.byPath[it.path] == nil {
			b.byPath[it.path] = it
		}
	}
	for _, ref := range pkg.Spine.Items {
		it := b.items[ref.IdRef]
		if it == nil || it.unit {
			continue
		}
		it.unit = true
		b.spine = append(b.spine, spineItem{item: it, linear: ref.Linear != "no"})
	}
	b.cover = b.coverImage(pkg)
	b.ncxId = pkg.Spine.Toc
	b.layout = documents.LayoutReflowable
	for _, meta := range pkg.Metadata.Metas {
		if meta.Property == "rendition:layout" && strings.TrimSpace(meta.Value) == "pre-paginated" {
			b.layout = documents.LayoutFixed
		}
	}
	// The first language listed is the publication's main one.
	for _, language := range pkg.Metadata.Languages {
		if language = strings.TrimSpace(language); language != "" {
			b.language = language
			break
		}
	}
	switch pkg.Spine.Direction {
	case "ltr":
		b.direction = documents.DirectionLeftToRight
	case "rtl":
		b.direction = documents.DirectionRightToLeft
	default:
		b.direction = documents.DirectionAuto
	}
}

type reference struct {
	path     string
	fragment string
	external bool
	raw      string
}

// resolve reads a reference found in the file at base. References are URLs
// (RFC 3986) relative to the file that holds them; one that leaves the
// archive's root resolves to nothing.
func resolve(base, ref string) (reference, bool) {
	ref = strings.TrimSpace(ref)
	u, err := url.Parse(ref)
	if err != nil {
		target, fragment, _ := strings.Cut(ref, "#")
		u = &url.URL{Path: target, Fragment: fragment}
	}
	if u.Scheme != "" || u.Host != "" || u.Opaque != "" {
		return reference{external: true, raw: ref}, true
	}
	if u.Path == "" {
		return reference{path: base, fragment: u.Fragment}, true
	}
	var target string
	if strings.HasPrefix(u.Path, "/") {
		target = path.Clean(u.Path[1:])
	} else {
		target = path.Join(path.Dir(base), u.Path)
	}
	if target == ".." || strings.HasPrefix(target, "../") {
		return reference{}, false
	}
	return reference{path: target, fragment: u.Fragment}, true
}

// coverImage finds the cover as EPUB 3 declares it (the cover-image
// property), else as EPUB 2 does (a cover meta naming the item), else as the
// image the publisher named after it, which many files that declare none do.
func (b *book) coverImage(pkg opfPackage) *item {
	for _, entry := range pkg.Manifest {
		if it := b.items[entry.Id]; it != nil && isImage(it) && slices.Contains(it.properties, "cover-image") {
			return it
		}
	}
	for _, meta := range pkg.Metadata.Metas {
		if it := b.items[strings.TrimSpace(meta.Content)]; meta.Name == "cover" && it != nil && isImage(it) {
			return it
		}
	}
	for _, entry := range pkg.Manifest {
		it := b.items[entry.Id]
		if it == nil || !isImage(it) {
			continue
		}
		name := strings.ToLower(path.Base(it.path))
		if strings.Contains(strings.ToLower(it.id), "cover") || strings.Contains(name, "cover") {
			return it
		}
	}
	return nil
}

func isImage(it *item) bool {
	return strings.HasPrefix(it.mediaType, "image/")
}

type encryption struct {
	Data []struct {
		Method struct {
			Algorithm string `xml:"Algorithm,attr"`
		} `xml:"EncryptionMethod"`
		Reference struct {
			URI string `xml:"URI,attr"`
		} `xml:"CipherData>CipherReference"`
	} `xml:"EncryptedData"`
}

const (
	idpfObfuscation  = "http://www.idpf.org/2008/embedding"
	adobeObfuscation = "http://ns.adobe.com/pdf/enc#RC"
)

// Publishers obfuscate embedded fonts with the algorithms of the Open
// Container Format (OCF 3.3, section 4.4) and Adobe, which only shuffle their
// first bytes with a key from the book's identifier. Anything else listed in
// encryption.xml is real encryption, a DRM lum cannot open.
func (b *book) readEncryption(pkg opfPackage) error {
	b.deobfuscate = map[string]func([]byte){}
	if _, found := b.entries[encryptionPath]; !found {
		return nil
	}
	var enc encryption
	if err := b.decode(encryptionPath, &enc); err != nil {
		return fmt.Errorf("reading the encryption declarations: %w", err)
	}
	for _, data := range enc.Data {
		target, ok := resolve("", data.Reference.URI)
		if !ok || target.external {
			continue
		}
		switch data.Method.Algorithm {
		case idpfObfuscation:
			b.deobfuscate[target.path] = xorPrefix(idpfKey(pkg), 1040)
		case adobeObfuscation:
			if key := adobeKey(pkg); key != nil {
				b.deobfuscate[target.path] = xorPrefix(key, 1024)
			} else {
				b.deobfuscate[target.path] = nil
			}
		default:
			b.deobfuscate[target.path] = nil
		}
	}
	return nil
}

func idpfKey(pkg opfPackage) []byte {
	var identifier string
	for _, id := range pkg.Metadata.Identifiers {
		if id.Id == pkg.UniqueIdentifier {
			identifier = id.Value
		}
	}
	identifier = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, identifier)
	key := sha1.Sum([]byte(identifier))
	return key[:]
}

func adobeKey(pkg opfPackage) []byte {
	for _, id := range pkg.Metadata.Identifiers {
		value := strings.TrimSpace(id.Value)
		value = strings.TrimPrefix(strings.TrimPrefix(value, "urn:uuid:"), "uuid:")
		key, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
		if err == nil && len(key) == 16 {
			return key
		}
	}
	return nil
}

func xorPrefix(key []byte, length int) func([]byte) {
	return func(data []byte) {
		for i := 0; i < length && i < len(data); i++ {
			data[i] ^= key[i%len(key)]
		}
	}
}

// read returns an item's bytes as the publisher wrote them, deobfuscated.
func (b *book) read(it *item) ([]byte, error) {
	raw, err := b.readEntry(it.path)
	if err != nil {
		return nil, unreadable(err)
	}
	if restore, listed := b.deobfuscate[it.path]; listed {
		if restore == nil {
			return nil, unreadable(fmt.Errorf("%q is encrypted", it.path))
		}
		restore(raw)
	}
	return raw, nil
}
