// Package pdf reads PDF files as publications for lum's reader: each page is
// a unit of its own, sent as a PDF holding that page alone, which the reader
// draws.
package pdf

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

	"lum/internal/domain/documents"
)

const mediaType = "application/pdf"

// A PDF measures pages in points, 72 to the inch; CSS pixels are 96 to the
// inch.
const pixelsPerPoint = 96.0 / 72.0

type Format struct{}

func NewFormat() Format {
	return Format{}
}

// Publication lists every page in order, with the size it is shown at, and
// the PDF's outline as the table of contents.
func (Format) Publication(ctx context.Context, r io.ReaderAt, size int64) (*documents.Publication, error) {
	pdf, err := open(ctx, r, size)
	if err != nil {
		return nil, err
	}
	pages, textless, err := pagesOf(ctx, pdf)
	if err != nil {
		return nil, unreadable(err)
	}
	return &documents.Publication{
		Layout:          documents.LayoutFixed,
		Direction:       directionOf(pdf),
		Textless:        textless,
		ReadingOrder:    pages,
		TableOfContents: tableOfContents(ctx, pdf),
	}, nil
}

// open reads the file with pdfcpu's built-in configuration, never one on
// disk. A file locked by a password to open it is unreadable; one that only
// restricts what may be done with it opens like any other. pdfcpu's optimizing
// pass is skipped: it rewrites the whole file, which takes most of the time
// and changes nothing in a page taken out of it.
func open(ctx context.Context, r io.ReaderAt, size int64) (*model.Context, error) {
	pdf, err := api.ReadAndValidate(ctx, io.NewSectionReader(r, 0, size), model.NewStatelessConfiguration())
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, unreadable(err)
	}
	return pdf, nil
}

func unreadable(err error) error {
	return fmt.Errorf("%w: %w", documents.ErrUnreadable, err)
}

// pagesOf measures each page by its crop box, the region viewers show, turned
// as the page asks to be, and tells whether none of them holds text. Each page
// is read on its own, since pdfcpu's PageBoundaries lets a page's crop box leak
// into the pages after it.
func pagesOf(ctx context.Context, pdf *model.Context) ([]documents.Unit, bool, error) {
	pages := make([]documents.Unit, pdf.PageCount)
	textless := true
	for i := range pages {
		_, _, attributes, err := pdf.PageDict(ctx, i+1, false)
		if err != nil {
			return nil, false, err
		}
		if textless && hasFonts(pdf, attributes.Resources, formDepth) {
			textless = false
		}
		box := attributes.CropBox
		if box == nil {
			box = attributes.MediaBox
		}
		if box == nil {
			return nil, false, fmt.Errorf("page %d has no size", i+1)
		}
		width, height := box.Width(), box.Height()
		if attributes.Rotate%180 != 0 {
			width, height = height, width
		}
		pages[i] = documents.Unit{
			Id:        strconv.Itoa(i + 1),
			MediaType: mediaType,
			Linear:    true,
			Width:     width * pixelsPerPoint,
			Height:    height * pixelsPerPoint,
		}
	}
	return pages, textless, nil
}

// How deep into forms drawn on a page hasFonts looks: a scanner's page is an
// image, a page of text names its fonts itself or in the form that draws it.
const formDepth = 2

// hasFonts tells whether resources name a font, which any text needs, on the
// page or in a form it draws.
func hasFonts(pdf *model.Context, resources types.Dict, depth int) bool {
	if resources == nil {
		return false
	}
	if fonts, err := pdf.DereferenceDict(resources["Font"]); err == nil && len(fonts) > 0 {
		return true
	}
	if depth == 0 {
		return false
	}
	objects, err := pdf.DereferenceDict(resources["XObject"])
	if err != nil {
		return false
	}
	for _, object := range objects {
		form, _, err := pdf.DereferenceStreamDict(object)
		if err != nil || form == nil || form.Subtype() == nil || *form.Subtype() != "Form" {
			continue
		}
		inner, err := pdf.DereferenceDict(form.Dict["Resources"])
		if err == nil && hasFonts(pdf, inner, depth-1) {
			return true
		}
	}
	return false
}

// directionOf reads the viewer preference a right-to-left book sets, the
// only place a PDF says in which order its pages progress.
func directionOf(pdf *model.Context) documents.Direction {
	catalog, err := pdf.Catalog()
	if err != nil {
		return documents.DirectionAuto
	}
	preferences, err := pdf.DereferenceDict(catalog["ViewerPreferences"])
	if err != nil || preferences == nil {
		return documents.DirectionAuto
	}
	switch direction := preferences.NameEntry("Direction"); {
	case direction == nil:
		return documents.DirectionAuto
	case *direction == "R2L":
		return documents.DirectionRightToLeft
	default:
		return documents.DirectionLeftToRight
	}
}

// tableOfContents reads the PDF's outline. Unlike pdfcpu's Bookmarks, it
// keeps an entry that leads nowhere, which only groups the ones under it, and
// a broken outline costs the book its table of contents, never its pages.
func tableOfContents(ctx context.Context, pdf *model.Context) []documents.Heading {
	catalog, err := pdf.Catalog()
	if err != nil {
		return nil
	}
	outlines, err := pdf.DereferenceDict(catalog["Outlines"])
	if err != nil || outlines == nil {
		return nil
	}
	if err := pdf.LocateNameTree("Dests", false); err != nil {
		return nil
	}
	headings, err := headingsFrom(ctx, pdf, outlines["First"], map[int]bool{})
	if err != nil {
		return nil
	}
	return headings
}

// headingsFrom reads an entry of the outline and the ones after it. visited
// stops an outline whose entries lead back to one another.
func headingsFrom(ctx context.Context, pdf *model.Context, first types.Object, visited map[int]bool) ([]documents.Heading, error) {
	var headings []documents.Heading
	for next := first; next != nil; {
		ref, ok := next.(types.IndirectRef)
		if !ok || visited[ref.ObjectNumber.Value()] {
			break
		}
		visited[ref.ObjectNumber.Value()] = true
		entry, err := pdf.DereferenceDict(ref)
		if err != nil || entry == nil {
			return nil, fmt.Errorf("outline entry %s: %w", ref, err)
		}
		children, err := headingsFrom(ctx, pdf, entry["First"], visited)
		if err != nil {
			return nil, err
		}
		heading := documents.Heading{Title: titleOf(pdf, entry), UnitId: unitOf(ctx, pdf, entry), Children: children}
		if heading.Title != "" || len(children) > 0 {
			headings = append(headings, heading)
		}
		next = entry["Next"]
	}
	return headings, nil
}

func titleOf(pdf *model.Context, entry types.Dict) string {
	title, err := pdf.Dereference(entry["Title"])
	if err != nil || title == nil {
		return ""
	}
	text, err := model.Text(title)
	if err != nil {
		return ""
	}
	return strings.Join(strings.Fields(text), " ")
}

// unitOf answers the page an entry leads to, through its destination or an
// action going to one, and nothing when it leads elsewhere.
func unitOf(ctx context.Context, pdf *model.Context, entry types.Dict) string {
	destination, found := entry["Dest"]
	if !found {
		action, err := pdf.DereferenceDict(entry["A"])
		if err != nil || action == nil || action.NameEntry("S") == nil || *action.NameEntry("S") != "GoTo" {
			return ""
		}
		destination = action["D"]
	}
	destination, err := pdf.Dereference(destination)
	if err != nil || destination == nil {
		return ""
	}
	page, err := pdfcpu.PageNrFromDestination(ctx, pdf, destination)
	if err != nil || page < 1 || page > pdf.PageCount {
		return ""
	}
	return strconv.Itoa(page)
}

// Unit sends a page as a PDF of its own, which carries the fonts and images
// the page uses and nothing else of the file: not the document's actions,
// and not the actions the page runs when it opens or closes, since lum never
// runs a book's code.
func (Format) Unit(ctx context.Context, r io.ReaderAt, size int64, id string) (*documents.Content, error) {
	pdf, err := open(ctx, r, size)
	if err != nil {
		return nil, err
	}
	number, err := strconv.Atoi(id)
	if err != nil || strconv.Itoa(number) != id || number < 1 || number > pdf.PageCount {
		return nil, documents.ErrNotInPublication
	}
	pageDict, _, _, err := pdf.PageDict(ctx, number, false)
	if err != nil {
		return nil, unreadable(err)
	}
	pageDict.Delete("AA")
	page, err := pdfcpu.ExtractPages(ctx, pdf, []int{number}, false)
	if err != nil {
		return nil, unreadable(err)
	}
	var body bytes.Buffer
	if err := api.WriteContext(ctx, page, &body); err != nil {
		return nil, unreadable(err)
	}
	return &documents.Content{MediaType: mediaType, Body: body.Bytes()}, nil
}

// Resource answers nothing: a page carries everything it needs.
func (Format) Resource(ctx context.Context, r io.ReaderAt, size int64, id string) (*documents.Content, error) {
	return nil, documents.ErrNotInPublication
}

// Cover answers nothing yet: a PDF's cover is its first page, which lum
// cannot draw as an image without a renderer.
func (Format) Cover(ctx context.Context, r io.ReaderAt, size int64) (*documents.Content, error) {
	return nil, documents.ErrNotInPublication
}
