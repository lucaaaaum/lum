package annotations

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/annotation"
	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/annotations"
	"lum/internal/domain/documents"
)

// ExportFormat is how an export of annotations is written.
type ExportFormat string

const (
	// ExportMarkdown is CommonMark (RFC 7763 and RFC 7764), for people.
	ExportMarkdown ExportFormat = "markdown"
	// ExportJsonLd is the W3C Web Annotation Data Model, in JSON-LD, for
	// other programs.
	ExportJsonLd ExportFormat = "json-ld"
)

func (ExportFormat) Values() []string {
	return []string{string(ExportMarkdown), string(ExportJsonLd)}
}

// MediaType is the media type of a file in the format.
func (f ExportFormat) MediaType() string {
	if f == ExportJsonLd {
		return `application/ld+json; profile="http://www.w3.org/ns/anno.jsonld"`
	}
	return "text/markdown; charset=utf-8; variant=CommonMark"
}

// Extension is the file name extension of the format.
func (f ExportFormat) Extension() string {
	if f == ExportJsonLd {
		return ".jsonld"
	}
	return ".md"
}

// Book holds the annotations of one Document, or of what is left of a
// removed one, as an export writes them.
type Book struct {
	// Id is the Document's, or the RemovedDocument's.
	Id        uuid.UUID
	Title     string
	Authors   []string
	MediaType string
	// File is the Document's, whose publication gives the Outline; nil for a
	// removed one.
	File    *ent.File
	Outline Outline
	// Annotations are in the order the book reads.
	Annotations []*ent.Annotation
}

// Exported gathers viewer's own annotations, bookmarks included, of one
// Document or, with documentId nil, of every Document they still reach and
// of those removed from the library, each book in the order it reads, the
// books by title. Their Outlines are left for the caller, which reads the
// publications.
func Exported(ctx context.Context, client *ent.Client, viewer *ent.User, documentId *uuid.UUID) ([]*Book, error) {
	query := client.Annotation.Query().Where(annotation.UserID(viewer.ID), reachedBy(viewer))
	if documentId != nil {
		query.Where(annotation.DocumentID(*documentId))
	}
	found, err := withCollections(query).
		WithDocument(func(q *ent.DocumentQuery) { appdocuments.WithManifestationSummary(q.WithFile()) }).
		WithRemovedDocument().
		Order(annotation.ByTotalProgression(), annotation.ByCreatedAt(), annotation.ByID()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	books := map[uuid.UUID]*Book{}
	var order []*Book
	for _, a := range found {
		book := bookOf(a)
		if kept, ok := books[book.Id]; ok {
			book = kept
		} else {
			books[book.Id] = book
			order = append(order, book)
		}
		book.Annotations = append(book.Annotations, a)
	}
	slices.SortStableFunc(order, func(a, b *Book) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)), cmp.Compare(a.Id.String(), b.Id.String()))
	})
	return order, nil
}

func bookOf(a *ent.Annotation) *Book {
	if removed := a.Edges.RemovedDocument; removed != nil {
		return &Book{Id: removed.ID, Title: removed.Title, Authors: removed.Authors}
	}
	d := a.Edges.Document
	book := &Book{Id: d.ID, Title: d.OriginalFilename}
	if d.Edges.File != nil {
		book.File = d.Edges.File
		book.MediaType = d.Edges.File.MediaType
	}
	if summary := appdocuments.DocumentSummaryFromEntity(d).Manifestation; summary != nil {
		book.Title = summary.Title
		for _, author := range summary.Authors {
			book.Authors = append(book.Authors, author.Name)
		}
	}
	return book
}

// Outline is what an export needs of a book's publication: where each unit is
// in its spine, and under which heading of its contents.
type Outline struct {
	spine    map[string]int
	headings []outlineHeading
}

type outlineHeading struct {
	title string
	unit  int
}

// OutlineOf reads an Outline from a publication.
func OutlineOf(p *documents.Publication) Outline {
	outline := Outline{spine: make(map[string]int, len(p.ReadingOrder))}
	for i, unit := range p.ReadingOrder {
		outline.spine[unit.Id] = i
	}
	var walk func([]documents.Heading)
	walk = func(headings []documents.Heading) {
		for _, h := range headings {
			if index, ok := outline.spine[h.UnitId]; ok && strings.TrimSpace(h.Title) != "" {
				outline.headings = append(outline.headings, outlineHeading{title: strings.TrimSpace(h.Title), unit: index})
			}
			walk(h.Children)
		}
	}
	walk(p.TableOfContents)
	slices.SortStableFunc(outline.headings, func(a, b outlineHeading) int { return cmp.Compare(a.unit, b.unit) })
	return outline
}

// Heading is the title of the last entry of the contents at or before a
// unit, as the reader names where a passage is; empty when there is none.
func (o Outline) Heading(unitId string) string {
	index, ok := o.spine[unitId]
	if !ok {
		return ""
	}
	heading := ""
	for _, h := range o.headings {
		if h.unit > index {
			break
		}
		heading = h.title
	}
	return heading
}

// Markdown writes books as CommonMark: a level-one heading per book, its
// authors, a level-two heading per entry of its contents, each highlight's
// passage as a block quote followed by its note, and each bookmark in bold,
// every annotation ending with its groups, its place and its date in
// emphasis. It uses no word of its own, so it reads the same in every
// language.
func Markdown(books []*Book, viewer *ent.User) []byte {
	var out bytes.Buffer
	for i, book := range books {
		if i > 0 {
			out.WriteString("\n")
		}
		fmt.Fprintf(&out, "# %s\n", inlineMarkdown(cmp.Or(book.Title, "—")))
		if len(book.Authors) > 0 {
			fmt.Fprintf(&out, "\n%s\n", inlineMarkdown(strings.Join(book.Authors, ", ")))
		}
		heading := ""
		for _, a := range book.Annotations {
			if h := book.Outline.Heading(a.UnitID); h != "" && h != heading {
				heading = h
				fmt.Fprintf(&out, "\n## %s\n", inlineMarkdown(h))
			}
			writeMarkdownAnnotation(&out, a, viewer)
		}
	}
	return out.Bytes()
}

func writeMarkdownAnnotation(out *bytes.Buffer, a *ent.Annotation, viewer *ent.User) {
	if a.Motivation == annotations.Bookmarking {
		fmt.Fprintf(out, "\n**%s**\n", inlineMarkdown(cmp.Or(a.Body, a.Exact, "—")))
	} else {
		out.WriteString("\n")
		for line := range strings.SplitSeq(a.Exact, "\n") {
			fmt.Fprintf(out, "> %s\n", inlineMarkdown(line))
		}
		if body := strings.TrimSpace(a.Body); body != "" {
			fmt.Fprintf(out, "\n%s\n", body)
		}
	}
	facts := []string{}
	for _, c := range collectionsIn(a) {
		facts = append(facts, inlineMarkdown(c.Name))
	}
	facts = append(facts, fmt.Sprintf("%d%%", int(a.TotalProgression*100)), a.CreatedAt.UTC().Format(time.DateOnly))
	fmt.Fprintf(out, "\n*%s*\n", strings.Join(facts, " · "))
}

// inlineMarkdown escapes the characters CommonMark would read as markup, so
// a passage or a name shows as it was written.
func inlineMarkdown(text string) string {
	var out strings.Builder
	for _, r := range strings.TrimSpace(text) {
		if strings.ContainsRune("\\`*_[]<>#|~!", r) {
			out.WriteRune('\\')
		}
		out.WriteRune(r)
	}
	return out.String()
}

// Generator is the software an export names as its generator.
type Generator struct {
	Name     string
	Homepage string
	Version  string
}

// The terms of the W3C Web Annotation Vocabulary and their selectors' specs.
const (
	webAnnotationContext = "http://www.w3.org/ns/anno.jsonld"
	epubCfiSpec          = "http://www.idpf.org/epub/linking/cfi/epub-cfi.html"
	pdfFragmentSpec      = "http://tools.ietf.org/rfc/rfc3778"
)

// JsonLd writes books as one W3C Web Annotation AnnotationCollection whose
// single page holds every annotation. Each targets its book by the URN of
// its lum identifier, with an EPUB CFI or a PDF page (RFC 3778) where the
// book's outline places it, and always a text quote, which finds the passage
// in any copy of the book. Notes are commenting bodies in Markdown, groups
// tagging bodies, a bookmark's name a describing body, and the color of a
// highlight's first group a CSS class of the target.
func JsonLd(books []*Book, viewer *ent.User, generator Generator, generated time.Time) ([]byte, error) {
	items := []map[string]any{}
	for _, book := range books {
		for _, a := range book.Annotations {
			items = append(items, webAnnotation(book, a, viewer))
		}
	}
	collection := map[string]any{
		"@context":  webAnnotationContext,
		"id":        urn(uuid.New()),
		"type":      "AnnotationCollection",
		"label":     exportLabel(books, viewer),
		"generator": generatorOf(generator),
		"generated": generated.UTC().Format(time.RFC3339),
		"total":     len(items),
	}
	if len(items) > 0 {
		collection["first"] = map[string]any{
			"id":         urn(uuid.New()),
			"type":       "AnnotationPage",
			"startIndex": 0,
			"items":      items,
		}
	}
	return json.MarshalIndent(collection, "", "  ")
}

func urn(id uuid.UUID) string {
	return id.URN()
}

func exportLabel(books []*Book, viewer *ent.User) string {
	who := cmp.Or(viewer.Name, viewer.Username)
	if len(books) == 1 {
		return fmt.Sprintf("%s · %s", cmp.Or(books[0].Title, "—"), who)
	}
	return who
}

func generatorOf(g Generator) map[string]any {
	generator := map[string]any{"type": "Software", "name": g.Name, "homepage": g.Homepage}
	if g.Version != "" {
		generator["name"] = g.Name + " " + g.Version
	}
	return generator
}

func webAnnotation(book *Book, a *ent.Annotation, viewer *ent.User) map[string]any {
	item := map[string]any{
		"id":         urn(a.ID),
		"type":       "Annotation",
		"motivation": string(a.Motivation),
		"created":    a.CreatedAt.UTC().Format(time.RFC3339),
		"modified":   a.UpdatedAt.UTC().Format(time.RFC3339),
		"creator":    map[string]any{"type": "Person", "name": cmp.Or(viewer.Name, viewer.Username), "nickname": viewer.Username},
	}
	if bodies := bodiesOf(a); len(bodies) > 0 {
		item["body"] = bodies
	}
	target := map[string]any{
		"type":     "SpecificResource",
		"source":   sourceOf(book),
		"selector": selectorsOf(book, a),
	}
	if collections := collectionsIn(a); len(collections) > 0 {
		class := "lum-" + strings.TrimPrefix(collections[0].Color, "#")
		target["styleClass"] = class
		item["stylesheet"] = map[string]any{
			"type":  "CssStylesheet",
			"value": fmt.Sprintf(".%s { background-color: %s; }", class, collections[0].Color),
		}
	}
	item["target"] = target
	return item
}

func bodiesOf(a *ent.Annotation) []map[string]any {
	var bodies []map[string]any
	if body := strings.TrimSpace(a.Body); body != "" {
		if a.Motivation == annotations.Bookmarking {
			bodies = append(bodies, map[string]any{"type": "TextualBody", "purpose": "describing", "format": "text/plain", "value": body})
		} else {
			bodies = append(bodies, map[string]any{"type": "TextualBody", "purpose": "commenting", "format": "text/markdown", "value": body})
		}
	}
	for _, c := range collectionsIn(a) {
		bodies = append(bodies, map[string]any{"type": "TextualBody", "purpose": "tagging", "value": c.Name})
	}
	return bodies
}

func sourceOf(book *Book) map[string]any {
	source := map[string]any{"id": urn(book.Id), "type": "Text"}
	if book.MediaType != "" {
		source["format"] = book.MediaType
	}
	label := cmp.Or(book.Title, "—")
	if len(book.Authors) > 0 {
		label += " · " + strings.Join(book.Authors, ", ")
	}
	source["label"] = label
	return source
}

func selectorsOf(book *Book, a *ent.Annotation) []map[string]any {
	var selectors []map[string]any
	if fragment := fragmentOf(book, a); fragment != nil {
		selectors = append(selectors, fragment)
	}
	if a.Exact != "" {
		quote := map[string]any{"type": "TextQuoteSelector", "exact": a.Exact}
		if a.Prefix != "" {
			quote["prefix"] = a.Prefix
		}
		if a.Suffix != "" {
			quote["suffix"] = a.Suffix
		}
		selectors = append(selectors, quote)
	}
	return selectors
}

// fragmentOf places an annotation in its book's file: an EPUB CFI from the
// package document, whose spine is its third element (/6), or a PDF page.
func fragmentOf(book *Book, a *ent.Annotation) map[string]any {
	index, ok := book.Outline.spine[a.UnitID]
	switch {
	case !ok:
		return nil
	case book.MediaType == "application/pdf":
		return map[string]any{"type": "FragmentSelector", "conformsTo": pdfFragmentSpec, "value": "page=" + a.UnitID}
	case a.Cfi != "":
		return map[string]any{"type": "FragmentSelector", "conformsTo": epubCfiSpec, "value": fmt.Sprintf("epubcfi(/6/%d!%s)", 2*(index+1), a.Cfi)}
	}
	return nil
}
