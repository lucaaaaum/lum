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
	"lum/internal/application/users"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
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
	Visibility  string        `form:"visibility" required:"false" enum:"private,public" doc:"Who besides the owner sees the document: private (no one) or public (every user of the instance). Defaults to the user's default_document_visibility setting"`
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

type UpdateDocumentRequest struct {
	DocumentPath
	Body struct {
		Description *string             `json:"description,omitempty" maxLength:"4000" doc:"Free-text description of the document; an empty string removes it"`
		Visibility  *sharing.Visibility `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the owner sees the document: private (no one) or public (every user of the instance)"`
	}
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
	get(read, "", h.GetDocuments, func(o *huma.Operation) {
		o.Description = "Lists the documents the user may see: their own, and the public ones of other users."
	})
	patch(write, "/{document_id}", h.UpdateDocument, func(o *huma.Operation) {
		o.Description = "Changes a document. Only its owner may; other users get 403 for a public document and 404 for a private one."
		o.Errors = append(o.Errors, http.StatusForbidden)
	})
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
	owner, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	form := request.RawBody.Data()
	visibility, err := uploadVisibility(ctx, client, owner, form.Visibility)
	if err != nil {
		return nil, err
	}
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
		SetFile(file).
		SetOwner(owner).
		SetVisibility(visibility)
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

	manifestation, err := h.catalog(ctx, client, mt.String(), formFile, formFile.Size)
	if err != nil {
		return nil, fmt.Errorf("cataloging the document: %w", err)
	}
	if manifestation != nil {
		if err := client.Document.UpdateOne(doc).SetManifestation(manifestation).Exec(ctx); err != nil {
			return nil, err
		}
		if h.enqueueLookup != nil {
			if err := h.enqueueLookup(ctx, manifestation.ID); err != nil {
				return nil, fmt.Errorf("scheduling the metadata lookup: %w", err)
			}
		}
	}

	created, err := visibleDocument(ctx, owner, doc.ID)
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: appdocuments.FromEntity(created)}, nil
}

// uploadVisibility is the visibility the upload chose, or the owner's default.
func uploadVisibility(ctx context.Context, client *ent.Client, owner *ent.User, chosen string) (sharing.Visibility, error) {
	if chosen != "" {
		return sharing.Visibility(chosen), nil
	}
	settings, err := users.Settings(ctx, client, owner.ID)
	if err != nil {
		return "", err
	}
	return settings.DefaultDocumentVisibility, nil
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

// A Document the user may not see answers 404, as if it did not exist, so a
// private one never reveals that it is there (RFC 9110, section 15.5.5).
func (h *DocumentsHandler) GetDocument(ctx context.Context, request *GetDocumentRequest) (*DocumentResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	doc, err := visibleDocument(ctx, viewer, request.DocumentId)
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: appdocuments.FromEntity(doc)}, nil
}

func visibleDocument(ctx context.Context, viewer *ent.User, documentId uuid.UUID) (*ent.Document, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	doc, err := appdocuments.WithManifestationSummary(client.Document.Query()).
		Where(document.IDEQ(documentId), appdocuments.VisibleTo(viewer.ID)).
		WithFile().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Document not found")
	}
	return doc, err
}

func (h *DocumentsHandler) GetDocuments(ctx context.Context, request *PageRequest) (*PageResponse[*appdocuments.DocumentDto], error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Document.Query().Where(appdocuments.VisibleTo(viewer.ID))
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	documents, err := appdocuments.WithManifestationSummary(query).
		WithFile().
		Order(ent.Desc(document.FieldCreatedAt), ent.Desc(document.FieldID)).
		Offset(request.Offset).
		Limit(request.Limit).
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
			TotalCount: totalCount,
			Items:      items,
		},
	}, nil
}

func (h *DocumentsHandler) UpdateDocument(ctx context.Context, request *UpdateDocumentRequest) (*DocumentResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	doc, err := visibleDocument(ctx, viewer, request.DocumentId)
	if err != nil {
		return nil, err
	}
	if doc.OwnerID == nil || *doc.OwnerID != viewer.ID {
		return nil, huma.Error403Forbidden("Only the document's owner may change it")
	}

	update := doc.Update().SetNillableVisibility(request.Body.Visibility)
	if description := request.Body.Description; description != nil {
		if *description == "" {
			update.ClearDescription()
		} else {
			update.SetDescription(*description)
		}
	}
	if err := update.Exec(ctx); err != nil {
		return nil, err
	}
	updated, err := visibleDocument(ctx, viewer, doc.ID)
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: appdocuments.FromEntity(updated)}, nil
}
