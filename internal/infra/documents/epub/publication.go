// Package epub reads EPUB 2 and EPUB 3 files as publications for lum's
// reader.
package epub

import (
	"context"
	"fmt"
	"io"
	"strings"

	"lum/internal/domain/documents"
)

type Format struct{}

func NewFormat() Format {
	return Format{}
}

// Publication reads every unit of the reading order, to count its characters
// and list the resources it needs.
func (Format) Publication(ctx context.Context, r io.ReaderAt, size int64) (*documents.Publication, error) {
	b, err := open(r, size)
	if err != nil {
		return nil, err
	}
	publication := &documents.Publication{Layout: b.layout, Direction: b.direction, Language: b.language}
	var resources idSet
	for _, s := range b.spine {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		unit := documents.Unit{Id: s.item.id, MediaType: unitMediaType(s.item), Linear: s.linear}
		if isMarkup(s.item.mediaType) {
			m, err := b.markupOf(s.item)
			if err != nil {
				return nil, err
			}
			unit.Characters, unit.Resources = m.characters, m.resources
			resources.add(m.resources...)
		}
		publication.ReadingOrder = append(publication.ReadingOrder, unit)
	}
	for _, id := range resources.ids {
		it := b.items[id]
		width, height := b.size(it)
		publication.Resources = append(publication.Resources, documents.Resource{
			Id:        id,
			MediaType: it.mediaType,
			Width:     width,
			Height:    height,
			Loading:   loading(it.mediaType),
		})
	}
	publication.TableOfContents = b.tableOfContents()
	return publication, nil
}

func (b *book) markupOf(it *item) (*markup, error) {
	raw, err := b.read(it)
	if err != nil {
		return nil, err
	}
	m, err := b.rewriteMarkup(it.path, raw)
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", it.path, err)
	}
	return m, nil
}

func isMarkup(mediaType string) bool {
	switch mediaType {
	case "application/xhtml+xml", "image/svg+xml", "text/html":
		return true
	}
	return false
}

// unitMediaType answers what the reader receives: a unit declared as HTML is
// rewritten as XHTML like any other.
func unitMediaType(it *item) string {
	if it.mediaType == "text/html" {
		return "application/xhtml+xml"
	}
	return contentType(it.mediaType)
}

func contentType(mediaType string) string {
	if mediaType == "" {
		return "application/octet-stream"
	}
	return mediaType
}

// Stylesheets and fonts are needed before the text can be laid out; the
// rest can wait until it comes close to the screen.
func loading(mediaType string) documents.Loading {
	if mediaType == "text/css" || strings.HasPrefix(mediaType, "font/") || strings.Contains(mediaType, "font") || mediaType == "application/vnd.ms-opentype" {
		return documents.LoadingEager
	}
	return documents.LoadingLazy
}

// unsafeMediaType tells files the reader never receives, since lum never
// runs a book's code.
func unsafeMediaType(mediaType string) bool {
	return strings.Contains(mediaType, "javascript") || strings.Contains(mediaType, "ecmascript")
}

func (Format) Unit(ctx context.Context, r io.ReaderAt, size int64, id string) (*documents.Content, error) {
	b, err := open(r, size)
	if err != nil {
		return nil, err
	}
	it := b.items[id]
	if it == nil || !it.unit {
		return nil, documents.ErrNotInPublication
	}
	return b.content(it, unitMediaType(it))
}

func (Format) Resource(ctx context.Context, r io.ReaderAt, size int64, id string) (*documents.Content, error) {
	b, err := open(r, size)
	if err != nil {
		return nil, err
	}
	it := b.items[id]
	if it == nil || unsafeMediaType(it.mediaType) {
		return nil, documents.ErrNotInPublication
	}
	return b.content(it, contentType(it.mediaType))
}

func (Format) Cover(ctx context.Context, r io.ReaderAt, size int64) (*documents.Content, error) {
	b, err := open(r, size)
	if err != nil {
		return nil, err
	}
	if b.cover == nil {
		return nil, documents.ErrNotInPublication
	}
	return b.content(b.cover, contentType(b.cover.mediaType))
}

func (b *book) content(it *item, mediaType string) (*documents.Content, error) {
	switch {
	case it.mediaType == "text/css":
		sheet, err := b.styleSheetOf(it)
		if err != nil {
			return nil, err
		}
		return &documents.Content{MediaType: mediaType, Body: []byte(sheet.text)}, nil
	case isMarkup(it.mediaType):
		m, err := b.markupOf(it)
		if err != nil {
			return nil, err
		}
		return &documents.Content{MediaType: mediaType, Body: m.text}, nil
	}
	raw, err := b.read(it)
	if err != nil {
		return nil, err
	}
	return &documents.Content{MediaType: mediaType, Body: raw}, nil
}
