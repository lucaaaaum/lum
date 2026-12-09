package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"time"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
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
	uow                    *uow.Manager
	storageService         documents.StorageService
	metadataToEntityMapper appdocuments.MetadataToEntityMapper
}

func NewDocumentsHandler(uow *uow.Manager, storageService documents.StorageService) *DocumentsHandler {
	return &DocumentsHandler{
		uow:                    uow,
		storageService:         storageService,
		metadataToEntityMapper: appdocuments.NewMetadataToEntityMapper(),
	}
}

type CreateDocumentForm struct {
	File        huma.FormFile `form:"file" required:"true" doc:"Contents of the document (EPUB, PDF…); the media type is detected from the bytes, not from the declared Content-Type"`
	Description string        `form:"description" required:"false" maxLength:"4000" doc:"Free-text description of the document"`
}

type CreateDocumentRequest struct {
	RawBody huma.MultipartFormFiles[CreateDocumentForm]
}

type CreateDocumentResponse struct {
	Body DocumentDTO
}

type DocumentDTO struct {
	ID              uuid.UUID  `json:"id" doc:"Unique identifier of the document (UUIDv7)"`
	Description     string     `json:"description,omitempty" doc:"Free-text description of the document"`
	ManifestationID *uuid.UUID `json:"manifestation_id,omitempty" doc:"Manifestation (edition) this document embodies; absent when uncataloged"`
	OwnerID         *uuid.UUID `json:"owner_id,omitempty" doc:"User who owns the document; absent when it has no owner"`
	File            FileDTO    `json:"file" doc:"File containing the document's contents"`
	CreatedAt       time.Time  `json:"created_at" doc:"When the document was added (RFC 3339, UTC)"`
	UpdatedAt       time.Time  `json:"updated_at" doc:"When the document was last changed (RFC 3339, UTC)"`
}

type FileDTO struct {
	MediaType string `json:"media_type" doc:"IANA media type detected from the contents (RFC 6838), e.g. application/epub+zip"`
	Size      int64  `json:"size" doc:"Size of the file in bytes"`
}

type GetDocumentRequest struct {
	DocumentPath DocumentPath
}

type DocumentPath struct {
	DocumentID uuid.UUID `path:"document_id" doc:"Unique identifier of the document (UUIDv7)"`
}

// File.path is never exposed: on a shared File it follows the oldest Document,
// so it would reveal another user's catalog choices.
func fromDocument(d *ent.Document) DocumentDTO {
	dto := DocumentDTO{
		ID:          d.ID,
		Description: d.Description,
		File: FileDTO{
			MediaType: d.Edges.File.MediaType,
			Size:      d.Edges.File.Size,
		},
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
	if m := d.Edges.Manifestation; m != nil {
		dto.ManifestationID = &m.ID
	}
	if o := d.Edges.Owner; o != nil {
		dto.OwnerID = &o.ID
	}
	return dto
}

func (h *DocumentsHandler) MapEndpoints(api huma.API) {
	documentsGroup := huma.NewGroup(api, "/documents")
	documentsGroup.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Documents")
	})
	read, write := newReadWriteRouters(documentsGroup, h.uow)
	post(write, "", h.CreateDocument, func(o *huma.Operation) {
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "/{document_id}", h.GetDocument)
	get(read, "", h.GetDocuments)
}

func (h *DocumentsHandler) CreateDocument(ctx context.Context, request *CreateDocumentRequest) (*CreateDocumentResponse, error) {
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
		if _, err := client.Document.UpdateOne(doc).SetManifestation(manifestation).Save(ctx); err != nil {
			return nil, err
		}
		doc.Edges.Manifestation = manifestation
	}

	response := &CreateDocumentResponse{
		Body: fromDocument(doc),
	}

	return response, nil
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
	return h.metadataToEntityMapper.GetManifestationFromMetadata(ctx, client, *meta)
}

func (h *DocumentsHandler) GetDocument(ctx context.Context, request *GetDocumentRequest) (*DocumentDTO, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	document, err := client.Document.Query().
		Where(document.IDEQ(request.DocumentPath.DocumentID)).
		WithFile().
		WithManifestation().
		WithOwner().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Document not found")
	}
	if err != nil {
		return nil, err
	}
	dto := fromDocument(document)
	return &dto, nil
}

func (h *DocumentsHandler) GetDocuments(ctx context.Context, request *PageRequest) (*PageResponse[DocumentDTO], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	documents, err := client.Document.Query().
		WithFile().
		WithManifestation().
		WithOwner().
		Limit(request.Limit).
		Offset(request.Offset).
		Order(ent.Desc(document.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	dtoList := make([]DocumentDTO, len(documents))
	for i, doc := range documents {
		dtoList[i] = fromDocument(doc)
	}
	response := &PageResponse[DocumentDTO]{
		Body: PageBody[DocumentDTO]{
			TotalCount: len(dtoList),
			Items:      dtoList,
		},
	}
	return response, nil
}
