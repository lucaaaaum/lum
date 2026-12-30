package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"lum/ent"
	"lum/ent/document"
	"lum/ent/file"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/shelves"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/application/users"
	"lum/internal/domain/documents"
	"lum/internal/domain/reading"
	"lum/internal/domain/sharing"
	"lum/internal/infra/documents/metadata"
	"lum/internal/infra/documents/publicationcache"
)

// maxCachedParts holds a few thousand novels, or a hundred PDFs of thousands
// of pages, in some tens of megabytes.
const maxCachedParts = 250_000

type DocumentsHandler struct {
	uow            *uow.Manager
	storageService documents.StorageService
	// formats reads each media type lum's reader supports as a publication.
	formats      map[string]documents.PublicationFormat
	publications *publicationcache.Cache
	scaler       documents.ImageScaler
	// finders search the external catalogs a person may identify a Document
	// in; the settings in force say which ones they may ask.
	finders       map[documents.MetadataSourceName]documents.PublicationFinder
	maxUploadSize int64
	configured    system.Configured
	// enqueueLookup schedules the lookup of a Manifestation in the external
	// sources.
	enqueueLookup func(context.Context, uuid.UUID) error
	// enqueuePageCount schedules the count of a File's pages.
	enqueuePageCount func(context.Context, uuid.UUID) error
}

func NewDocumentsHandler(uow *uow.Manager, storageService documents.StorageService, formats map[string]documents.PublicationFormat, scaler documents.ImageScaler, finders map[documents.MetadataSourceName]documents.PublicationFinder, maxUploadSize int64, configured system.Configured, enqueueLookup, enqueuePageCount func(context.Context, uuid.UUID) error) *DocumentsHandler {
	return &DocumentsHandler{
		uow:              uow,
		storageService:   storageService,
		formats:          formats,
		publications:     publicationcache.New(maxCachedParts),
		scaler:           scaler,
		finders:          finders,
		maxUploadSize:    maxUploadSize,
		configured:       configured,
		enqueueLookup:    enqueueLookup,
		enqueuePageCount: enqueuePageCount,
	}
}

type CreateDocumentForm struct {
	File              huma.FormFile `form:"file" required:"true" doc:"Contents of the document (EPUB, PDF…); the media type is detected from the bytes, not from the declared Content-Type"`
	OwnerNote         string        `form:"owner_note" required:"false" maxLength:"4000" doc:"What the owner says of this copy, such as a missing page, to everyone who sees the document"`
	Visibility        string        `form:"visibility" required:"false" enum:"private,public" doc:"Who besides the owner sees the document: private (no one) or public (every user of the instance). Defaults to the user's default_document_visibility setting"`
	Downloadable      bool          `form:"downloadable" required:"false" doc:"Whether those who see the document may download its whole file; applies only when the instance leaves the choice to owners (the documents.download setting is owner_choice). Defaults to the user's default_document_downloadable setting"`
	OthersMayIdentify bool          `form:"others_may_identify" required:"false" doc:"Whether the others who see the document may tell lum which publication it is; applies only when the instance leaves the choice to owners (the documents.identification setting is owner_choice). Defaults to the user's default_document_others_may_identify setting"`
}

type CreateDocumentRequest struct {
	RawBody huma.MultipartFormFiles[CreateDocumentForm]
}

type DocumentResponse struct {
	Body *appdocuments.DocumentDto
}

type DownloadResponse struct {
	Body func(huma.Context)
}

type GetDocumentRequest struct {
	DocumentPath
}

type UpdateDocumentRequest struct {
	DocumentPath
	Body struct {
		OwnerNote         *string             `json:"owner_note,omitempty" maxLength:"4000" doc:"What the owner says of this copy, such as a missing page, to everyone who sees the document; an empty string removes it"`
		Visibility        *sharing.Visibility `json:"visibility,omitempty" enum:"private,public" doc:"Who besides the owner sees the document: private (no one) or public (every user of the instance)"`
		OthersMayIdentify *bool               `json:"others_may_identify,omitempty" doc:"Whether the others who see the document may tell lum which publication it is; applies only when the instance leaves the choice to owners (the documents.identification setting is owner_choice)"`
		Downloadable      *bool               `json:"downloadable,omitempty" doc:"Whether those who see the document may download its whole file; applies only when the instance leaves the choice to owners (the documents.download setting is owner_choice)"`
	}
}

type ListDocumentsRequest struct {
	PageRequest
	Q         string   `query:"q" maxLength:"200" doc:"Only the documents whose title, an author's name or uploaded file name contains this, ignoring case, accents and punctuation"`
	Id        []string `query:"id,explode" format:"uuid" maxItems:"100" doc:"Only these documents, so a screen can ask which of those it shows pass the other filters"`
	Sha256    string   `query:"sha256" pattern:"^[0-9a-f]{64}$" doc:"Only the documents of the file with this SHA-256 digest, in lowercase hexadecimal, so a client learns whether a file is already in the library before sending it"`
	AuthorId  []string `query:"author_id,explode" format:"uuid" maxItems:"100" doc:"Only the documents of a work by one of these authors"`
	Language  []string `query:"language,explode" maxLength:"35" maxItems:"100" doc:"Only the documents whose text is in one of these languages (BCP 47 tags)"`
	Status    []string `query:"status,explode" enum:"want_to_read,reading,read,abandoned,none" doc:"Only the documents the user gave one of these reading statuses; none keeps those they gave no status"`
	MinRating int      `query:"min_rating" minimum:"0" maximum:"10" doc:"Only the documents the user rated at least this, in half stars (1 to 10); 0 leaves the rating alone"`
	ShelfId   []string `query:"shelf_id,explode" format:"uuid" maxItems:"100" doc:"Only the documents on one of these shelves, among those the user sees"`
	Format    []string `query:"format,explode" enum:"epub,pdf" doc:"Only the documents in one of these formats"`
	Owner     string   `query:"owner" enum:"me,others" doc:"Only the user's own documents (me), or only other users' (others)"`
	Cataloged string   `query:"cataloged" enum:"true,false" doc:"Only the documents linked to an edition of the catalog (true), or only those that are not (false)"`
	Reading   []string `query:"reading,explode" enum:"without_sight,audio" doc:"Only the documents whose edition says it can be read in one of these ways: whole by text alone, so by read aloud or braille (without_sight), or listened to as a recording (audio), after the W3C's Accessibility Metadata Display Guide"`
	Hazards   string   `query:"hazards" enum:"none" doc:"Only the documents whose edition declares no hazard (none): no flashing, motion simulation or sound that could harm a reader"`

	NotAuthorId []string `query:"not_author_id,explode" format:"uuid" maxItems:"100" doc:"Leaves out the documents of a work by any of these authors"`
	NotLanguage []string `query:"not_language,explode" maxLength:"35" maxItems:"100" doc:"Leaves out the documents whose text is in any of these languages (BCP 47 tags)"`
	NotStatus   []string `query:"not_status,explode" enum:"want_to_read,reading,read,abandoned,none" doc:"Leaves out the documents the user gave any of these reading statuses; none leaves out those they gave no status"`
	NotShelfId  []string `query:"not_shelf_id,explode" format:"uuid" maxItems:"100" doc:"Leaves out the documents on any of these shelves, among those the user sees; a shelf the user does not see leaves out nothing"`
	NotFormat   []string `query:"not_format,explode" enum:"epub,pdf" doc:"Leaves out the documents in any of these formats"`
	NotReading  []string `query:"not_reading,explode" enum:"without_sight,audio" doc:"Leaves out the documents whose edition says it can be read in any of these ways, as reading names them"`
	NotHazards  string   `query:"not_hazards" enum:"none" doc:"Leaves out the documents whose edition declares no hazard (none), keeping those that declare one or say nothing"`
}

type LanguagesResponse struct {
	Body []string
}

type ListAuthorsRequest struct {
	PageRequest
	Q string `query:"q" maxLength:"200" doc:"Only the authors whose name or sort name holds this, ignoring case, accents and punctuation"`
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
	get(read, "/{document_id}/file/download", h.DownloadDocument, downloadResponses)
	get(read, "", h.GetDocuments, func(o *huma.Operation) {
		o.Description = "Lists the documents the user may see, their own and the public ones of other users, newest first. Every filter given must hold, and a filter repeated with several values holds when any of them does."
	})
	get(read, "/languages", h.ListLanguages, describe("Lists the languages of the text of the documents the user sees, as BCP 47 tags (und when undetermined), to filter by."))
	get(read, "/authors", h.ListAuthors, describe("Lists, a page at a time, the authors of the works of the documents the user sees, by sort name, to filter by."))
	h.mapPublicationEndpoints(read)
	h.mapIdentificationEndpoints(documentsGroup)
	patch(write, "/{document_id}", h.UpdateDocument, func(o *huma.Operation) {
		o.Description = "Changes a document. Only its owner may; other users get 403 for a public document and 404 for a private one."
		o.Errors = append(o.Errors, http.StatusForbidden)
	})
	del(write, "/{document_id}", h.RemoveDocument, editorOnly("Removes a document from the library, off every shelf and with every reading of it, and deletes its file unless another document has the same one. The annotations every user made on it stay theirs. Only its owner may; other users get 403 for a public document and 404 for a private one."), func(o *huma.Operation) {
		o.DefaultStatus = http.StatusNoContent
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

// downloadResponses documents what http.ServeContent may answer, which Huma
// cannot infer from a streamed body.
func downloadResponses(o *huma.Operation) {
	binary := &huma.Schema{Type: "string", Format: "binary"}
	content := map[string]*huma.MediaType{
		"application/epub+zip": {Schema: binary},
		"application/pdf":      {Schema: binary},
	}
	o.Description = "Downloads the whole file of a document, named after its catalog data. Supports range and conditional requests (RFC 9110). Users other than the owner get 403 when the documents.download setting, or the owner under owner_choice, forbids it."
	o.Responses = map[string]*huma.Response{
		"200": {Description: "The whole file", Content: content},
		"206": {Description: "The requested range of the file", Content: content},
		"304": {Description: "The cached copy, whose ETag the request sent, is current"},
		"416": {Description: "The requested range lies outside the file"},
	}
	o.Errors = append(o.Errors, http.StatusForbidden)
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
	settings, err := users.Settings(ctx, client, owner.ID)
	if err != nil {
		return nil, err
	}
	visibility := settings.DefaultDocumentVisibility
	if form.Visibility != "" {
		visibility = sharing.Visibility(form.Visibility)
	}
	downloadable := settings.DefaultDocumentDownloadable
	if sent(request.RawBody.Form, "downloadable") {
		downloadable = form.Downloadable
	}
	othersMayIdentify := settings.DefaultDocumentOthersMayIdentify
	if sent(request.RawBody.Form, "others_may_identify") {
		othersMayIdentify = form.OthersMayIdentify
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
		path := appdocuments.UncatalogedPath(mt.Extension())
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
		if err := h.enqueuePageCount(ctx, file.ID); err != nil {
			return nil, fmt.Errorf("scheduling the page count: %w", err)
		}
	}

	documentCreate := client.Document.Create().
		SetFile(file).
		SetOwner(owner).
		SetVisibility(visibility).
		SetDownloadable(downloadable).
		SetOthersMayIdentify(othersMayIdentify)
	if form.OwnerNote != "" {
		documentCreate.SetOwnerNote(form.OwnerNote)
	}
	if formFile.Filename != "" {
		documentCreate.SetOriginalFilename(formFile.Filename)
	}
	doc, err := documentCreate.Save(ctx)
	if err != nil {
		return nil, err
	}

	instance, err := system.Current(ctx, client, h.configured)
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
		if err := appdocuments.Arrange(ctx, client, h.storageService, instance.Library, file.ID); err != nil {
			return nil, fmt.Errorf("arranging the file in the library: %w", err)
		}
		if len(instance.MetadataSources) > 0 {
			if err := h.enqueueLookup(ctx, manifestation.ID); err != nil {
				return nil, fmt.Errorf("scheduling the metadata lookup: %w", err)
			}
		}
	}

	created, err := visibleDocument(ctx, owner, doc.ID)
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: h.detail(instance, owner, created)}, nil
}

// sent tells whether a form carries a value for a field, since Huma leaves an
// absent boolean false, which would hide the user's default.
func sent(form *multipart.Form, field string) bool {
	values := form.Value[field]
	return len(values) > 0 && values[0] != ""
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
	meta, err := fileMetadata(ctx, mediaType, r, size)
	if err != nil {
		log.Warnf("failed to extract metadata, leaving the document uncataloged: %v", err)
		return nil, nil
	}
	return appdocuments.Catalog(ctx, client, *meta)
}

// fileMetadata reads what a file says of itself, nothing for a format lum
// reads no metadata from.
func fileMetadata(ctx context.Context, mediaType string, r io.ReaderAt, size int64) (*documents.Metadata, error) {
	if mediaType != "application/epub+zip" {
		return &documents.Metadata{}, nil
	}
	meta, err := metadata.NewEPUBMetadataExtractor().Extract(ctx, r, size)
	if err != nil {
		return nil, err
	}
	meta.CleanAndFormat()
	return meta, nil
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
	settings, err := h.settings(ctx)
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: h.detail(settings, viewer, doc)}, nil
}

func visibleDocument(ctx context.Context, viewer *ent.User, documentId uuid.UUID) (*ent.Document, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}
	doc, err := appdocuments.WithReadingOf(appdocuments.WithManifestationSummary(client.Document.Query()), viewer.ID).
		Where(document.IDEQ(documentId), appdocuments.VisibleTo(viewer.ID)).
		WithFile().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Document not found")
	}
	return doc, err
}

func (h *DocumentsHandler) settings(ctx context.Context) (system.Settings, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return system.Settings{}, err
	}
	return system.Current(ctx, client, h.configured)
}

func (h *DocumentsHandler) dto(settings system.Settings, viewer *ent.User, doc *ent.Document) *appdocuments.DocumentDto {
	return appdocuments.FromEntity(doc, h.access(settings, viewer, doc))
}

func (h *DocumentsHandler) detail(settings system.Settings, viewer *ent.User, doc *ent.Document) *appdocuments.DocumentDto {
	return appdocuments.DetailFromEntity(doc, h.access(settings, viewer, doc))
}

func (h *DocumentsHandler) access(settings system.Settings, viewer *ent.User, doc *ent.Document) appdocuments.Access {
	return appdocuments.Access{
		Download: canDownload(settings.DocumentDownload, viewer, doc),
		Identify: len(h.findersInForce(settings)) > 0 && canIdentify(settings.DocumentIdentification, viewer, doc),
		Read:     h.formats[doc.Edges.File.MediaType] != nil,
	}
}

func canDownload(policy sharing.DownloadPolicy, viewer *ent.User, doc *ent.Document) bool {
	return policy.Permits(ownedBy(doc, viewer), doc.Downloadable)
}

func ownedBy(doc *ent.Document, user *ent.User) bool {
	return doc.OwnerID != nil && *doc.OwnerID == user.ID
}

// The file is opened in the unit of work but sent after it commits, so a long
// download never holds a transaction open. http.ServeContent answers range and
// conditional requests; the digest is a strong ETag because a File's bytes
// never change under it.
func (h *DocumentsHandler) DownloadDocument(ctx context.Context, request *GetDocumentRequest) (*DownloadResponse, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, err
	}
	doc, err := visibleDocument(ctx, viewer, request.DocumentId)
	if err != nil {
		return nil, err
	}
	settings, err := h.settings(ctx)
	if err != nil {
		return nil, err
	}
	if !canDownload(settings.DocumentDownload, viewer, doc) {
		return nil, huma.Error403Forbidden("The document's file may not be downloaded")
	}

	file := doc.Edges.File
	content, err := h.storageService.Open(ctx, file.Path)
	if err != nil {
		return nil, fmt.Errorf("opening the stored file: %w", err)
	}
	if err := uow.OnRollback(ctx, func() { content.Close() }); err != nil {
		content.Close()
		return nil, err
	}
	disposition := attachment(appdocuments.DownloadName(doc))
	return &DownloadResponse{Body: func(ctx huma.Context) {
		defer content.Close()
		r, w := humago.Unwrap(ctx)
		w.Header().Set("Content-Type", file.MediaType)
		w.Header().Set("Content-Disposition", disposition)
		w.Header().Set("ETag", `"`+file.Sha256+`"`)
		// Every request must reach the server, which checks that the user
		// may still download the file, even when the cached copy is fresh.
		w.Header().Set("Cache-Control", "private, no-cache")
		http.ServeContent(w, r, "", time.Time{}, content)
	}}, nil
}

// attachment builds a Content-Disposition (RFC 6266) carrying the name in
// UTF-8 (RFC 8187) and, for clients that ignore it, an ASCII approximation.
func attachment(name string) string {
	fallback := asciiFileName(name)
	if fallback == name {
		return `attachment; filename="` + fallback + `"`
	}
	return `attachment; filename="` + fallback + `"; filename*=UTF-8''` + encodeExtValue(name)
}

func asciiFileName(name string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(name) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case r < utf8.RuneSelf && r >= ' ' && r != '"' && r != '\\' && r != 0x7f:
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

// encodeExtValue percent-encodes every byte outside RFC 8187's attr-char.
func encodeExtValue(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("!#$&+-.^_`|~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func (h *DocumentsHandler) GetDocuments(ctx context.Context, request *ListDocumentsRequest) (*PageResponse[*appdocuments.DocumentDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := system.Current(ctx, client, h.configured)
	if err != nil {
		return nil, err
	}
	documents, total, err := appdocuments.ListDocuments(ctx, client, viewer, documentFilterOf(request), shelves.VisibleTo(viewer, settings.UserVisibility), request.page())
	if err != nil {
		return nil, err
	}
	items := make([]*appdocuments.DocumentDto, len(documents))
	for i, doc := range documents {
		items[i] = h.dto(settings, viewer, doc)
	}
	return &PageResponse[*appdocuments.DocumentDto]{
		Body: PageBody[*appdocuments.DocumentDto]{
			TotalCount: total,
			Items:      items,
		},
	}, nil
}

var mediaTypes = map[string]string{
	"epub": "application/epub+zip",
	"pdf":  "application/pdf",
}

// documentFilterOf reads the filters of a listing Huma has already checked
// against their enums and formats.
func documentFilterOf(request *ListDocumentsRequest) appdocuments.DocumentFilter {
	filter := appdocuments.DocumentFilter{
		Query:      request.Q,
		Languages:  request.Language,
		Ids:        ids(request.Id),
		Sha256:     request.Sha256,
		AuthorIds:  ids(request.AuthorId),
		ShelfIds:   ids(request.ShelfId),
		Owned:      optionalBool(request.Owner, "me"),
		Cataloged:  optionalBool(request.Cataloged, "true"),
		Reading:    request.Reading,
		HazardFree: request.Hazards == "none",
	}
	filter.Statuses, filter.Unread = statusesOf(request.Status)
	if request.MinRating > 0 {
		filter.MinRating = &request.MinRating
	}
	filter.MediaTypes = mediaTypesOf(request.Format)
	filter.Excluded = documentExclusionOf(request)
	return filter
}

// statusesOf splits the statuses of a filter from none, which names the
// documents given no status.
func statusesOf(values []string) ([]reading.Status, bool) {
	var statuses []reading.Status
	unread := false
	for _, status := range values {
		if status == "none" {
			unread = true
		} else {
			statuses = append(statuses, reading.Status(status))
		}
	}
	return statuses, unread
}

func mediaTypesOf(formats []string) []string {
	var types []string
	for _, format := range formats {
		types = append(types, mediaTypes[format])
	}
	return types
}

func documentExclusionOf(request *ListDocumentsRequest) appdocuments.DocumentExclusion {
	excluded := appdocuments.DocumentExclusion{
		AuthorIds:  ids(request.NotAuthorId),
		Languages:  request.NotLanguage,
		ShelfIds:   ids(request.NotShelfId),
		MediaTypes: mediaTypesOf(request.NotFormat),
		Reading:    request.NotReading,
		HazardFree: request.NotHazards == "none",
	}
	excluded.Statuses, excluded.Unread = statusesOf(request.NotStatus)
	return excluded
}

func ids(values []string) []uuid.UUID {
	parsed := make([]uuid.UUID, len(values))
	for i, value := range values {
		parsed[i] = uuid.MustParse(value)
	}
	return parsed
}

// optionalBool reads an enum parameter of two values, nil when absent.
func optionalBool(value, truth string) *bool {
	if value == "" {
		return nil
	}
	is := value == truth
	return &is
}

func (h *DocumentsHandler) ListLanguages(ctx context.Context, _ *struct{}) (*LanguagesResponse, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	languages, err := appdocuments.DocumentLanguages(ctx, client, viewer.ID)
	if languages == nil {
		languages = []string{}
	}
	return &LanguagesResponse{Body: languages}, err
}

func (h *DocumentsHandler) ListAuthors(ctx context.Context, request *ListAuthorsRequest) (*PageResponse[appdocuments.AgentSummaryDto], error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	authors, total, err := appdocuments.DocumentAuthors(ctx, client, viewer.ID, request.Q, request.page())
	if err != nil {
		return nil, err
	}
	return &PageResponse[appdocuments.AgentSummaryDto]{Body: PageBody[appdocuments.AgentSummaryDto]{TotalCount: total, Items: appdocuments.AuthorSummaries(authors)}}, nil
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
	if !ownedBy(doc, viewer) {
		return nil, huma.Error403Forbidden("Only the document's owner may change it")
	}

	update := doc.Update().
		SetNillableVisibility(request.Body.Visibility).
		SetNillableDownloadable(request.Body.Downloadable).
		SetNillableOthersMayIdentify(request.Body.OthersMayIdentify)
	if note := request.Body.OwnerNote; note != nil {
		if *note == "" {
			update.ClearOwnerNote()
		} else {
			update.SetOwnerNote(*note)
		}
	}
	if err := update.Exec(ctx); err != nil {
		return nil, err
	}
	updated, err := visibleDocument(ctx, viewer, doc.ID)
	if err != nil {
		return nil, err
	}
	settings, err := h.settings(ctx)
	if err != nil {
		return nil, err
	}
	return &DocumentResponse{Body: h.detail(settings, viewer, updated)}, nil
}

func (h *DocumentsHandler) RemoveDocument(ctx context.Context, request *DocumentPath) (*struct{}, error) {
	viewer, client, err := viewerAndClient(ctx)
	if err != nil {
		return nil, err
	}
	doc, err := visibleDocument(ctx, viewer, request.DocumentId)
	if err != nil {
		return nil, err
	}
	if !ownedBy(doc, viewer) {
		return nil, huma.Error403Forbidden("Only the document's owner may remove it")
	}
	return nil, appdocuments.Remove(ctx, client, h.storageService, doc)
}
