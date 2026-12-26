package handlers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/google/uuid"

	"lum/ent"
	appdocuments "lum/internal/application/documents"
	"lum/internal/domain/documents"
)

type PublicationResponse struct {
	Body *appdocuments.PublicationDto
}

type GetUnitRequest struct {
	DocumentPath
	UnitId string `path:"unit_id" maxLength:"255" doc:"Identifier of the unit, as the publication's reading order lists it"`
}

type GetResourceRequest struct {
	DocumentPath
	ResourceId string `path:"resource_id" maxLength:"255" doc:"Identifier of the resource, as the publication lists it"`
}

type ContentResponse struct {
	Body func(huma.Context)
}

func (h *DocumentsHandler) mapPublicationEndpoints(read router) {
	get(read, "/{document_id}/publication", h.GetPublication, func(o *huma.Operation) {
		o.Description = "Describes a document as something to read: its units in reading order, its table of contents and the resources the units need. Every user who sees the document may read it, whatever the download policy; the reader fetches each unit and resource on its own and never receives the whole file. Answers 404 for a format lum cannot read yet, and 422 for a file that cannot be read as its format, such as one protected by DRM."
		o.Errors = append(o.Errors, http.StatusUnprocessableEntity)
	})
	get(read, "/{document_id}/publication/units/{unit_id}", h.GetPublicationUnit, contentResponses(
		"One unit of the publication, safe to show: scripts and event handlers removed, references to other files replaced by data-lum-* attributes naming the units and resources they lead to, images sized, and the publisher's styles in the publisher cascade layer.",
		"application/xhtml+xml", "image/svg+xml",
	))
	get(read, "/{document_id}/publication/resources/{resource_id}", h.GetPublicationResource, contentResponses(
		"One resource of the publication. Stylesheets are rewritten like the units' styles, with url(\"lum:<resource id>\") wherever they referred to a file of the book; fonts the publisher obfuscated are restored.",
		"*/*",
	))
	get(read, "/{document_id}/cover", h.GetCover, contentResponses(
		"The image on the cover of the document, as its file declares it. Every user who sees the document may get it, whatever the download policy. Answers 404 when the file has no cover or lum cannot read its format yet.",
		"image/*",
	))
}

// contentResponses documents what http.ServeContent may answer, which Huma
// cannot infer from a streamed body.
func contentResponses(description string, mediaTypes ...string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		binary := &huma.Schema{Type: "string", Format: "binary"}
		content := map[string]*huma.MediaType{}
		for _, mediaType := range mediaTypes {
			content[mediaType] = &huma.MediaType{Schema: binary}
		}
		o.Description = description + " Supports conditional requests (RFC 9110)."
		o.Responses = map[string]*huma.Response{
			"200": {Description: "The content", Content: content},
			"304": {Description: "The cached copy, whose ETag the request sent, is current"},
		}
		o.Errors = append(o.Errors, http.StatusUnprocessableEntity)
	}
}

func (h *DocumentsHandler) GetPublication(ctx context.Context, request *GetDocumentRequest) (*PublicationResponse, error) {
	format, file, err := h.readableFile(ctx, request.DocumentId)
	if err != nil {
		return nil, err
	}
	publication, err := h.publications.Get(file.Sha256, func() (publication *documents.Publication, err error) {
		err = h.readFile(ctx, file, func(stored documents.StoredFile) error {
			publication, err = format.Publication(ctx, stored, file.Size)
			return err
		})
		return publication, err
	})
	if err != nil {
		return nil, err
	}
	return &PublicationResponse{Body: appdocuments.FromPublication(publication)}, nil
}

// readableFile finds the file of a document the user sees and the format that
// reads it. Every read goes through it, cached or not, so nobody gets a book
// they may no longer see.
func (h *DocumentsHandler) readableFile(ctx context.Context, documentId uuid.UUID) (documents.PublicationFormat, *ent.File, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, nil, err
	}
	doc, err := visibleDocument(ctx, viewer, documentId)
	if err != nil {
		return nil, nil, err
	}
	file := doc.Edges.File
	format := h.formats[file.MediaType]
	if format == nil {
		return nil, nil, huma.Error404NotFound("lum cannot read this document's format yet")
	}
	return format, file, nil
}

func (h *DocumentsHandler) readFile(ctx context.Context, file *ent.File, read func(documents.StoredFile) error) error {
	stored, err := h.storageService.Open(ctx, file.Path)
	if err != nil {
		return fmt.Errorf("opening the stored file: %w", err)
	}
	defer stored.Close()
	err = read(stored)
	if errors.Is(err, documents.ErrUnreadable) {
		return huma.Error422UnprocessableEntity("The document's file cannot be read as its format; it may be damaged or protected by DRM")
	}
	return err
}

func (h *DocumentsHandler) GetPublicationUnit(ctx context.Context, request *GetUnitRequest) (*ContentResponse, error) {
	return h.publicationContent(ctx, request.DocumentId, "Unit not found", func(format documents.PublicationFormat, file documents.StoredFile, size int64) (*documents.Content, error) {
		return format.Unit(ctx, file, size, request.UnitId)
	})
}

func (h *DocumentsHandler) GetPublicationResource(ctx context.Context, request *GetResourceRequest) (*ContentResponse, error) {
	return h.publicationContent(ctx, request.DocumentId, "Resource not found", func(format documents.PublicationFormat, file documents.StoredFile, size int64) (*documents.Content, error) {
		return format.Resource(ctx, file, size, request.ResourceId)
	})
}

func (h *DocumentsHandler) GetCover(ctx context.Context, request *GetDocumentRequest) (*ContentResponse, error) {
	return h.publicationContent(ctx, request.DocumentId, "The document has no cover", func(format documents.PublicationFormat, file documents.StoredFile, size int64) (*documents.Content, error) {
		return format.Cover(ctx, file, size)
	})
}

type publicationRead func(format documents.PublicationFormat, file documents.StoredFile, size int64) (*documents.Content, error)

// The content is read in the unit of work, from a local file, and sent after
// it commits. Its digest is a strong ETag: the same file always rewrites to
// the same bytes, so a reader that cached them gets 304, while every request
// still reaches the server, which checks that the user may still see the
// document.
func (h *DocumentsHandler) publicationContent(ctx context.Context, documentId uuid.UUID, notFound string, read publicationRead) (*ContentResponse, error) {
	var content *documents.Content
	format, file, err := h.readableFile(ctx, documentId)
	if err != nil {
		return nil, err
	}
	err = h.readFile(ctx, file, func(stored documents.StoredFile) error {
		var err error
		content, err = read(format, stored, file.Size)
		return err
	})
	if errors.Is(err, documents.ErrNotInPublication) {
		return nil, huma.Error404NotFound(notFound)
	}
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(content.Body)
	etag := `"` + hex.EncodeToString(digest[:]) + `"`
	return &ContentResponse{Body: func(ctx huma.Context) {
		r, w := humago.Unwrap(ctx)
		w.Header().Set("Content-Type", content.MediaType)
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// The reader shows the content inside a sandbox of its own; opened
		// on its own, it must not run or load anything either.
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(content.Body))
	}}, nil
}
