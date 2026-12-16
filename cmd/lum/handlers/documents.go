package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/document"
	"lum/ent/file"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/uow"
	"lum/internal/domain/documents"
	"lum/internal/infra/documents/metadata"
)

type DocumentsHandler struct {
	uow            *uow.Manager
	storageService documents.StorageService
	maxUploadSize  int64
	// enqueueLookup schedules the lookup of a Manifestation in the external
	// sources; nil when every source is turned off.
	enqueueLookup func(context.Context, uuid.UUID) error
}

func NewDocumentsHandler(uow *uow.Manager, storageService documents.StorageService, maxUploadSize int64, enqueueLookup func(context.Context, uuid.UUID) error) *DocumentsHandler {
	return &DocumentsHandler{
		uow:            uow,
		storageService: storageService,
		maxUploadSize:  maxUploadSize,
		enqueueLookup:  enqueueLookup,
	}
}

type CreateDocumentForm struct {
	File        huma.FormFile `form:"file" required:"true" doc:"Contents of the document (EPUB, PDF…); the media type is detected from the bytes, not from the declared Content-Type"`
	Description string        `form:"description" required:"false" maxLength:"4000" doc:"Free-text description of the document"`
}

type CreateDocumentRequest struct {
	RawBody huma.MultipartFormFiles[CreateDocumentForm]
}

type DocumentResponse struct {
	Body *appdocuments.DocumentDto
}

type GetDocumentRequest struct {
	DocumentPath
}

type DocumentPath struct {
	DocumentId uuid.UUID `path:"document_id" doc:"Unique identifier of the document (UUIDv7)"`
}

func (h *DocumentsHandler) MapEndpoints(api huma.API) {
	documentsGroup := huma.NewGroup(api, "/documents")
	documentsGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Documents")
	})
	read, write := newReadWriteRouters(documentsGroup, h.uow)
	post(write, "", h.CreateDocument, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
	}, limitBody(documentsGroup, h.maxUploadSize))
	get(read, "/{document_id}", h.GetDocument)
	get(read, "", h.GetDocuments)
}

// Huma enforces MaxBodyBytes only on bodies it reads itself, never on a
// multipart form, which it hands to net/http whole.
func limitBody(api huma.API, maxBytes int64) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Errors = append(o.Errors, http.StatusRequestEntityTooLarge)
		o.Middlewares = append(o.Middlewares, func(ctx huma.Context, next func(huma.Context)) {
			r, w := humago.Unwrap(ctx)
			if r.ContentLength > maxBytes {
				huma.WriteErr(api, ctx, http.StatusRequestEntityTooLarge, fmt.Sprintf("Request body exceeds %d bytes", maxBytes))
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next(ctx)
		})
	}
}

func (h *DocumentsHandler) CreateDocument(ctx context.Context, request *CreateDocumentRequest) (*DocumentResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	form := request.RawBody.Data()
	formFile := form.File
	defer formFile.Close()

	if _, err := formFile.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewinding the upload: %w", err)
	}
	mt, err := mimetype.DetectReader(formFile)
	if err != nil {
		return nil, fmt.Errorf("detecting the media type: %w", err)
	}
	switch mt.String() {
	case "application/epub+zip", "application/pdf":
	default:
		return nil, huma.Error415UnsupportedMediaType("Unsupported document format")
	}

	if _, err := formFile.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewinding the upload: %w", err)
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, formFile); err != nil {
		return nil, fmt.Errorf("hashing the upload: %w", err)
	}
	digest := hex.EncodeToString(hash.Sum(nil))

	file, err := client.File.Query().Where(file.Sha256EQ(digest)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}

	if file == nil {
		if _, err := formFile.Seek(0, io.SeekStart); err != nil {
			return nil, fmt.Errorf("rewinding the upload: %w", err)
		}
		path := "uncataloged/" + uuid.Must(uuid.NewV7()).String() + mt.Extension()
		if err := h.storageService.Store(ctx, path, formFile); err != nil {
			return nil, fmt.Errorf("storing the upload: %w", err)
		}
		if err := uow.OnRollback(ctx, func() { h.removeStoredFile(ctx, path) }); err != nil {
			h.removeStoredFile(ctx, path)
			return nil, err
		}

		file, err = client.File.Create().
			SetMediaType(mt.String()).
			SetSize(formFile.Size).
			SetSha256(digest).
			SetPath(path).
			Save(ctx)
		if err != nil {
			return nil, err
		}
	}

	documentCreate := client.Document.Create().
		SetFile(file)
	if form.Description != "" {
		documentCreate.SetDescription(form.Description)
	}
	if formFile.Filename != "" {
		documentCreate.SetOriginalFilename(formFile.Filename)
	}
	doc, err := documentCreate.Save(ctx)
	if err != nil {
		return nil, err
	}
	doc.Edges.File = file

	manifestation, err := h.catalog(ctx, client, mt.String(), formFile, formFile.Size)
	if err != nil {
		return nil, fmt.Errorf("cataloging the document: %w", err)
	}
	if manifestation != nil {
		doc, err = client.Document.UpdateOne(doc).SetManifestation(manifestation).Save(ctx)
		if err != nil {
			return nil, err
		}
		doc.Edges.File = file
		if h.enqueueLookup != nil {
			if err := h.enqueueLookup(ctx, manifestation.ID); err != nil {
				return nil, fmt.Errorf("scheduling the metadata lookup: %w", err)
			}
		}
	}

	return &DocumentResponse{Body: appdocuments.FromEntity(doc)}, nil
}

// The disk is not part of the transaction, so a unit of work that does not
// commit must remove the bytes it would otherwise leave without a File row.
func (h *DocumentsHandler) removeStoredFile(ctx context.Context, path string) {
	if err := h.storageService.Delete(context.WithoutCancel(ctx), path); err != nil {
		log.Errorf("failed to remove stored file %q: %v", path, err)
	}
}

// A file whose metadata cannot be read is still a valid upload; it just stays
// uncataloged.
func (h *DocumentsHandler) catalog(ctx context.Context, client *ent.Client, mediaType string, r io.ReaderAt, size int64) (*ent.Manifestation, error) {
	var extractor documents.MetadataExtractor
	switch mediaType {
	case "application/epub+zip":
		extractor = metadata.NewEPUBMetadataExtractor()
	default:
		return nil, nil
	}
	meta, err := extractor.Extract(ctx, r, size)
	if err != nil {
		log.Warnf("failed to extract metadata, leaving the document uncataloged: %v", err)
		return nil, nil
	}
	meta.CleanAndFormat()
	return appdocuments.Catalog(ctx, client, *meta)
}

func (h *DocumentsHandler) GetDocument(ctx context.Context, request *GetDocumentRequest) (*DocumentResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	document, err := client.Document.Query().
		Where(document.IDEQ(request.DocumentId)).
		WithFile().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Document not found")
	}
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: appdocuments.FromEntity(document)}, nil
}

func (h *DocumentsHandler) GetDocuments(ctx context.Context, request *PageRequest) (*PageResponse[*appdocuments.DocumentDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	documents, err := client.Document.Query().
		WithFile().
		Limit(request.Limit).
		Offset(request.Offset).
		Order(ent.Desc(document.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*appdocuments.DocumentDto, len(documents))
	for i, doc := range documents {
		items[i] = appdocuments.FromEntity(doc)
	}
	return &PageResponse[*appdocuments.DocumentDto]{
		Body: PageBody[*appdocuments.DocumentDto]{
			TotalCount: len(items),
			Items:      items,
		},
	}, nil
}
