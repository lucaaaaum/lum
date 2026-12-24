package handlers

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"

	"lum/ent"
	appdocuments "lum/internal/application/documents"
	"lum/internal/application/system"
	"lum/internal/application/uow"
	"lum/internal/domain/auth"
	"lum/internal/domain/documents"
	"lum/internal/domain/sharing"
)

type SearchPublicationsRequest struct {
	DocumentPath
	PageRequest
	Q      string                       `query:"q" required:"true" minLength:"1" maxLength:"200" doc:"What to search: words of the title and the author, an ISBN, or the source's own id or address of a work or an edition"`
	Source documents.MetadataSourceName `query:"source" enum:"openlibrary" doc:"The metadata source to search, among those the metadata.sources setting lists; the first of them by default"`
}

type ListEditionsRequest struct {
	DocumentPath
	PageRequest
	WorkId string                       `path:"work_id" maxLength:"100" doc:"The id the source gives the work"`
	Source documents.MetadataSourceName `query:"source" enum:"openlibrary" doc:"The metadata source the work was found in; the first the metadata.sources setting lists by default"`
}

type IdentifyDocumentRequest struct {
	DocumentPath
	Body struct {
		Source documents.MetadataSourceName `json:"source" enum:"openlibrary" doc:"The metadata source the publication was found in"`
		Id     string                       `json:"id" minLength:"1" maxLength:"100" doc:"The id the source gives the publication: an edition, or a work when the edition is not known"`
	}
}

func (h *DocumentsHandler) mapIdentificationEndpoints(group *huma.Group) {
	stepped := newSteppedRouter(group, h.uow)
	get(stepped, "/{document_id}/identification/candidates", h.SearchPublications, identifierOnly("Searches an external catalog for the publication a document is, for a person to choose. Only the text sent leaves the server."))
	get(stepped, "/{document_id}/identification/works/{work_id}/editions", h.ListEditions, identifierOnly("Lists, a page at a time, the editions an external catalog has of a work found there, for a person to choose the document's."))
	put(stepped, "/{document_id}/identification", h.IdentifyDocument, identifierOnly("Says which publication a document is, whether or not lum had cataloged it. The document gets that publication's record, completed with what its file says. An edition someone else's document also has, and that the user may not identify, keeps its record, which only gains what it lacks."))
}

func identifierOnly(description string) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.Description = description + " Whoever sees the document but may not identify it, as the documents.identification setting and the owner say, gets 403; while every metadata source is turned off the answer is 409, and 502 when the source fails."
		o.Errors = append(o.Errors, http.StatusForbidden, http.StatusConflict, http.StatusBadGateway)
	}
}

func (h *DocumentsHandler) SearchPublications(ctx context.Context, request *SearchPublicationsRequest) (*PageResponse[appdocuments.CandidateDto], error) {
	text := strings.TrimSpace(request.Q)
	if text == "" {
		return nil, huma.Error422UnprocessableEntity("The search is blank")
	}
	return h.candidates(ctx, request.DocumentPath, request.Source, func(finder documents.PublicationFinder) (*documents.Candidates, error) {
		return finder.Search(ctx, text, request.Offset, request.Limit)
	})
}

func (h *DocumentsHandler) candidates(ctx context.Context, path DocumentPath, wanted documents.MetadataSourceName, find func(documents.PublicationFinder) (*documents.Candidates, error)) (*PageResponse[appdocuments.CandidateDto], error) {
	var source documents.MetadataSourceName
	err := h.uow.Read(ctx, func(ctx context.Context) error {
		_, _, settings, err := h.identifiable(ctx, path)
		if err != nil {
			return err
		}
		source, err = h.sourceFor(settings, wanted)
		return err
	})
	if err != nil {
		return nil, err
	}
	found, err := find(h.finders[source])
	if err != nil {
		return nil, sourceError(source, err)
	}
	return &PageResponse[appdocuments.CandidateDto]{Body: PageBody[appdocuments.CandidateDto]{
		TotalCount: found.Total,
		Items:      appdocuments.FromCandidates(source, found.Items),
	}}, nil
}

// identifiable loads a Document the user of the request may identify, in the
// unit of work.
func (h *DocumentsHandler) identifiable(ctx context.Context, path DocumentPath) (*ent.User, *ent.Document, system.Settings, error) {
	viewer, err := currentUser(ctx)
	if err != nil {
		return nil, nil, system.Settings{}, err
	}
	doc, err := visibleDocument(ctx, viewer, path.DocumentId)
	if err != nil {
		return nil, nil, system.Settings{}, err
	}
	settings, err := h.settings(ctx)
	if err != nil {
		return nil, nil, system.Settings{}, err
	}
	if !canIdentify(settings.DocumentIdentification, viewer, doc) {
		return nil, nil, system.Settings{}, huma.Error403Forbidden("You may not identify this document")
	}
	return viewer, doc, settings, nil
}

func canIdentify(policy sharing.IdentificationPolicy, viewer *ent.User, doc *ent.Document) bool {
	return policy.Permits(viewer.Role == auth.RoleAdmin, ownedBy(doc, viewer), doc.OthersMayIdentify)
}

// sourceFor is the source a request names, or the preferred one when it names
// none.
func (h *DocumentsHandler) sourceFor(settings system.Settings, wanted documents.MetadataSourceName) (documents.MetadataSourceName, error) {
	inForce := h.findersInForce(settings)
	if len(inForce) == 0 {
		return "", huma.Error409Conflict("Every metadata source is turned off")
	}
	if wanted == "" {
		return inForce[0], nil
	}
	if !slices.Contains(inForce, wanted) {
		return "", huma.Error422UnprocessableEntity("The metadata source is turned off")
	}
	return wanted, nil
}

func (h *DocumentsHandler) findersInForce(settings system.Settings) []documents.MetadataSourceName {
	var names []documents.MetadataSourceName
	for _, name := range settings.MetadataSources {
		if h.finders[name] != nil {
			names = append(names, name)
		}
	}
	return names
}

func sourceError(source documents.MetadataSourceName, err error) error {
	if errors.Is(err, documents.ErrNotFound) {
		return huma.Error422UnprocessableEntity("The metadata source has no such publication")
	}
	log.Warn("a metadata source failed", "source", source, "error", err)
	return huma.Error502BadGateway("The metadata source did not answer")
}

func (h *DocumentsHandler) ListEditions(ctx context.Context, request *ListEditionsRequest) (*PageResponse[appdocuments.CandidateDto], error) {
	return h.candidates(ctx, request.DocumentPath, request.Source, func(finder documents.PublicationFinder) (*documents.Candidates, error) {
		return finder.Editions(ctx, request.WorkId, request.Offset, request.Limit)
	})
}

// IdentifyDocument checks again, once the source has answered, that the user
// may identify the document, since either may have changed meanwhile.
func (h *DocumentsHandler) IdentifyDocument(ctx context.Context, request *IdentifyDocumentRequest) (*DocumentResponse, error) {
	source := request.Body.Source
	var file documents.Metadata
	err := h.uow.Read(ctx, func(ctx context.Context) error {
		_, doc, settings, err := h.identifiable(ctx, request.DocumentPath)
		if err != nil {
			return err
		}
		if _, err := h.sourceFor(settings, source); err != nil {
			return err
		}
		file, err = h.storedMetadata(ctx, doc.Edges.File)
		return err
	})
	if err != nil {
		return nil, err
	}

	chosen, err := h.finders[source].Fetch(ctx, request.Body.Id)
	if err != nil {
		return nil, sourceError(source, err)
	}
	chosen.DescriptionSource = documents.DescriptionSource(source)
	chosen.WorkDescriptionSource = documents.DescriptionSource(source)

	var response *DocumentResponse
	err = h.uow.Write(ctx, func(ctx context.Context) error {
		viewer, doc, settings, err := h.identifiable(ctx, request.DocumentPath)
		if err != nil {
			return err
		}
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		manifestation, err := appdocuments.Identify(ctx, client, doc, *chosen, file, appdocuments.IdentifiableBy(viewer, settings.DocumentIdentification))
		if errors.Is(err, appdocuments.ErrNoTitle) {
			return huma.Error422UnprocessableEntity("The metadata source gives this publication no title")
		}
		if err != nil {
			return err
		}
		if err := appdocuments.ArrangeFilesOfWorks(ctx, client, h.storageService, settings.Library, manifestation.ID); err != nil {
			return err
		}
		identified, err := visibleDocument(ctx, viewer, doc.ID)
		if err != nil {
			return err
		}
		response = &DocumentResponse{Body: h.detail(settings, viewer, identified)}
		return nil
	})
	return response, err
}

// storedMetadata reads what a stored file says of itself. A file that is
// missing or cannot be read adds nothing, and is no reason to refuse what a
// person says it is.
func (h *DocumentsHandler) storedMetadata(ctx context.Context, file *ent.File) (documents.Metadata, error) {
	content, err := h.storageService.Open(ctx, file.Path)
	if errors.Is(err, fs.ErrNotExist) {
		log.Warnf("file %q is missing from storage, identifying its document without it", file.Path)
		return documents.Metadata{}, nil
	}
	if err != nil {
		return documents.Metadata{}, err
	}
	defer content.Close()
	meta, err := fileMetadata(ctx, file.MediaType, content, file.Size)
	if err != nil {
		log.Warnf("failed to extract metadata, identifying the document without it: %v", err)
		return documents.Metadata{}, nil
	}
	return *meta, nil
}
