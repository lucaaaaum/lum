package documents

import (
	"context"

	"github.com/google/uuid"

	"lum/ent"
	"lum/ent/agent"
	"lum/ent/document"
	"lum/ent/expression"
	"lum/ent/file"
	"lum/ent/manifestation"
	"lum/ent/predicate"
	entreading "lum/ent/reading"
	"lum/ent/shelfentry"
	"lum/ent/work"
	"lum/ent/workcontribution"
	"lum/internal/domain/catalog"
	"lum/internal/domain/reading"
)

// DocumentFilter narrows a listing of Documents. Each filter given must hold,
// and a filter listing several values holds when any of them does, so "read
// or reading, in Portuguese, on this shelf" is one filter of each kind.
type DocumentFilter struct {
	// Query finds a part of the title, of an author's name or of the name
	// the file was uploaded with, ignoring case, accents and punctuation.
	Query     string
	AuthorIds []uuid.UUID
	// Languages are BCP 47 tags of the text, as the Expressions record them.
	Languages []string
	// Statuses are the viewer's reading statuses; Unread keeps, besides,
	// the Documents the viewer gave none.
	Statuses []reading.Status
	Unread   bool
	// MinRating keeps the Documents the viewer rated at least this, in half
	// stars.
	MinRating  *int
	ShelfIds   []uuid.UUID
	MediaTypes []string
	// Owned keeps only the viewer's Documents when true, and only other
	// users' when false.
	Owned     *bool
	Cataloged *bool
}

// ListDocuments lists the Documents viewer sees that pass filter, newest
// first. visibleShelves restricts the shelves filter.ShelfIds may name to
// those viewer sees, so a hidden shelf filters out everything.
func ListDocuments(ctx context.Context, client *ent.Client, viewer *ent.User, filter DocumentFilter, visibleShelves predicate.Shelf, page Page) ([]*ent.Document, int, error) {
	query := client.Document.Query().Where(VisibleTo(viewer.ID))
	query.Where(documentFilters(viewer.ID, filter, visibleShelves)...)
	return listed(ctx, query.Clone().Count, func() ([]*ent.Document, error) {
		return WithReadingOf(WithManifestationSummary(query), viewer.ID).
			WithFile().
			Order(ent.Desc(document.FieldCreatedAt), ent.Desc(document.FieldID)).
			Offset(page.Offset).
			Limit(page.Limit).
			All(ctx)
	})
}

func documentFilters(viewerId uuid.UUID, filter DocumentFilter, visibleShelves predicate.Shelf) []predicate.Document {
	var predicates []predicate.Document
	if key := catalog.MatchKey(filter.Query); key != "" {
		predicates = append(predicates, document.Or(
			document.HasManifestationWith(manifestation.TitleKeyContains(key)),
			document.HasManifestationWith(manifestation.HasExpressionsWith(expression.HasWorkWith(
				work.HasContributionsWith(workcontribution.HasAgentWith(agent.NameKeyContains(key))),
			))),
			document.OriginalFilenameContainsFold(filter.Query),
		))
	}
	if len(filter.AuthorIds) > 0 {
		predicates = append(predicates, document.HasManifestationWith(manifestation.HasExpressionsWith(expression.HasWorkWith(
			work.HasContributionsWith(
				workcontribution.RoleEQ(catalog.WorkRoleAuthor),
				workcontribution.AgentIDIn(filter.AuthorIds...),
			),
		))))
	}
	if len(filter.Languages) > 0 {
		predicates = append(predicates, document.HasManifestationWith(manifestation.HasExpressionsWith(expression.LanguageIn(filter.Languages...))))
	}
	if len(filter.Statuses) > 0 || filter.Unread {
		predicates = append(predicates, statusIn(viewerId, filter.Statuses, filter.Unread))
	}
	if filter.MinRating != nil {
		predicates = append(predicates, document.HasReadingsWith(entreading.UserID(viewerId), entreading.RatingGTE(*filter.MinRating)))
	}
	if len(filter.ShelfIds) > 0 {
		predicates = append(predicates, document.HasShelfEntriesWith(
			shelfentry.ShelfIDIn(filter.ShelfIds...),
			shelfentry.HasShelfWith(visibleShelves),
		))
	}
	if len(filter.MediaTypes) > 0 {
		predicates = append(predicates, document.HasFileWith(file.MediaTypeIn(filter.MediaTypes...)))
	}
	if filter.Owned != nil {
		if *filter.Owned {
			predicates = append(predicates, document.OwnerID(viewerId))
		} else {
			predicates = append(predicates, document.OwnerIDNEQ(viewerId))
		}
	}
	if filter.Cataloged != nil {
		if *filter.Cataloged {
			predicates = append(predicates, document.ManifestationIDNotNil())
		} else {
			predicates = append(predicates, document.ManifestationIDIsNil())
		}
	}
	return predicates
}

func statusIn(viewerId uuid.UUID, statuses []reading.Status, unread bool) predicate.Document {
	var either []predicate.Document
	if len(statuses) > 0 {
		either = append(either, document.HasReadingsWith(entreading.UserID(viewerId), entreading.StatusIn(statuses...)))
	}
	if unread {
		either = append(either, document.Not(document.HasReadingsWith(entreading.UserID(viewerId), entreading.StatusNotNil())))
	}
	return document.Or(either...)
}

// Facets are the values the Documents a user sees offer to filter by.
type Facets struct {
	Languages []string
	Authors   []*ent.Agent
}

// DocumentFacets gathers the languages and the authors of the Documents
// viewer sees, the authors by sort key.
func DocumentFacets(ctx context.Context, client *ent.Client, viewerId uuid.UUID) (Facets, error) {
	visible := manifestation.HasDocumentsWith(VisibleTo(viewerId))
	languages, err := client.Expression.Query().
		Where(expression.HasManifestationsWith(visible)).
		Unique(true).
		Order(expression.ByLanguage()).
		Select(expression.FieldLanguage).
		Strings(ctx)
	if err != nil {
		return Facets{}, err
	}
	authors, err := client.Agent.Query().
		Where(agent.HasWorkContributionsWith(
			workcontribution.RoleEQ(catalog.WorkRoleAuthor),
			workcontribution.HasWorkWith(work.HasExpressionsWith(expression.HasManifestationsWith(visible))),
		)).
		Order(agent.BySortKey(), agent.ByID()).
		All(ctx)
	return Facets{Languages: languages, Authors: authors}, err
}

type FacetsDto struct {
	Languages []string          `json:"languages" doc:"Languages of the text of the documents the user sees, as BCP 47 tags (und when undetermined)"`
	Authors   []AgentSummaryDto `json:"authors" doc:"Authors of the works of the documents the user sees, by sort name"`
}

// FacetsFromDomain needs the Authors as DocumentFacets loads them.
func FacetsFromDomain(f Facets) *FacetsDto {
	authors := make([]AgentSummaryDto, len(f.Authors))
	for i, a := range f.Authors {
		authors[i] = agentSummary(a)
	}
	languages := f.Languages
	if languages == nil {
		languages = []string{}
	}
	return &FacetsDto{Languages: languages, Authors: authors}
}
