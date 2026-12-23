package metadata

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"lum/internal/domain/documents"
)

const (
	containerPath           = "META-INF/container.xml"
	packageDocumentType     = "application/oebps-package+xml"
	maxPackageDocumentBytes = 16 << 20
)

type EPubMetadataExtractor struct {
}

func NewEPUBMetadataExtractor() *EPubMetadataExtractor {
	return &EPubMetadataExtractor{}
}

func (me EPubMetadataExtractor) Extract(ctx context.Context, r io.ReaderAt, size int64) (*documents.Metadata, error) {
	archive, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("epub: open archive: %w", err)
	}
	packagePath, err := findPackageDocument(archive)
	if err != nil {
		return nil, err
	}
	var pkg opfPackage
	if err := decodeXML(archive, packagePath, &pkg); err != nil {
		return nil, fmt.Errorf("epub: read package document: %w", err)
	}
	return toMetadata(pkg.Metadata), nil
}

type container struct {
	Rootfiles []struct {
		FullPath  string `xml:"full-path,attr"`
		MediaType string `xml:"media-type,attr"`
	} `xml:"rootfiles>rootfile"`
}

func findPackageDocument(archive fs.FS) (string, error) {
	var c container
	if err := decodeXML(archive, containerPath, &c); err != nil {
		return "", fmt.Errorf("epub: read container: %w", err)
	}
	for _, rootfile := range c.Rootfiles {
		if rootfile.MediaType == packageDocumentType && rootfile.FullPath != "" {
			return rootfile.FullPath, nil
		}
	}
	return "", errors.New("epub: container declares no package document")
}

// The archive comes from an upload, so a small entry could inflate to
// gigabytes; the cap stops a decompression bomb before it fills memory.
func decodeXML(archive fs.FS, name string, v any) error {
	f, err := archive.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return xml.NewDecoder(io.LimitReader(f, maxPackageDocumentBytes)).Decode(v)
}

type opfPackage struct {
	Metadata opfMetadata `xml:"metadata"`
}

type opfMetadata struct {
	Titles       []dcElement `xml:"http://purl.org/dc/elements/1.1/ title"`
	Creators     []dcElement `xml:"http://purl.org/dc/elements/1.1/ creator"`
	Contributors []dcElement `xml:"http://purl.org/dc/elements/1.1/ contributor"`
	Languages    []dcElement `xml:"http://purl.org/dc/elements/1.1/ language"`
	Publishers   []dcElement `xml:"http://purl.org/dc/elements/1.1/ publisher"`
	Dates        []dcElement `xml:"http://purl.org/dc/elements/1.1/ date"`
	Identifiers  []dcElement `xml:"http://purl.org/dc/elements/1.1/ identifier"`
	Descriptions []dcElement `xml:"http://purl.org/dc/elements/1.1/ description"`
	Metas        []opfMeta   `xml:"meta"`
	Links        []opfLink   `xml:"link"`
}

// EPUB 2 qualifies Dublin Core elements with opf: attributes, EPUB 3 with
// <meta refines="#id"> elements, so both are read.
type dcElement struct {
	Id     string `xml:"id,attr"`
	Role   string `xml:"http://www.idpf.org/2007/opf role,attr"`
	FileAs string `xml:"http://www.idpf.org/2007/opf file-as,attr"`
	Scheme string `xml:"http://www.idpf.org/2007/opf scheme,attr"`
	Event  string `xml:"http://www.idpf.org/2007/opf event,attr"`
	Value  string `xml:",chardata"`
}

// EPUB 2 writes a meta as name and content, EPUB 3 as property and text.
type opfMeta struct {
	Refines  string `xml:"refines,attr"`
	Property string `xml:"property,attr"`
	Scheme   string `xml:"scheme,attr"`
	Value    string `xml:",chardata"`
	Name     string `xml:"name,attr"`
	Content  string `xml:"content,attr"`
}

type opfLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
}

func toMetadata(m opfMetadata) *documents.Metadata {
	refinements := indexRefinements(m.Metas)
	md := &documents.Metadata{
		Publisher:   firstValue(m.Publishers),
		Date:        publicationDate(m.Dates),
		Description: strings.TrimSpace(firstValue(m.Descriptions)),
	}
	for _, title := range m.Titles {
		value := collapseSpaces(title.Value)
		if value == "" {
			continue
		}
		if titleType, _ := refinements.lookup(title.Id, "title-type"); titleType.Value == "subtitle" {
			if md.Subtitle == "" {
				md.Subtitle = value
			}
			continue
		}
		md.Titles = append(md.Titles, value)
	}
	for _, creator := range m.Creators {
		if c, ok := toContributor(creator, true, refinements); ok {
			md.Contributors = append(md.Contributors, c)
		}
	}
	for _, contributor := range m.Contributors {
		if c, ok := toContributor(contributor, false, refinements); ok {
			md.Contributors = append(md.Contributors, c)
		}
	}
	for _, language := range m.Languages {
		if value := collapseSpaces(language.Value); value != "" {
			md.Languages = append(md.Languages, value)
		}
	}
	for _, identifier := range m.Identifiers {
		if id, ok := toIdentifier(identifier, refinements); ok {
			md.Identifiers = append(md.Identifiers, id)
		}
	}
	md.Accessibility = toAccessibility(m.Metas, m.Links)
	return md
}

// toAccessibility reads the metadata EPUB Accessibility 1.1 asks for, in
// EPUB 3's form and in the name and content EPUB 2 files carry it in. A
// property that refines another element describes a part, never the whole
// publication, except what describes the certifier.
func toAccessibility(metas []opfMeta, links []opfLink) documents.Accessibility {
	var a documents.Accessibility
	for _, meta := range metas {
		property, value := meta.Property, meta.Value
		if property == "" {
			property, value = meta.Name, meta.Content
		}
		value = collapseSpaces(value)
		if value == "" || (meta.Refines != "" && !strings.HasPrefix(property, "a11y:certifier")) {
			continue
		}
		switch property {
		case "schema:accessMode":
			a.AccessModes = append(a.AccessModes, value)
		case "schema:accessModeSufficient":
			a.AccessModesSufficient = append(a.AccessModesSufficient, strings.Split(value, ","))
		case "schema:accessibilityFeature":
			a.Features = append(a.Features, value)
		case "schema:accessibilityHazard":
			a.Hazards = append(a.Hazards, value)
		case "schema:accessibilitySummary":
			a.Summary = value
		case "dcterms:conformsTo":
			a.ConformsTo = append(a.ConformsTo, value)
		case "a11y:certifiedBy":
			a.CertifiedBy = value
		case "a11y:certifierCredential":
			a.CertifierCredential = value
		}
	}
	for _, link := range links {
		switch href := strings.TrimSpace(link.Href); link.Rel {
		case "dcterms:conformsTo":
			a.ConformsTo = append(a.ConformsTo, href)
		case "a11y:certifierReport":
			if strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "http://") {
				a.CertifierReport = href
			}
		}
	}
	return a
}

type refinements map[string]map[string][]opfMeta

func indexRefinements(metas []opfMeta) refinements {
	index := refinements{}
	for _, meta := range metas {
		id, ok := strings.CutPrefix(meta.Refines, "#")
		if !ok || meta.Property == "" {
			continue
		}
		if index[id] == nil {
			index[id] = map[string][]opfMeta{}
		}
		meta.Value = collapseSpaces(meta.Value)
		index[id][meta.Property] = append(index[id][meta.Property], meta)
	}
	return index
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func firstValue(elements []dcElement) string {
	for _, e := range elements {
		if value := collapseSpaces(e.Value); value != "" {
			return value
		}
	}
	return ""
}

// EPUB 2 files often list several dates (creation, modification) told apart by
// opf:event; only the publication date describes the edition.
func publicationDate(dates []dcElement) string {
	for _, date := range dates {
		if date.Event == "" || strings.EqualFold(date.Event, "publication") {
			if value := collapseSpaces(date.Value); value != "" {
				return value
			}
		}
	}
	return ""
}

func (r refinements) lookup(id, property string) (opfMeta, bool) {
	if metas := r.lookupAll(id, property); len(metas) > 0 {
		return metas[0], true
	}
	return opfMeta{}, false
}

func (r refinements) lookupAll(id, property string) []opfMeta {
	if id == "" {
		return nil
	}
	return r[id][property]
}

func toContributor(e dcElement, creator bool, refinements refinements) (documents.Contributor, bool) {
	name := collapseSpaces(e.Value)
	if name == "" {
		return documents.Contributor{}, false
	}
	c := documents.Contributor{
		Name:     name,
		SortName: collapseSpaces(e.FileAs),
		Creator:  creator,
	}
	if fileAs, ok := refinements.lookup(e.Id, "file-as"); ok && fileAs.Value != "" {
		c.SortName = fileAs.Value
	}
	if role := collapseSpaces(e.Role); role != "" {
		c.Roles = append(c.Roles, documents.Role{Value: role})
	}
	for _, role := range refinements.lookupAll(e.Id, "role") {
		if role.Value != "" {
			c.Roles = append(c.Roles, documents.Role{Value: role.Value, Scheme: role.Scheme})
		}
	}
	return c, true
}

var identifierPrefixes = []struct {
	prefix string
	scheme string
}{
	{"urn:isbn:", "isbn"},
	{"isbn:", "isbn"},
	{"urn:issn:", "issn"},
	{"urn:doi:", "doi"},
	{"doi:", "doi"},
	{"urn:uuid:", "uuid"},
}

// ONIX code list 5: 02 is ISBN-10, 15 is ISBN-13, 06 is DOI.
var onixIdentifierTypes = map[string]string{
	"02": "isbn",
	"15": "isbn",
	"06": "doi",
}

func toIdentifier(e dcElement, refinements refinements) (documents.Identifier, bool) {
	value := collapseSpaces(e.Value)
	if value == "" {
		return documents.Identifier{}, false
	}
	lower := strings.ToLower(value)
	for _, p := range identifierPrefixes {
		if strings.HasPrefix(lower, p.prefix) {
			return documents.Identifier{Scheme: p.scheme, Value: value[len(p.prefix):]}, true
		}
	}
	if e.Scheme != "" {
		return documents.Identifier{Scheme: strings.ToLower(e.Scheme), Value: value}, true
	}
	if idType, ok := refinements.lookup(e.Id, "identifier-type"); ok && idType.Scheme == "onix:codelist5" {
		return documents.Identifier{Scheme: onixIdentifierTypes[idType.Value], Value: value}, true
	}
	return documents.Identifier{Value: value}, true
}
