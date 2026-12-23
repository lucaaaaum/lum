package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	appannotations "lum/internal/application/annotations"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
)

type AnnotationExportHandler struct {
	uow            *uow.Manager
	storageService documents.StorageService
	formats        map[string]documents.PublicationFormat
	generator      appannotations.Generator
	now            func() time.Time
}

func NewAnnotationExportHandler(uow *uow.Manager, storageService documents.StorageService, formats map[string]documents.PublicationFormat, version string, now func() time.Time) *AnnotationExportHandler {
	return &AnnotationExportHandler{
		uow:            uow,
		storageService: storageService,
		formats:        formats,
		generator:      appannotations.Generator{Name: "lum", Homepage: "https://github.com/lucaaaaum/lum", Version: version},
		now:            now,
	}
}

type ExportAnnotationsRequest struct {
	Format     appannotations.ExportFormat `query:"format" enum:"markdown,json-ld" default:"markdown" doc:"markdown for people (CommonMark, text/markdown), or json-ld for other programs (W3C Web Annotation Data Model)"`
	DocumentId string                      `query:"document_id" format:"uuid" doc:"Only the annotations of this document; without it, those of every document the user still sees and of those removed from the library"`
}

type ExportResponse struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	CacheControl       string `header:"Cache-Control"`
	Body               []byte
}

func (h *AnnotationExportHandler) MapEndpoints(api huma.API) {
	group := huma.NewGroup(api, "/users/me/annotations")
	group.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Annotations")
	})
	read, _ := newReadWriteRouters(group, h.uow)
	get(read, "/export", h.Export, func(o *huma.Operation) {
		o.Description = "Downloads the user's own highlights, notes and bookmarks, of one document or of all, as a file: Markdown (CommonMark), one heading per book and per entry of its contents, or a W3C Web Annotation AnnotationCollection in JSON-LD, each annotation targeting its book by an EPUB CFI or a PDF page and by a text quote, with its groups as tags. Another user's annotations are never in it. A document the user does not see answers 404."
		text := &huma.Schema{Type: "string"}
		o.Responses = map[string]*huma.Response{
			"200": {Description: "The file", Content: map[string]*huma.MediaType{
				"text/markdown":       {Schema: text},
				"application/ld+json": {Schema: text},
			}},
		}
	})
}

func (h *AnnotationExportHandler) Export(ctx context.Context, request *ExportAnnotationsRequest) (*ExportResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	documentId := optionalId(request.DocumentId)
	if documentId != nil {
		visible, err := seesDocument(ctx, client, viewer, *documentId)
		if err != nil {
			return nil, err
		}
		if !visible {
			return nil, huma.Error404NotFound("Document not found")
		}
	}
	books, err := appannotations.Exported(ctx, client, viewer, documentId)
	if err != nil {
		return nil, err
	}
	for _, book := range books {
		book.Outline = h.outlineOf(ctx, book)
	}
	var body []byte
	if request.Format == appannotations.ExportJsonLd {
		if body, err = appannotations.JsonLd(books, viewer, h.generator, h.now()); err != nil {
			return nil, err
		}
	} else {
		body = appannotations.Markdown(books, viewer)
	}
	name := "lum"
	if documentId != nil && len(books) == 1 {
		name = books[0].Title
	}
	return &ExportResponse{
		ContentType:        request.Format.MediaType(),
		ContentDisposition: attachment(name + request.Format.Extension()),
		CacheControl:       "private, no-store",
		Body:               body,
	}, nil
}

// An export goes on without the outline of a book whose file cannot be read:
// its annotations still have their passages, only not their chapters.
func (h *AnnotationExportHandler) outlineOf(ctx context.Context, book *appannotations.Book) appannotations.Outline {
	if book.File == nil || h.formats[book.File.MediaType] == nil {
		return appannotations.Outline{}
	}
	publication, err := h.publicationOf(ctx, book)
	if err != nil {
		return appannotations.Outline{}
	}
	return appannotations.OutlineOf(publication)
}

func (h *AnnotationExportHandler) publicationOf(ctx context.Context, book *appannotations.Book) (*documents.Publication, error) {
	stored, err := h.storageService.Open(ctx, book.File.Path)
	if err != nil {
		return nil, fmt.Errorf("opening the stored file: %w", err)
	}
	defer stored.Close()
	return h.formats[book.File.MediaType].Publication(ctx, stored, book.File.Size)
}
